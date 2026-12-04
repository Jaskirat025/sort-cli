package dedup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"sort-cli/internal/guard"
	"sort-cli/internal/scanner"
)

const streamBufferBytes = 64 * 1024

// Options configures size-first SHA-256 duplicate detection.
type Options struct {
	Workers      int
	IncludeEmpty bool
}

// DefaultOptions returns bounded NumCPU workers and ignores 0-byte files by default.
func DefaultOptions() Options {
	return Options{
		Workers:      runtime.NumCPU(),
		IncludeEmpty: false,
	}
}

// Group represents a set of byte-identical files sharing the same size and SHA-256 digest.
type Group struct {
	Hash             string              `json:"sha256"`
	Size             int64               `json:"size_bytes"`
	Original         scanner.FileEntry   `json:"original"`
	Duplicates       []scanner.FileEntry `json:"duplicates"`
	ReclaimableBytes int64               `json:"reclaimable_bytes"`
}

// SkippedHash records a file that could not be hashed (e.g., locked by another process).
type SkippedHash struct {
	Path   string `json:"path"`
	Detail string `json:"detail"`
}

// QuarantineMove describes a planned or executed duplicate move into _SORT_Duplicates/.
type QuarantineMove struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Hash        string `json:"sha256"`
	Size        int64  `json:"size_bytes"`
	Applied     bool   `json:"applied"`
	Error       string `json:"error,omitempty"`
}

// Result holds duplicate groups and performance telemetry for the size-first pipeline.
type Result struct {
	TotalInputFiles       int           `json:"total_input_files"`
	SizeCandidateFiles    int           `json:"size_candidate_files"`
	HashedFiles           int           `json:"hashed_files"`
	BytesHashed           int64         `json:"bytes_hashed"`
	Groups                []Group       `json:"groups"`
	DuplicateCount        int           `json:"duplicate_count"`
	TotalReclaimableBytes int64         `json:"total_reclaimable_bytes"`
	Skipped               []SkippedHash `json:"skipped"`
	Duration              time.Duration `json:"duration_ns"`
	DurationMS            float64       `json:"duration_ms"`
}

type hashResult struct {
	entry scanner.FileEntry
	hash  string
	bytes int64
	err   error
}

