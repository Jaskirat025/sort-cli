package search

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"sort-cli/internal/scanner"
)

const (
	defaultMaxFileSize   = 10 * 1024 * 1024 // 10 MB
	defaultMaxResults    = 250
	defaultMaxPerFile    = 5
	maxScannerLineBytes  = 1024 * 1024 // 1 MB max line length
	binarySniffBytes     = 4096
	maxSnippetCharacters = 140
)

var defaultTextExtensions = map[string]struct{}{
	".txt": {}, ".md": {}, ".markdown": {}, ".rst": {},
	".go": {}, ".py": {}, ".js": {}, ".ts": {}, ".tsx": {}, ".jsx": {},
	".rs": {}, ".c": {}, ".cpp": {}, ".h": {}, ".hpp": {}, ".java": {}, ".kt": {}, ".cs": {},
	".rb": {}, ".php": {}, ".sh": {}, ".bash": {}, ".zsh": {}, ".ps1": {},
	".json": {}, ".yaml": {}, ".yml": {}, ".toml": {}, ".ini": {}, ".cfg": {}, ".conf": {}, ".env": {},
	".csv": {}, ".tsv": {}, ".html": {}, ".htm": {}, ".css": {}, ".scss": {}, ".xml": {}, ".svg": {},
	".sql": {}, ".graphql": {}, ".proto": {}, ".dockerfile": {}, ".makefile": {}, ".log": {},
}

var heavyVendorDirs = []string{
	".git",
	"node_modules",
	".venv",
	"venv",
	"vendor",
	"target",
	"dist",
	"build",
	"__pycache__",
}

// Options configures local filename and full-text content retrieval.
type Options struct {
	Query          string
	Extensions     []string
	MinSize        int64
	MaxSize        int64
	CaseSensitive  bool
	MaxResults     int
	MaxHitsPerFile int
	Workers        int
}

// DefaultOptions returns fast, safe defaults for interactive CLI and HUD search.
func DefaultOptions(query string) Options {
	return Options{
		Query:          query,
		MinSize:        0,
		MaxSize:        defaultMaxFileSize,
		CaseSensitive:  false,
		MaxResults:     defaultMaxResults,
		MaxHitsPerFile: defaultMaxPerFile,
		Workers:        runtime.NumCPU(),
	}
}

// ParseExtensions parses a comma-separated string like ".go, md, .JSON" into normalized lowercase ".ext" tokens.
func ParseExtensions(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, p := range parts {
		tok := strings.ToLower(strings.TrimSpace(p))
		if tok == "" {
			continue
		}
		if !strings.HasPrefix(tok, ".") {
			tok = "." + tok
		}
		if _, dup := seen[tok]; !dup {
			seen[tok] = struct{}{}
			out = append(out, tok)
		}
	}
	return out
}

// Hit represents a single filename or line-level content match.
type Hit struct {
	Path      string `json:"path"`
	RelPath   string `json:"rel_path"`
	Name      string `json:"name"`
	Size      int64  `json:"size_bytes"`
	MatchType string `json:"match_type"` // "filename" or "content"
	Line      int    `json:"line,omitempty"`
	Column    int    `json:"column,omitempty"`
	Snippet   string `json:"snippet,omitempty"`
}

// Result aggregates matched hits and search telemetry.
type Result struct {
	Root           string  `json:"root"`
	Query          string  `json:"query"`
	ScannedFiles   int     `json:"scanned_files"`
	FilteredFiles  int     `json:"filtered_files"`
	InspectedText  int     `json:"inspected_text_files"`
	SkippedBinary  int     `json:"skipped_binary_files"`
	Truncated      bool    `json:"truncated"`
	Hits           []Hit   `json:"hits"`
	DurationMS     float64 `json:"duration_ms"`
}

