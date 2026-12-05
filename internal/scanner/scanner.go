package scanner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"sort-cli/internal/guard"
)

// FileEntry describes a regular, non-protected file discovered during a scan.
type FileEntry struct {
	Path    string    `json:"path"`
	RelPath string    `json:"rel_path"`
	Name    string    `json:"name"`
	Ext     string    `json:"ext"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"mod_time"`
}

// SkippedEntry records an item safely bypassed due to permissions, symlinks, or transient locks.
type SkippedEntry struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
	Detail string `json:"detail,omitempty"`
}

// Options configures recursive scanning behavior and concurrency.
type Options struct {
	Workers         int
	MaxDepth        int // 0 = unlimited depth; 1 = top-level files only
	ProtectProjects bool
	AllowRootRepo   bool
	ExtraMarkers    []string
	IgnoreDirs      []string
}

// DefaultOptions returns safe defaults with bounded NumCPU workers and Project-Aware Guard active.
func DefaultOptions() Options {
	return Options{
		Workers:         runtime.NumCPU(),
		ProtectProjects: true,
	}
}

// Result aggregates discovered files, shielded developer projects, and scan telemetry.
type Result struct {
	Root          string                   `json:"root"`
	RootProtected bool                     `json:"root_protected"`
	RootMarkers   []string                 `json:"root_markers,omitempty"`
	Files         []FileEntry              `json:"files"`
	TotalBytes    int64                    `json:"total_bytes"`
	Protected     []guard.ProtectedProject `json:"protected"`
	Skipped       []SkippedEntry           `json:"skipped"`
	DirsVisited   int                      `json:"dirs_visited"`
	Duration      time.Duration            `json:"duration_ns"`
	DurationMS    float64                  `json:"duration_ms"`
}