// Find identifies exact duplicates using a 2-stage pipeline:
//  1. Group files by exact byte size; discard unique sizes with zero disk reads.
//  2. Compute streaming SHA-256 concurrently across a bounded worker pool only for size collisions.
func Find(ctx context.Context, files []scanner.FileEntry, opts Options) (Result, error) {
	start := time.Now()
	if ctx == nil {
		ctx = context.Background()
	}

	workers := opts.Workers
	if workers < 1 {
		workers = runtime.NumCPU()
	}
	if workers < 1 {
		workers = 1
	}

	res := Result{
		TotalInputFiles: len(files),
		Groups:          make([]Group, 0),
		Skipped:         make([]SkippedHash, 0),
	}

	// Stage 1: Exact byte-size grouping (zero file I/O)
	bySize := make(map[int64][]scanner.FileEntry, len(files))
	for _, f := range files {
		if f.Size == 0 && !opts.IncludeEmpty {
			continue
		}
		bySize[f.Size] = append(bySize[f.Size], f)
	}

	var candidates []scanner.FileEntry
	for _, bucket := range bySize {
		if len(bucket) >= 2 {
			candidates = append(candidates, bucket...)
		}
	}
	res.SizeCandidateFiles = len(candidates)

	if len(candidates) == 0 {
		res.Duration = time.Since(start)
		res.DurationMS = float64(res.Duration.Microseconds()) / 1000.0
		return res, nil
	}

	// Stage 2: Bounded worker pool streaming SHA-256
	if workers > len(candidates) {
		workers = len(candidates)
	}

	jobs := make(chan scanner.FileEntry, workers*2)
	results := make(chan hashResult, workers*2)

	var (
		wg          sync.WaitGroup
		bytesHashed atomic.Int64
	)

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			buf := make([]byte, streamBufferBytes)
			for entry := range jobs {
				if ctx.Err() != nil {
					return
				}
				digest, n, err := streamSHA256(entry.Path, buf)
				if err == nil {
					bytesHashed.Add(n)
				}
				results <- hashResult{
					entry: entry,
					hash:  digest,
					bytes: n,
					err:   err,
				}
			}
		}()
	}

	go func() {
		defer close(jobs)
		for _, c := range candidates {
			select {
			case jobs <- c:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	type sizeHashKey struct {
		size int64
		hash string
	}
	byHash := make(map[sizeHashKey][]scanner.FileEntry)

	for hr := range results {
		if hr.err != nil {
			res.Skipped = append(res.Skipped, SkippedHash{
				Path:   hr.entry.Path,
				Detail: hr.err.Error(),
			})
			continue
		}
		res.HashedFiles++
		key := sizeHashKey{size: hr.entry.Size, hash: hr.hash}
		byHash[key] = append(byHash[key], hr.entry)
	}

	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	for key, members := range byHash {
		if len(members) < 2 {
			continue
		}
		sortCanonical(members)
		dupCopies := members[1:]
		reclaim := key.size * int64(len(dupCopies))

		res.Groups = append(res.Groups, Group{
			Hash:             key.hash,
			Size:             key.size,
			Original:         members[0],
			Duplicates:       dupCopies,
			ReclaimableBytes: reclaim,
		})
		res.DuplicateCount += len(dupCopies)
		res.TotalReclaimableBytes += reclaim
	}

	// Deterministic ordering: largest reclaimable space first, then hash
	sort.Slice(res.Groups, func(i, j int) bool {
		if res.Groups[i].ReclaimableBytes != res.Groups[j].ReclaimableBytes {
			return res.Groups[i].ReclaimableBytes > res.Groups[j].ReclaimableBytes
		}
		return res.Groups[i].Hash < res.Groups[j].Hash
	})
	sort.Slice(res.Skipped, func(i, j int) bool {
		return res.Skipped[i].Path < res.Skipped[j].Path
	})

	res.BytesHashed = bytesHashed.Load()
	res.Duration = time.Since(start)
	res.DurationMS = float64(res.Duration.Microseconds()) / 1000.0
	return res, nil
}

// PlanOrApplyQuarantine builds a collision-safe move plan into <root>/_SORT_Duplicates/.
// When apply is false (Dry-Run default), zero filesystem changes occur.
func PlanOrApplyQuarantine(root string, groups []Group, apply bool) ([]QuarantineMove, error) {
	absRoot, err := filepath.Abs(filepath.Clean(root))
	if err != nil {
		return nil, fmt.Errorf("resolve root %q: %w", root, err)
	}
	quarantineDir := filepath.Join(absRoot, guard.QuarantineDirName)

	if apply && len(groups) > 0 {
		if err := os.MkdirAll(quarantineDir, 0o755); err != nil {
			return nil, fmt.Errorf("create quarantine directory: %w", err)
		}
	}

	reserved := make(map[string]struct{})
	var moves []QuarantineMove

	for _, g := range groups {
		for _, dup := range g.Duplicates {
			dest := nextAvailablePath(quarantineDir, dup.Name, reserved)
			mv := QuarantineMove{
				Source:      dup.Path,
				Destination: dest,
				Hash:        g.Hash,
				Size:        g.Size,
			}

			if apply {
				if err := os.Rename(dup.Path, dest); err != nil {
					mv.Error = err.Error()
				} else {
					mv.Applied = true
				}
			}
			moves = append(moves, mv)
		}
	}

	return moves, nil
}

func streamSHA256(path string, buf []byte) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	h := sha256.New()
	n, err := io.CopyBuffer(h, f, buf)
	if err != nil {
		return "", n, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// sortCanonical picks the cleanest keeper file deterministically:
// shallower directory depth first, then earlier modification time, then lexicographic relative path.
func sortCanonical(entries []scanner.FileEntry) {
	sort.Slice(entries, func(i, j int) bool {
		di := pathDepth(entries[i].RelPath)
		dj := pathDepth(entries[j].RelPath)
		if di != dj {
			return di < dj
		}
		if !entries[i].ModTime.Equal(entries[j].ModTime) {
			return entries[i].ModTime.Before(entries[j].ModTime)
		}
		return entries[i].RelPath < entries[j].RelPath
	})
}

func pathDepth(rel string) int {
	cleaned := filepath.ToSlash(filepath.Clean(rel))
	return strings.Count(cleaned, "/")
}

func nextAvailablePath(dir, filename string, reserved map[string]struct{}) string {
	ext := filepath.Ext(filename)
	stem := strings.TrimSuffix(filename, ext)
	if stem == "" {
		stem = "duplicate"
	}

	for attempt := 0; ; attempt++ {
		candidateName := filename
		if attempt > 0 {
			candidateName = fmt.Sprintf("%s_%d%s", stem, attempt, ext)
		}
		full := filepath.Join(dir, candidateName)
		key := strings.ToLower(full)
		if _, taken := reserved[key]; taken {
			continue
		}
		if _, err := os.Lstat(full); os.IsNotExist(err) {
			reserved[key] = struct{}{}
			return full
		}
	}
}