// Search performs concurrent filename + streaming full-text search across root.
func Search(ctx context.Context, root string, opts Options) (Result, error) {
	start := time.Now()
	if ctx == nil {
		ctx = context.Background()
	}

	query := strings.TrimSpace(opts.Query)
	if query == "" {
		return Result{}, errors.New("search query cannot be empty")
	}

	maxSize := opts.MaxSize
	if maxSize <= 0 {
		maxSize = defaultMaxFileSize
	}
	maxResults := opts.MaxResults
	if maxResults <= 0 {
		maxResults = defaultMaxResults
	}
	maxPerFile := opts.MaxHitsPerFile
	if maxPerFile <= 0 {
		maxPerFile = defaultMaxPerFile
	}
	workers := opts.Workers
	if workers < 1 {
		workers = runtime.NumCPU()
	}
	if workers < 1 {
		workers = 1
	}

	scanRes, err := scanner.Scan(ctx, root, scanner.Options{
		Workers:         workers,
		ProtectProjects: false, // Allow searching developer source files while skipping heavy dependency dirs
		AllowRootRepo:   true,
		IgnoreDirs:      heavyVendorDirs,
	})
	if err != nil {
		return Result{}, err
	}

	extFilter := make(map[string]struct{}, len(opts.Extensions))
	for _, e := range opts.Extensions {
		norm := strings.ToLower(strings.TrimSpace(e))
		if norm == "" {
			continue
		}
		if !strings.HasPrefix(norm, ".") {
			norm = "." + norm
		}
		extFilter[norm] = struct{}{}
	}

	res := Result{
		Root:         scanRes.Root,
		Query:        query,
		ScannedFiles: len(scanRes.Files),
		Hits:         make([]Hit, 0),
	}

	needle := query
	if !opts.CaseSensitive {
		needle = strings.ToLower(query)
	}

	var candidates []scanner.FileEntry
	for _, f := range scanRes.Files {
		if opts.MinSize > 0 && f.Size < opts.MinSize {
			continue
		}
		if maxSize > 0 && f.Size > maxSize {
			continue
		}
		if len(extFilter) > 0 {
			if _, ok := extFilter[f.Ext]; !ok {
				continue
			}
		}
		candidates = append(candidates, f)
	}
	res.FilteredFiles = len(candidates)

	if len(candidates) == 0 {
		res.DurationMS = float64(time.Since(start).Microseconds()) / 1000.0
		return res, nil
	}

	// Stage 1: Instant in-memory filename matches
	for _, f := range candidates {
		hayName := f.Name
		if !opts.CaseSensitive {
			hayName = strings.ToLower(hayName)
		}
		if idx := strings.Index(hayName, needle); idx >= 0 {
			res.Hits = append(res.Hits, Hit{
				Path:      f.Path,
				RelPath:   f.RelPath,
				Name:      f.Name,
				Size:      f.Size,
				MatchType: "filename",
				Column:    idx + 1,
				Snippet:   f.RelPath,
			})
		}
	}

	// Stage 2: Concurrent streaming content search on eligible text files
	var textCandidates []scanner.FileEntry
	for _, f := range candidates {
		if f.Size == 0 {
			continue
		}
		if isSupportedTextFile(f, len(extFilter) > 0) {
			textCandidates = append(textCandidates, f)
		}
	}

	if len(textCandidates) > 0 && len(res.Hits) < maxResults {
		if workers > len(textCandidates) {
			workers = len(textCandidates)
		}

		searchCtx, cancel := context.WithCancel(ctx)
		defer cancel()

		jobs := make(chan scanner.FileEntry, workers*2)
		type fileOutcome struct {
			hits     []Hit
			isBinary bool
			searched bool
		}
		outcomes := make(chan fileOutcome, workers*2)

		var wg sync.WaitGroup
		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				sniffBuf := make([]byte, binarySniffBytes)
				for entry := range jobs {
					if searchCtx.Err() != nil {
						return
					}
					hits, bin, searched := scanFileContent(entry, needle, opts.CaseSensitive, maxPerFile, sniffBuf)
					outcomes <- fileOutcome{hits: hits, isBinary: bin, searched: searched}
				}
			}()
		}

		go func() {
			defer close(jobs)
			for _, tc := range textCandidates {
				select {
				case jobs <- tc:
				case <-searchCtx.Done():
					return
				}
			}
		}()

		go func() {
			wg.Wait()
			close(outcomes)
		}()

		for out := range outcomes {
			if out.isBinary {
				res.SkippedBinary++
				continue
			}
			if out.searched {
				res.InspectedText++
			}
			if len(out.hits) > 0 {
				res.Hits = append(res.Hits, out.hits...)
				if len(res.Hits) >= maxResults {
					res.Truncated = true
					cancel()
				}
			}
		}
	}

	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	// Deterministic ordering: filename matches first, then RelPath, then Line
	sort.Slice(res.Hits, func(i, j int) bool {
		if res.Hits[i].MatchType != res.Hits[j].MatchType {
			return res.Hits[i].MatchType == "filename"
		}
		if res.Hits[i].RelPath != res.Hits[j].RelPath {
			return res.Hits[i].RelPath < res.Hits[j].RelPath
		}
		return res.Hits[i].Line < res.Hits[j].Line
	})

	if len(res.Hits) > maxResults {
		res.Hits = res.Hits[:maxResults]
		res.Truncated = true
	}

	res.DurationMS = float64(time.Since(start).Microseconds()) / 1000.0
	return res, nil
}

