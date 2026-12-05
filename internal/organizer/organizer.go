package organizer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"sort-cli/internal/dedup"
	"sort-cli/internal/guard"
	"sort-cli/internal/scanner"
	"sort-cli/internal/undo"
)

const (
	PresetDownloadsClean = "downloads-clean"
	PresetDevSafe        = "dev-safe"
	PresetDedupOnly      = "dedup-only"
)

// PresetInfo describes a built-in 1-click organization profile for CLI and HUD display.
type PresetInfo struct {
	Name        string   `json:"name"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Categories  []string `json:"categories"`
}

// Presets returns the 3 official 1-click presets in deterministic display order.
func Presets() []PresetInfo {
	return []PresetInfo{
		{
			Name:        PresetDownloadsClean,
			Title:       "Downloads Clean",
			Description: "Categorizes loose files into Documents, Images, Archives, Installers, Code, Media, and Other while protecting repos.",
			Categories:  []string{"Documents", "Images", "Archives", "Installers", "Code", "Media", "Other"},
		},
		{
			Name:        PresetDevSafe,
			Title:       "Developer Safe",
			Description: "Conservative profile: leaves dotfiles, configs, and standalone source files untouched in place; organizes non-code clutter.",
			Categories:  []string{"Documents", "Images", "Archives", "Installers", "Media"},
		},
		{
			Name:        PresetDedupOnly,
			Title:       "Deduplicate Only",
			Description: "Leaves unique files untouched and quarantines byte-identical SHA-256 duplicates into _SORT_Duplicates/.",
			Categories:  []string{guard.QuarantineDirName},
		},
	}
}

// IsValidPreset checks whether name matches one of the supported presets.
func IsValidPreset(name string) bool {
	switch name {
	case PresetDownloadsClean, PresetDevSafe, PresetDedupOnly:
		return true
	default:
		return false
	}
}

// Options configures plan generation and execution.
type Options struct {
	Preset       string
	Workers      int
	TopLevelOnly bool
}

// DefaultOptions returns Dry-Run-ready defaults with downloads-clean and NumCPU workers.
func DefaultOptions() Options {
	return Options{
		Preset:  PresetDownloadsClean,
		Workers: runtime.NumCPU(),
	}
}

// PlannedMove represents a single safe file move operation in a Dry-Run or Live plan.
type PlannedMove struct {
	Source      string `json:"source"`
	RelSource   string `json:"rel_source"`
	Destination string `json:"destination"`
	RelDest     string `json:"rel_destination"`
	Category    string `json:"category"`
	Reason      string `json:"reason"`
	Size        int64  `json:"size_bytes"`
	Renamed     bool   `json:"collision_renamed,omitempty"`
}

// Plan holds the complete Dry-Run preview before any disk mutation occurs.
type Plan struct {
	Root                  string                   `json:"root"`
	RootProtected         bool                     `json:"root_protected"`
	Preset                string                   `json:"preset"`
	ScannedFiles          int                      `json:"scanned_files"`
	Protected             []guard.ProtectedProject `json:"protected_projects"`
	SkippedScan           []scanner.SkippedEntry   `json:"skipped_scan"`
	DuplicateGroups       int                      `json:"duplicate_groups"`
	DuplicateCount        int                      `json:"duplicate_count"`
	DuplicateReclaimBytes int64                    `json:"duplicate_reclaimable_bytes"`
	Moves                 []PlannedMove            `json:"moves"`
	TotalMoveBytes        int64                    `json:"total_move_bytes"`
	ByCategory            map[string]int           `json:"by_category"`
	UnchangedFiles        int                      `json:"unchanged_files"`
	DurationMS            float64                  `json:"duration_ms"`
}

// MoveFailure records a file that could not be moved during --apply (e.g., locked by an open app).
type MoveFailure struct {
	Source string `json:"source"`
	Error  string `json:"error"`
}

// ExecutionResult wraps a Plan along with Live execution outcomes and Undo journal metadata.
type ExecutionResult struct {
	Mode         string        `json:"mode"`
	Applied      bool          `json:"applied"`
	Plan         Plan          `json:"plan"`
	AppliedCount int           `json:"applied_count"`
	FailedMoves  []MoveFailure `json:"failed_moves,omitempty"`
	SessionID    string        `json:"undo_session_id,omitempty"`
	JournalPath  string        `json:"undo_journal_path,omitempty"`
}

var (
	docExts = toSet(".pdf", ".doc", ".docx", ".txt", ".md", ".rtf", ".odt", ".xls", ".xlsx", ".csv", ".ppt", ".pptx", ".epub")
	imgExts = toSet(".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".bmp", ".ico", ".tiff", ".tif", ".heic", ".raw")
	arcExts = toSet(".zip", ".rar", ".7z", ".tar", ".gz", ".tgz", ".bz2", ".xz", ".zst")
	insExts = toSet(".exe", ".msi", ".dmg", ".pkg", ".deb", ".rpm", ".appimage", ".iso")
	medExts = toSet(".mp4", ".mkv", ".mov", ".avi", ".webm", ".mp3", ".wav", ".flac", ".ogg", ".m4a", ".aac", ".blend", ".obj", ".stl", ".fbx")
	codExts = toSet(
		".go", ".py", ".js", ".ts", ".tsx", ".jsx", ".rs", ".c", ".cpp", ".h", ".hpp",
		".java", ".kt", ".cs", ".rb", ".php", ".sh", ".ps1", ".bat", ".cmd", ".sql",
		".json", ".yaml", ".yml", ".toml", ".xml", ".html", ".css", ".scss", ".ini", ".cfg", ".conf", ".lock",
	)

	devProtectedExact = toSet("makefile", "dockerfile", "cmakelists.txt", "license", "readme", "readme.md", "procfile")
)

// BuildPlan scans root, respects Project-Aware Guard, evaluates duplicates, and builds a deterministic Dry-Run Plan.
func BuildPlan(ctx context.Context, root string, opts Options) (Plan, error) {
	start := time.Now()
	if ctx == nil {
		ctx = context.Background()
	}

	preset := opts.Preset
	if preset == "" {
		preset = PresetDownloadsClean
	}
	if !IsValidPreset(preset) {
		return Plan{}, fmt.Errorf("invalid preset %q (valid: downloads-clean, dev-safe, dedup-only)", preset)
	}

	workers := opts.Workers
	if workers < 1 {
		workers = runtime.NumCPU()
	}

	scanOpts := scanner.DefaultOptions()
	scanOpts.Workers = workers
	if opts.TopLevelOnly {
		scanOpts.MaxDepth = 1
	}

	scanRes, err := scanner.Scan(ctx, root, scanOpts)
	if err != nil {
		return Plan{}, err
	}

	plan := Plan{
		Root:          scanRes.Root,
		RootProtected: scanRes.RootProtected,
		Preset:        preset,
		ScannedFiles:  len(scanRes.Files),
		Protected:     scanRes.Protected,
		SkippedScan:   scanRes.Skipped,
		Moves:         make([]PlannedMove, 0),
		ByCategory:    make(map[string]int),
	}

	if scanRes.RootProtected {
		plan.DurationMS = float64(time.Since(start).Microseconds()) / 1000.0
		return plan, nil
	}

	dedupRes, err := dedup.Find(ctx, scanRes.Files, dedup.Options{Workers: workers})
	if err != nil {
		return Plan{}, err
	}
	plan.DuplicateGroups = len(dedupRes.Groups)
	plan.DuplicateCount = dedupRes.DuplicateCount
	plan.DuplicateReclaimBytes = dedupRes.TotalReclaimableBytes

	reserved := make(map[string]struct{})

	if preset == PresetDedupOnly {
		quarantineDir := filepath.Join(scanRes.Root, guard.QuarantineDirName)
		dupPaths := make(map[string]struct{}, dedupRes.DuplicateCount)

		for _, g := range dedupRes.Groups {
			for _, dup := range g.Duplicates {
				dupPaths[dup.Path] = struct{}{}
				safeName := sanitizeFileName(dup.Name)
				dest, renamed := reserveAvailablePath(quarantineDir, safeName, reserved)
				relDest, _ := filepath.Rel(scanRes.Root, dest)

				plan.Moves = append(plan.Moves, PlannedMove{
					Source:      dup.Path,
					RelSource:   dup.RelPath,
					Destination: dest,
					RelDest:     relDest,
					Category:    guard.QuarantineDirName,
					Reason:      fmt.Sprintf("exact duplicate of %s (SHA-256 %s)", g.Original.RelPath, g.Hash[:12]),
					Size:        dup.Size,
					Renamed:     renamed,
				})
				plan.TotalMoveBytes += dup.Size
				plan.ByCategory[guard.QuarantineDirName]++
			}
		}
		plan.UnchangedFiles = len(scanRes.Files) - len(dupPaths)
		plan.DurationMS = float64(time.Since(start).Microseconds()) / 1000.0
		return plan, nil
	}

	for _, f := range scanRes.Files {
		category, skipReason := classifyFile(f, preset)
		if category == "" {
			_ = skipReason
			plan.UnchangedFiles++
			continue
		}

		// Idempotency: if file already lives directly under <root>/<category>/..., leave it in place!
		if isAlreadyInCategory(scanRes.Root, f.Path, category) {
			plan.UnchangedFiles++
			continue
		}

		destDir := filepath.Join(scanRes.Root, category)
		safeName := sanitizeFileName(f.Name)
		dest, renamed := reserveAvailablePath(destDir, safeName, reserved)
		relDest, _ := filepath.Rel(scanRes.Root, dest)

		extLabel := f.Ext
		if extLabel == "" {
			extLabel = "no-ext"
		}

		plan.Moves = append(plan.Moves, PlannedMove{
			Source:      f.Path,
			RelSource:   f.RelPath,
			Destination: dest,
			RelDest:     relDest,
			Category:    category,
			Reason:      fmt.Sprintf("preset %s (%s -> %s)", preset, extLabel, category),
			Size:        f.Size,
			Renamed:     renamed,
		})
		plan.TotalMoveBytes += f.Size
		plan.ByCategory[category]++
	}

	sort.Slice(plan.Moves, func(i, j int) bool {
		return plan.Moves[i].RelSource < plan.Moves[j].RelSource
	})

	plan.DurationMS = float64(time.Since(start).Microseconds()) / 1000.0
	return plan, nil
}

// Execute runs a Plan cleanly. When apply is false (Dry-Run default), zero disk writes occur.
// When apply is true, moves execute safely and a transactional Undo journal is persisted.
func Execute(plan Plan, apply bool) (ExecutionResult, error) {
	return ExecuteSelected(plan, apply, nil)
}

// ExecuteSelected executes either all moves in plan (when selectedSources is nil)
// or strictly the subset of source paths marked true in selectedSources.
func ExecuteSelected(plan Plan, apply bool, selectedSources map[string]bool) (ExecutionResult, error) {
	if !apply {
		return ExecutionResult{
			Mode:    "DRY-RUN",
			Applied: false,
			Plan:    plan,
		}, nil
	}

	res := ExecutionResult{
		Mode:    "LIVE",
		Applied: true,
		Plan:    plan,
	}

	if plan.RootProtected || len(plan.Moves) == 0 {
		return res, nil
	}

	recorded := make([]undo.RecordedMove, 0, len(plan.Moves))

	for _, mv := range plan.Moves {
		if selectedSources != nil && !selectedSources[mv.Source] {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(mv.Destination), 0o755); err != nil {
			res.FailedMoves = append(res.FailedMoves, MoveFailure{
				Source: mv.Source,
				Error:  err.Error(),
			})
			continue
		}

		// Final pre-move check to guarantee zero overwrites even if external process created a file mid-run
		finalDest := mv.Destination
		if _, statErr := os.Lstat(finalDest); statErr == nil {
			finalDest, _ = reserveAvailablePath(filepath.Dir(mv.Destination), filepath.Base(mv.Destination), map[string]struct{}{})
		}

		if err := os.Rename(mv.Source, finalDest); err != nil {
			res.FailedMoves = append(res.FailedMoves, MoveFailure{
				Source: mv.Source,
				Error:  err.Error(),
			})
			continue
		}

		res.AppliedCount++
		recorded = append(recorded, undo.RecordedMove{
			Source:      mv.Source,
			Destination: finalDest,
			Size:        mv.Size,
			Category:    mv.Category,
			Reason:      mv.Reason,
		})
	}

	if len(recorded) > 0 {
		sess, journalPath, err := undo.SaveSession(plan.Root, "organize", plan.Preset, recorded)
		if err != nil {
			return res, fmt.Errorf("moves applied (%d), but failed saving undo journal: %w", res.AppliedCount, err)
		}
		res.SessionID = sess.ID
		res.JournalPath = journalPath
	}

	return res, nil
}

func classifyFile(f scanner.FileEntry, preset string) (string, string) {
	lowerName := strings.ToLower(f.Name)

	if preset == PresetDevSafe {
		if strings.HasPrefix(f.Name, ".") {
			return "", "dotfile preserved in dev-safe"
		}
		if _, ok := devProtectedExact[lowerName]; ok {
			return "", "developer build/doc file preserved in dev-safe"
		}
		if _, ok := codExts[f.Ext]; ok {
			return "", "code/config file preserved in dev-safe"
		}
	}

	switch {
	case has(docExts, f.Ext):
		return "Documents", ""
	case has(imgExts, f.Ext):
		return "Images", ""
	case has(arcExts, f.Ext):
		return "Archives", ""
	case has(insExts, f.Ext):
		return "Installers", ""
	case has(medExts, f.Ext):
		return "Media", ""
	case has(codExts, f.Ext):
		if preset == PresetDownloadsClean {
			return "Code", ""
		}
		return "", "preserved"
	default:
		if preset == PresetDownloadsClean {
			return "Other", ""
		}
		return "", "unclassified file preserved in dev-safe"
	}
}

func isAlreadyInCategory(root, filePath, category string) bool {
	catPrefix := filepath.Clean(filepath.Join(root, category)) + string(filepath.Separator)
	cleanFile := filepath.Clean(filePath)
	return strings.HasPrefix(strings.ToLower(cleanFile), strings.ToLower(catPrefix))
}

func sanitizeFileName(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	for _, r := range name {
		switch r {
		case '<', '>', ':', '"', '/', '\\', '|', '?', '*':
			b.WriteByte('_')
		default:
			if r < 32 {
				continue
			}
			b.WriteRune(r)
		}
	}
	cleaned := strings.TrimSpace(b.String())
	if cleaned == "" || cleaned == "." || cleaned == ".." {
		return "unnamed_file"
	}
	return cleaned
}

func reserveAvailablePath(dir, filename string, reserved map[string]struct{}) (string, bool) {
	ext := filepath.Ext(filename)
	stem := strings.TrimSuffix(filename, ext)
	if stem == "" {
		stem = "file"
	}

	for attempt := 0; ; attempt++ {
		candidateName := filename
		renamed := false
		if attempt > 0 {
			candidateName = fmt.Sprintf("%s_%d%s", stem, attempt, ext)
			renamed = true
		}
		full := filepath.Join(dir, candidateName)
		key := strings.ToLower(full)
		if _, taken := reserved[key]; taken {
			continue
		}
		if _, err := os.Lstat(full); os.IsNotExist(err) {
			reserved[key] = struct{}{}
			return full, renamed
		}
	}
}

func toSet(items ...string) map[string]struct{} {
	m := make(map[string]struct{}, len(items))
	for _, it := range items {
		m[it] = struct{}{}
	}
	return m
}

func has(m map[string]struct{}, key string) bool {
	_, ok := m[key]
	return ok
}
