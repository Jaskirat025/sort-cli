package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"sort-cli/internal/dedup"
	"sort-cli/internal/gui"
	"sort-cli/internal/metrics"
	"sort-cli/internal/organizer"
	"sort-cli/internal/scanner"
	"sort-cli/internal/search"
	"sort-cli/internal/ui"
	"sort-cli/internal/undo"
)

const (
	appName    = "S.O.R.T."
	appTagline = "Smart Organizer & Retrieval Toolkit"
	appVersion = "1.2.0"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "sort: error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return runGUI(nil, stdout, stderr)
	}

	switch args[0] {
	case "-h", "--help", "help":
		printUsage(stdout)
		return nil
	case "-v", "--version", "version":
		printVersion(stdout)
		return nil
	case "gui", "studio":
		return runGUI(args[1:], stdout, stderr)
	case "scan":
		return runScan(args[1:], stdout, stderr)
	case "organize":
		return runOrganize(args[1:], stdout, stderr)
	case "dedup":
		return runDedup(args[1:], stdout, stderr)
	case "search":
		return runSearch(args[1:], stdout, stderr)
	case "undo":
		return runUndo(args[1:], stdout, stderr)
	case "ui", "tui":
		return runUI(args[1:], stdout, stderr)
	default:
		printUsage(stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runScan(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("scan", stderr)
	workers := fs.Int("workers", runtime.NumCPU(), "Worker pool size for directory traversal")
	jsonOut := fs.Bool("json", false, "Emit structured JSON summary")
	syncMetrics := fs.Bool("sync-metrics", false, "Sync anonymous run telemetry to TIGER_DB_URL if configured")

	pos, err := parseFlexible(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	target, err := resolveTargetDir(firstOrDefault(pos, "."))
	if err != nil {
		return err
	}

	opts := scanner.DefaultOptions()
	opts.Workers = clampWorkers(*workers)

	scanRes, err := scanner.Scan(context.Background(), target, opts)
	if err != nil {
		return err
	}
	dedupRes, err := dedup.Find(context.Background(), scanRes.Files, dedup.Options{
		Workers: opts.Workers,
	})
	if err != nil {
		return err
	}
	metrics.Sync(context.Background(), *syncMetrics, metrics.Event{
		Command:           "scan",
		ScannedFiles:      len(scanRes.Files),
		ProtectedProjects: len(scanRes.Protected),
		DuplicateCount:    dedupRes.DuplicateCount,
		ReclaimableBytes:  dedupRes.TotalReclaimableBytes,
		DurationMS:        scanRes.DurationMS + dedupRes.DurationMS,
	})

	if *jsonOut {
		payload := struct {
			Mode  string         `json:"mode"`
			Scan  scanner.Result `json:"scan"`
			Dedup dedup.Result   `json:"dedup"`
		}{
			Mode:  "DRY-RUN",
			Scan:  scanRes,
			Dedup: dedupRes,
		}
		return writeJSON(stdout, payload)
	}

	fmt.Fprintf(stdout, "[DRY-RUN] %s scan // %s\n", appName, scanRes.Root)
	fmt.Fprintf(stdout, "  Files discovered   : %d (%s)\n", len(scanRes.Files), formatBytes(scanRes.TotalBytes))
	fmt.Fprintf(stdout, "  Protected projects : %d\n", len(scanRes.Protected))
	for _, p := range scanRes.Protected {
		fmt.Fprintf(stdout, "    [PROTECTED] %s (%s)\n", p.RelPath, strings.Join(p.Markers, ", "))
	}
	fmt.Fprintf(stdout, "  Exact duplicates   : %d (%s reclaimable across %d groups)\n",
		dedupRes.DuplicateCount, formatBytes(dedupRes.TotalReclaimableBytes), len(dedupRes.Groups))
	if len(scanRes.Skipped) > 0 {
		fmt.Fprintf(stdout, "  Skipped items      : %d\n", len(scanRes.Skipped))
	}
	fmt.Fprintf(stdout, "  Completed in       : %.2f ms\n", scanRes.DurationMS+dedupRes.DurationMS)
	return nil
}

func runOrganize(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("organize", stderr)
	preset := fs.String("preset", organizer.PresetDownloadsClean, "Preset profile: downloads-clean | dev-safe | dedup-only")
	apply := fs.Bool("apply", false, "Execute planned moves on disk (defaults to safe Dry-Run)")
	topLevel := fs.Bool("top-level", false, "Organize only loose files in the root folder, preserving personal subfolders")
	workers := fs.Int("workers", runtime.NumCPU(), "Worker pool size for scanning and deduplication")
	jsonOut := fs.Bool("json", false, "Emit structured JSON plan/report")
	syncMetrics := fs.Bool("sync-metrics", false, "Sync anonymous run telemetry to TIGER_DB_URL if configured")

	pos, err := parseFlexible(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if !organizer.IsValidPreset(*preset) {
		return fmt.Errorf("invalid preset %q (valid: downloads-clean, dev-safe, dedup-only)", *preset)
	}

	target, err := resolveTargetDir(firstOrDefault(pos, "."))
	if err != nil {
		return err
	}

	plan, err := organizer.BuildPlan(context.Background(), target, organizer.Options{
		Preset:       *preset,
		Workers:      clampWorkers(*workers),
		TopLevelOnly: *topLevel,
	})
	if err != nil {
		return err
	}

	execRes, err := organizer.Execute(plan, *apply)
	if err != nil {
		return err
	}
	metrics.Sync(context.Background(), *syncMetrics, metrics.Event{
		Command:           "organize",
		Preset:            plan.Preset,
		ScannedFiles:      plan.ScannedFiles,
		ProtectedProjects: len(plan.Protected),
		DuplicateCount:    plan.DuplicateCount,
		ReclaimableBytes:  plan.DuplicateReclaimBytes,
		DurationMS:        plan.DurationMS,
	})

	if *jsonOut {
		return writeJSON(stdout, execRes)
	}

	fmt.Fprintf(stdout, "[%s] %s organize // %s (preset=%s)\n", execRes.Mode, appName, plan.Root, plan.Preset)
	if plan.RootProtected {
		fmt.Fprintf(stdout, "  [PROTECTED] Target directory itself is a project repository — 0 files touched.\n")
		return nil
	}

	fmt.Fprintf(stdout, "  Scanned files      : %d | Protected projects: %d | Planned moves: %d (%s)\n",
		plan.ScannedFiles, len(plan.Protected), len(plan.Moves), formatBytes(plan.TotalMoveBytes))
	for _, p := range plan.Protected {
		fmt.Fprintf(stdout, "    [PROTECTED] %s (%s)\n", p.RelPath, strings.Join(p.Markers, ", "))
	}
	for _, mv := range plan.Moves {
		fmt.Fprintf(stdout, "    %s -> %s\n", mv.RelSource, mv.RelDest)
	}

	if !*apply {
		if len(plan.Moves) > 0 {
			fmt.Fprintf(stdout, "  Preview complete (Dry-Run). Re-run with --apply to execute %d move(s).\n", len(plan.Moves))
		} else {
			fmt.Fprintf(stdout, "  Directory is already clean under preset %q.\n", plan.Preset)
		}
		return nil
	}

	fmt.Fprintf(stdout, "  Applied moves      : %d", execRes.AppliedCount)
	if execRes.SessionID != "" {
		fmt.Fprintf(stdout, " (undo session: %s)", execRes.SessionID)
	}
	fmt.Fprintln(stdout)
	if len(execRes.FailedMoves) > 0 {
		fmt.Fprintf(stdout, "  Skipped/locked     : %d\n", len(execRes.FailedMoves))
	}
	return nil
}

func runDedup(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("dedup", stderr)
	apply := fs.Bool("apply", false, "Quarantine duplicates into _SORT_Duplicates/ (defaults to safe Dry-Run)")
	workers := fs.Int("workers", runtime.NumCPU(), "Worker pool size for size-first SHA-256 hashing")
	jsonOut := fs.Bool("json", false, "Emit structured JSON duplicate groups")
	syncMetrics := fs.Bool("sync-metrics", false, "Sync anonymous run telemetry to TIGER_DB_URL if configured")

	pos, err := parseFlexible(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	target, err := resolveTargetDir(firstOrDefault(pos, "."))
	if err != nil {
		return err
	}

	mode := "DRY-RUN"
	if *apply {
		mode = "LIVE"
	}

	wCount := clampWorkers(*workers)
	scanOpts := scanner.DefaultOptions()
	scanOpts.Workers = wCount

	scanRes, err := scanner.Scan(context.Background(), target, scanOpts)
	if err != nil {
		return err
	}
	dedupRes, err := dedup.Find(context.Background(), scanRes.Files, dedup.Options{Workers: wCount})
	if err != nil {
		return err
	}
	moves, err := dedup.PlanOrApplyQuarantine(target, dedupRes.Groups, *apply)
	if err != nil {
		return err
	}

	var undoSessionID string
	if *apply && len(moves) > 0 {
		var recorded []undo.RecordedMove
		for _, mv := range moves {
			if mv.Applied {
				recorded = append(recorded, undo.RecordedMove{
					Source:      mv.Source,
					Destination: mv.Destination,
					Size:        mv.Size,
					Category:    "_SORT_Duplicates",
					Reason:      "sha256:" + mv.Hash[:12],
				})
			}
		}
		if len(recorded) > 0 {
			sess, _, saveErr := undo.SaveSession(target, "dedup", "", recorded)
			if saveErr != nil {
				return saveErr
			}
			undoSessionID = sess.ID
		}
	}
	metrics.Sync(context.Background(), *syncMetrics, metrics.Event{
		Command:           "dedup",
		ScannedFiles:      dedupRes.TotalInputFiles,
		ProtectedProjects: len(scanRes.Protected),
		DuplicateCount:    dedupRes.DuplicateCount,
		ReclaimableBytes:  dedupRes.TotalReclaimableBytes,
		DurationMS:        scanRes.DurationMS + dedupRes.DurationMS,
	})

	if *jsonOut {
		payload := struct {
			Mode          string                 `json:"mode"`
			Protected     int                    `json:"protected_projects"`
			UndoSessionID string                 `json:"undo_session_id,omitempty"`
			Dedup         dedup.Result           `json:"dedup"`
			Moves         []dedup.QuarantineMove `json:"moves"`
		}{
			Mode:          mode,
			Protected:     len(scanRes.Protected),
			UndoSessionID: undoSessionID,
			Dedup:         dedupRes,
			Moves:         moves,
		}
		return writeJSON(stdout, payload)
	}

	fmt.Fprintf(stdout, "[%s] %s dedup // %s\n", mode, appName, scanRes.Root)
	fmt.Fprintf(stdout, "  Scanned files      : %d (hashed %d size-collision candidates)\n",
		dedupRes.TotalInputFiles, dedupRes.HashedFiles)
	fmt.Fprintf(stdout, "  Duplicate groups   : %d (%d extra copies, %s reclaimable)\n",
		len(dedupRes.Groups), dedupRes.DuplicateCount, formatBytes(dedupRes.TotalReclaimableBytes))
	for _, g := range dedupRes.Groups {
		fmt.Fprintf(stdout, "    SHA-256 %s...  keep=%s  copies=%d (%s)\n",
			g.Hash[:12], g.Original.RelPath, len(g.Duplicates), formatBytes(g.ReclaimableBytes))
	}
	if !*apply && len(moves) > 0 {
		fmt.Fprintf(stdout, "  Preview only: pass --apply to quarantine %d duplicate(s) into _SORT_Duplicates/.\n", len(moves))
	} else if *apply && len(moves) > 0 {
		fmt.Fprintf(stdout, "  Quarantined %d duplicate(s) into _SORT_Duplicates/.\n", len(moves))
	}
	return nil
}

func runSearch(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("search", stderr)
	ext := fs.String("ext", "", "Comma-separated extension filter (e.g. .go,.md,.pdf)")
	minSize := fs.Int64("min-size", 0, "Minimum file size in bytes")
	maxSize := fs.Int64("max-size", 10*1024*1024, "Maximum file size in bytes to scan")
	caseSensitive := fs.Bool("case-sensitive", false, "Match query case-sensitively")
	maxResults := fs.Int("limit", 250, "Maximum number of hits to return")
	workers := fs.Int("workers", runtime.NumCPU(), "Worker pool size for content search")
	jsonOut := fs.Bool("json", false, "Emit structured JSON search hits")

	pos, err := parseFlexible(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if len(pos) == 0 || strings.TrimSpace(pos[0]) == "" {
		return errors.New("search requires a non-empty <query> argument (usage: sort search <query> [path])")
	}

	query := pos[0]
	rawPath := "."
	if len(pos) > 1 {
		rawPath = pos[1]
	}
	target, err := resolveTargetDir(rawPath)
	if err != nil {
		return err
	}

	opts := search.DefaultOptions(query)
	opts.Extensions = search.ParseExtensions(*ext)
	opts.MinSize = *minSize
	opts.MaxSize = *maxSize
	opts.CaseSensitive = *caseSensitive
	opts.MaxResults = *maxResults
	opts.Workers = clampWorkers(*workers)

	res, err := search.Search(context.Background(), target, opts)
	if err != nil {
		return err
	}

	if *jsonOut {
		return writeJSON(stdout, res)
	}

	fmt.Fprintf(stdout, "[SEARCH] %s query=%q // %s\n", appName, res.Query, res.Root)
	fmt.Fprintf(stdout, "  Hits: %d | Scanned: %d | Text inspected: %d | Time: %.2f ms\n",
		len(res.Hits), res.ScannedFiles, res.InspectedText, res.DurationMS)
	for _, h := range res.Hits {
		if h.MatchType == "filename" {
			fmt.Fprintf(stdout, "    [FILE] %s (%s)\n", h.RelPath, formatBytes(h.Size))
		} else {
			fmt.Fprintf(stdout, "    [L%-4d] %s — %s\n", h.Line, h.RelPath, h.Snippet)
		}
	}
	if res.Truncated {
		fmt.Fprintf(stdout, "  (output capped at %d hits; refine query or raise --limit)\n", *maxResults)
	}
	return nil
}

func runUndo(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("undo", stderr)
	session := fs.String("session", "latest", "Journal session ID to restore (defaults to latest)")
	listOnly := fs.Bool("list", false, "List recorded undo sessions in .sort_history/")
	dryRun := fs.Bool("dry-run", false, "Preview rollback operations without moving files")
	jsonOut := fs.Bool("json", false, "Emit structured JSON rollback report")

	pos, err := parseFlexible(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	target, err := resolveTargetDir(firstOrDefault(pos, "."))
	if err != nil {
		return err
	}

	if *listOnly {
		sessions, err := undo.ListSessions(target)
		if err != nil {
			return err
		}
		if *jsonOut {
			return writeJSON(stdout, sessions)
		}
		fmt.Fprintf(stdout, "[HISTORY] %s undo sessions // %s (%d total)\n", appName, target, len(sessions))
		for _, s := range sessions {
			fmt.Fprintf(stdout, "  %s  cmd=%-8s  ops=%d (%s)  at=%s\n",
				s.ID, s.Command, s.OperationCount, formatBytes(s.TotalBytes), s.CreatedAt.Format("2006-01-02 15:04:05 UTC"))
		}
		return nil
	}

	mode := "ROLLBACK"
	if *dryRun {
		mode = "DRY-RUN"
	}

	rep, err := undo.Rollback(target, *session, *dryRun)
	if err != nil {
		if errors.Is(err, undo.ErrNoSessions) {
			if *jsonOut {
				return writeJSON(stdout, undo.RollbackReport{Root: target, DryRun: *dryRun})
			}
			fmt.Fprintf(stdout, "[%s] %s undo // %s — no undo sessions found in .sort_history/\n", mode, appName, target)
			return nil
		}
		return err
	}

	if *jsonOut {
		return writeJSON(stdout, rep)
	}

	fmt.Fprintf(stdout, "[%s] %s undo // session=%s\n", mode, appName, rep.SessionID)
	fmt.Fprintf(stdout, "  Restored files     : %d | Skipped: %d | Errors: %d\n",
		rep.RestoredCount, rep.SkippedCount, rep.ErrorCount)
	return nil
}

func runGUI(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("gui", stderr)
	port := fs.Int("port", 0, "Local port on 127.0.0.1 (0 selects an available port automatically)")
	noOpen := fs.Bool("no-open", false, "Do not open desktop window automatically")

	pos, err := parseFlexible(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	rawDir := ""
	if len(pos) > 0 {
		resolved, dirErr := resolveTargetDir(pos[0])
		if dirErr != nil {
			return dirErr
		}
		rawDir = resolved
	}

	return gui.Launch(gui.Options{
		InitialDir:  rawDir,
		Version:     appVersion,
		OpenBrowser: !*noOpen,
		Port:        *port,
	}, stdout)
}

func runUI(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("ui", stderr)
	pos, err := parseFlexible(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	target, err := resolveTargetDir(firstOrDefault(pos, "."))
	if err != nil {
		return err
	}

	return ui.Launch(target, appVersion, stdout)
}

func newFlagSet(name string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet("sort "+name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	return fs
}

// parseFlexible allows flags to appear before or after positional arguments.
func parseFlexible(fs *flag.FlagSet, args []string) ([]string, error) {
	boolFlags := make(map[string]bool)
	fs.VisitAll(func(f *flag.Flag) {
		if bf, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && bf.IsBoolFlag() {
			boolFlags[f.Name] = true
		}
	})

	var flagArgs []string
	var posArgs []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			posArgs = append(posArgs, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			posArgs = append(posArgs, arg)
			continue
		}

		trimmed := strings.TrimLeft(arg, "-")
		if trimmed == "h" || trimmed == "help" {
			flagArgs = append(flagArgs, arg)
			continue
		}
		if strings.Contains(trimmed, "=") {
			flagArgs = append(flagArgs, arg)
			continue
		}

		flagArgs = append(flagArgs, arg)
		if !boolFlags[trimmed] && i+1 < len(args) {
			i++
			flagArgs = append(flagArgs, args[i])
		}
	}

	if err := fs.Parse(flagArgs); err != nil {
		return nil, err
	}
	posArgs = append(posArgs, fs.Args()...)
	return posArgs, nil
}

func resolveTargetDir(raw string) (string, error) {
	cleaned := filepath.Clean(raw)
	abs, err := filepath.Abs(cleaned)
	if err != nil {
		return "", fmt.Errorf("resolve path %q: %w", raw, err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("cannot access %q: %w", abs, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("target %q is not a directory", abs)
	}
	return abs, nil
}

func clampWorkers(n int) int {
	if n < 1 {
		return 1
	}
	return n
}

func firstOrDefault(items []string, fallback string) string {
	if len(items) > 0 && strings.TrimSpace(items[0]) != "" {
		return items[0]
	}
	return fallback
}

func printVersion(w io.Writer) {
	fmt.Fprintf(w, "%s (%s) v%s [%s/%s, %s]\n",
		appName, appTagline, appVersion, runtime.GOOS, runtime.GOARCH, runtime.Version())
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, `%s — %s (v%s)

USAGE
  sort [command] [flags] [path]

COMMANDS
  gui [path]                Launch visual S.O.R.T. Desktop Studio window (default on double-click / no args)
  ui  [path]                Launch interactive Terminal HUD (Bubble Tea TUI)
  scan [path]               Inspect directory, detect protected projects, preview telemetry
  organize [path]           Build Dry-Run organization plan (pass --apply to execute)
  dedup [path]              Find exact duplicates via size-first SHA-256 (pass --apply to quarantine)
  search <query> [path]     Instant local filename and full-text content search
  undo [path]               Restore last applied session from .sort_history/ journal
  version                   Print binary version and target platform

SAFETY DEFAULTS
  * Dry-Run is active by default on organize and dedup (--apply required to modify disk).
  * Project-Aware Guard skips repositories (.git, go.mod, package.json, Cargo.toml, .venv).
  * Every --apply writes a reversible JSON journal to .sort_history/.

Run "sort <command> --help" for command-specific flags.
`, appName, appTagline, appVersion)
}