// Scan traverses root concurrently using a bounded worker pool while shielding protected projects.
func Scan(ctx context.Context, root string, opts Options) (Result, error) {
	start := time.Now()

	if ctx == nil {
		ctx = context.Background()
	}

	absRoot, err := filepath.Abs(filepath.Clean(root))
	if err != nil {
		return Result{}, fmt.Errorf("resolve root %q: %w", root, err)
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return Result{}, fmt.Errorf("stat root %q: %w", absRoot, err)
	}
	if !info.IsDir() {
		return Result{}, fmt.Errorf("target %q is not a directory", absRoot)
	}

	workers := opts.Workers
	if workers < 1 {
		workers = runtime.NumCPU()
	}
	if workers < 1 {
		workers = 1
	}

	ignoreSet := make(map[string]struct{}, len(opts.IgnoreDirs))
	for _, d := range opts.IgnoreDirs {
		trimmed := strings.ToLower(strings.TrimSpace(d))
		if trimmed != "" {
			ignoreSet[trimmed] = struct{}{}
		}
	}

	res := Result{
		Root:      absRoot,
		Files:     make([]FileEntry, 0),
		Protected: make([]guard.ProtectedProject, 0),
		Skipped:   make([]SkippedEntry, 0),
	}

	selfExeInfo := resolveSelfExecutableInfo()

	if opts.ProtectProjects {
		markers, protected, inspectErr := guard.InspectDir(absRoot, opts.ExtraMarkers...)
		if inspectErr == nil && protected {
			res.RootProtected = true
			res.RootMarkers = markers
			if !opts.AllowRootRepo {
				res.Protected = append(res.Protected, guard.ProtectedProject{
					Path:    absRoot,
					RelPath: ".",
					Markers: markers,
				})
				res.Duration = time.Since(start)
				res.DurationMS = float64(res.Duration.Microseconds()) / 1000.0
				return res, nil
			}
		}
	}

	var (
		mu          sync.Mutex
		dirWG       sync.WaitGroup
		dirsVisited atomic.Int64
		totalBytes  atomic.Int64
		sem         = make(chan struct{}, workers)
	)

	recordSkipped := func(path, reason, detail string) {
		mu.Lock()
		res.Skipped = append(res.Skipped, SkippedEntry{
			Path:   path,
			Reason: reason,
			Detail: detail,
		})
		mu.Unlock()
	}

	var walkDir func(dir string, depth int)
	walkDir = func(dir string, depth int) {
		defer dirWG.Done()

		if ctx.Err() != nil {
			return
		}

		// Acquire worker token strictly during OS directory & stat operations
		// and release BEFORE recursing or waiting, avoiding worker-pool deadlocks.
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			return
		}

		dirsVisited.Add(1)
		entries, readErr := os.ReadDir(dir)
		if readErr != nil {
			<-sem
			recordSkipped(dir, "read_dir_error", readErr.Error())
			return
		}

		var subDirs []string
		var localFiles []FileEntry

		for _, entry := range entries {
			if ctx.Err() != nil {
				break
			}

			name := entry.Name()
			fullPath := filepath.Join(dir, name)
			mode := entry.Type()

			if mode&os.ModeSymlink != 0 {
				recordSkipped(fullPath, "symlink", "symbolic links are never traversed or moved")
				continue
			}

			if entry.IsDir() {
				if guard.IsInternalDir(name) {
					continue
				}
				if _, ignored := ignoreSet[strings.ToLower(name)]; ignored {
					continue
				}

				if opts.ProtectProjects {
					markers, protected, gErr := guard.InspectDir(fullPath, opts.ExtraMarkers...)
					if gErr != nil {
						recordSkipped(fullPath, "inspect_error", gErr.Error())
						continue
					}
					if protected {
						rel, relErr := filepath.Rel(absRoot, fullPath)
						if relErr != nil {
							rel = name
						}
						mu.Lock()
						res.Protected = append(res.Protected, guard.ProtectedProject{
							Path:    fullPath,
							RelPath: rel,
							Markers: markers,
						})
						mu.Unlock()
						continue
					}
				}

				if opts.MaxDepth <= 0 || depth < opts.MaxDepth {
					subDirs = append(subDirs, fullPath)
				}
				continue
			}

			if !mode.IsRegular() {
				// Some filesystems return ModeIrregular/unknown in DirEntry.Type(); verify via Info().
				fInfo, infoErr := entry.Info()
				if infoErr != nil {
					recordSkipped(fullPath, "stat_error", infoErr.Error())
					continue
				}
				if !fInfo.Mode().IsRegular() {
					recordSkipped(fullPath, "non_regular", "special file skipped")
					continue
				}
				if selfExeInfo != nil && os.SameFile(selfExeInfo, fInfo) {
					recordSkipped(fullPath, "self_executable", "running S.O.R.T. binary excluded automatically")
					continue
				}
				if guard.IsTransientOrSystemFile(name) {
					recordSkipped(fullPath, "transient_or_system", "system metadata or active download")
					continue
				}
				rel, relErr := filepath.Rel(absRoot, fullPath)
				if relErr != nil {
					rel = name
				}
				localFiles = append(localFiles, FileEntry{
					Path:    fullPath,
					RelPath: rel,
					Name:    name,
					Ext:     strings.ToLower(filepath.Ext(name)),
					Size:    fInfo.Size(),
					ModTime: fInfo.ModTime(),
				})
				totalBytes.Add(fInfo.Size())
				continue
			}

			if guard.IsTransientOrSystemFile(name) {
				recordSkipped(fullPath, "transient_or_system", "system metadata or active download")
				continue
			}

			fInfo, infoErr := entry.Info()
			if infoErr != nil {
				recordSkipped(fullPath, "stat_error", infoErr.Error())
				continue
			}
			if selfExeInfo != nil && os.SameFile(selfExeInfo, fInfo) {
				recordSkipped(fullPath, "self_executable", "running S.O.R.T. binary excluded automatically")
				continue
			}

			rel, relErr := filepath.Rel(absRoot, fullPath)
			if relErr != nil {
				rel = name
			}
			localFiles = append(localFiles, FileEntry{
				Path:    fullPath,
				RelPath: rel,
				Name:    name,
				Ext:     strings.ToLower(filepath.Ext(name)),
				Size:    fInfo.Size(),
				ModTime: fInfo.ModTime(),
			})
			totalBytes.Add(fInfo.Size())
		}

		<-sem

		if len(localFiles) > 0 {
			mu.Lock()
			res.Files = append(res.Files, localFiles...)
			mu.Unlock()
		}

		for _, sub := range subDirs {
			if ctx.Err() != nil {
				break
			}
			dirWG.Add(1)
			go walkDir(sub, depth+1)
		}
	}

	dirWG.Add(1)
	go walkDir(absRoot, 1)
	dirWG.Wait()

	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	sort.Slice(res.Files, func(i, j int) bool {
		return res.Files[i].RelPath < res.Files[j].RelPath
	})
	sort.Slice(res.Protected, func(i, j int) bool {
		return res.Protected[i].RelPath < res.Protected[j].RelPath
	})
	sort.Slice(res.Skipped, func(i, j int) bool {
		return res.Skipped[i].Path < res.Skipped[j].Path
	})

	res.DirsVisited = int(dirsVisited.Load())
	res.TotalBytes = totalBytes.Load()
	res.Duration = time.Since(start)
	res.DurationMS = float64(res.Duration.Microseconds()) / 1000.0
	return res, nil
}

func resolveSelfExecutableInfo() os.FileInfo {
	exePath, err := os.Executable()
	if err != nil || exePath == "" {
		return nil
	}
	if resolved, evalErr := filepath.EvalSymlinks(exePath); evalErr == nil {
		exePath = resolved
	}
	info, err := os.Stat(exePath)
	if err != nil {
		return nil
	}
	return info
}