func isSupportedTextFile(f scanner.FileEntry, explicitExtFilter bool) bool {
	if explicitExtFilter {
		return true
	}
	if _, ok := defaultTextExtensions[f.Ext]; ok {
		return true
	}
	lowerName := strings.ToLower(f.Name)
	return lowerName == "makefile" || lowerName == "dockerfile" || lowerName == "readme" || lowerName == "license"
}

func scanFileContent(entry scanner.FileEntry, needle string, caseSensitive bool, maxHits int, sniffBuf []byte) ([]Hit, bool, bool) {
	f, err := os.Open(entry.Path)
	if err != nil {
		return nil, false, false
	}
	defer f.Close()

	n, err := f.Read(sniffBuf)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, false, false
	}
	if n == 0 {
		return nil, false, false
	}
	if looksBinary(sniffBuf[:n]) {
		return nil, true, false
	}

	if _, seekErr := f.Seek(0, io.SeekStart); seekErr != nil {
		return nil, false, false
	}

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), maxScannerLineBytes)

	var hits []Hit
	lineNum := 0

	for sc.Scan() {
		lineNum++
		rawLine := sc.Text()
		hay := rawLine
		if !caseSensitive {
			hay = strings.ToLower(rawLine)
		}

		idx := strings.Index(hay, needle)
		if idx < 0 {
			continue
		}

		hits = append(hits, Hit{
			Path:      entry.Path,
			RelPath:   entry.RelPath,
			Name:      entry.Name,
			Size:      entry.Size,
			MatchType: "content",
			Line:      lineNum,
			Column:    idx + 1,
			Snippet:   buildSnippet(rawLine, idx, len(needle)),
		})
		if len(hits) >= maxHits {
			break
		}
	}

	return hits, false, true
}

func looksBinary(sample []byte) bool {
	if bytes.IndexByte(sample, 0) >= 0 {
		return true
	}
	// Allow valid UTF-8 (truncating incomplete trailing rune at buffer boundary)
	validSample := sample
	for len(validSample) > 0 && !utf8.Valid(validSample) {
		if len(sample)-len(validSample) >= utf8.UTFMax {
			return true
		}
		validSample = validSample[:len(validSample)-1]
	}
	return false
}

func buildSnippet(line string, matchByteIdx, matchLen int) string {
	clean := strings.ReplaceAll(line, "\t", "  ")
	clean = strings.TrimSpace(clean)
	if len(clean) <= maxSnippetCharacters {
		return clean
	}

	// Center window around the matched index inside the original line
	normalized := strings.ReplaceAll(line, "\t", "  ")
	if matchByteIdx > len(normalized) {
		matchByteIdx = 0
	}
	half := (maxSnippetCharacters - matchLen) / 2
	if half < 20 {
		half = 20
	}

	start := matchByteIdx - half
	if start < 0 {
		start = 0
	}
	end := matchByteIdx + matchLen + half
	if end > len(normalized) {
		end = len(normalized)
	}

	// Step to valid UTF-8 rune boundaries
	for start > 0 && !utf8.RuneStart(normalized[start]) {
		start--
	}
	for end < len(normalized) && !utf8.RuneStart(normalized[end]) {
		end++
	}

	snippet := strings.TrimSpace(normalized[start:end])
	if start > 0 {
		snippet = "..." + snippet
	}
	if end < len(normalized) {
		snippet = snippet + "..."
	}
	return snippet
}
