package gui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sort-cli/internal/dedup"
	"sort-cli/internal/guard"
	"sort-cli/internal/organizer"
	"sort-cli/internal/scanner"
	"sort-cli/internal/search"
	"sort-cli/internal/undo"
)

// Controller exposes all native S.O.R.T. Studio actions directly in Go memory
// without needing an external browser or localhost port on Windows.
type Controller struct {
	Version    string
	InitialDir string
}

// NewController constructs a Studio Controller with smart initial path detection.
func NewController(initialDir, version string) *Controller {
	return &Controller{
		Version:    version,
		InitialDir: resolveInitialDirectory(initialDir),
	}
}

// Bootstrap returns initial desktop app configuration, quick folders, and presets.
func (c *Controller) Bootstrap() map[string]any {
	return map[string]any{
		"version":       c.Version,
		"initial_path":  c.InitialDir,
		"quick_folders": discoverQuickFolders(),
		"presets":       organizer.Presets(),
	}
}

// ScanAndPlan computes the full Dry-Run organization preview, duplicates, and Undo history.
func (c *Controller) ScanAndPlan(targetPath, preset string, recursive bool) (map[string]any, error) {
	if strings.TrimSpace(targetPath) == "" {
		targetPath = c.InitialDir
	}
	if strings.TrimSpace(preset) == "" {
		preset = organizer.PresetDownloadsClean
	}

	ctx := context.Background()
	plan, err := organizer.BuildPlan(ctx, targetPath, organizer.Options{
		Preset:       preset,
		TopLevelOnly: !recursive,
	})
	if err != nil {
		return nil, err
	}

	fullScan, err := scanner.Scan(ctx, plan.Root, scanner.DefaultOptions())
	if err != nil {
		return nil, err
	}
	dedupRes, err := dedup.Find(ctx, fullScan.Files, dedup.DefaultOptions())
	if err != nil {
		return nil, err
	}
	sessions, _ := undo.ListSessions(plan.Root)

	catBytes := make(map[string]int64)
	for _, mv := range plan.Moves {
		catBytes[mv.Category] += mv.Size
	}

	return map[string]any{
		"plan":           plan,
		"category_bytes": catBytes,
		"dedup":          dedupRes,
		"protected_all":  fullScan.Protected,
		"sessions":       sessions,
	}, nil
}

// ApplyMoves executes the selected file moves and writes a reversible .sort_history journal.
func (c *Controller) ApplyMoves(targetPath, preset string, recursive bool, selectedSources []string) (organizer.ExecutionResult, error) {
	plan, err := organizer.BuildPlan(context.Background(), targetPath, organizer.Options{
		Preset:       preset,
		TopLevelOnly: !recursive,
	})
	if err != nil {
		return organizer.ExecutionResult{}, err
	}

	var sel map[string]bool
	if selectedSources != nil {
		sel = make(map[string]bool, len(selectedSources))
		for _, src := range selectedSources {
			sel[filepath.Clean(src)] = true
		}
	}
	return organizer.ExecuteSelected(plan, true, sel)
}

// QuarantineDuplicates isolates selected duplicate files safely into _SORT_Duplicates/ with Undo logging.
func (c *Controller) QuarantineDuplicates(targetPath string, selectedSources []string) (map[string]any, error) {
	ctx := context.Background()
	scanRes, err := scanner.Scan(ctx, targetPath, scanner.DefaultOptions())
	if err != nil {
		return nil, err
	}
	dedupRes, err := dedup.Find(ctx, scanRes.Files, dedup.DefaultOptions())
	if err != nil {
		return nil, err
	}

	filtered := dedupRes.Groups
	if len(selectedSources) > 0 {
		allow := make(map[string]bool, len(selectedSources))
		for _, p := range selectedSources {
			allow[filepath.Clean(p)] = true
		}
		filtered = make([]dedup.Group, 0, len(dedupRes.Groups))
		for _, g := range dedupRes.Groups {
			var dups []scanner.FileEntry
			for _, d := range g.Duplicates {
				if allow[filepath.Clean(d.Path)] {
					dups = append(dups, d)
				}
			}
			if len(dups) > 0 {
				g.Duplicates = dups
				filtered = append(filtered, g)
			}
		}
	}

	moves, err := dedup.PlanOrApplyQuarantine(scanRes.Root, filtered, true)
	if err != nil {
		return nil, err
	}

	var recorded []undo.RecordedMove
	for _, mv := range moves {
		if mv.Applied {
			recorded = append(recorded, undo.RecordedMove{
				Source:      mv.Source,
				Destination: mv.Destination,
				Size:        mv.Size,
				Category:    guard.QuarantineDirName,
				Reason:      "sha256:" + mv.Hash[:12],
			})
		}
	}

	var sessionID string
	if len(recorded) > 0 {
		sess, _, saveErr := undo.SaveSession(scanRes.Root, "dedup", "", recorded)
		if saveErr != nil {
			return nil, saveErr
		}
		sessionID = sess.ID
	}

	return map[string]any{
		"quarantined_count": len(recorded),
		"undo_session_id":   sessionID,
		"moves":             moves,
	}, nil
}

// SearchFiles executes instant filename + streaming full-text search.
func (c *Controller) SearchFiles(targetPath, query, ext string) (search.Result, error) {
	if strings.TrimSpace(query) == "" {
		return search.Result{Root: targetPath, Hits: []search.Hit{}}, nil
	}
	opts := search.DefaultOptions(query)
	opts.Extensions = search.ParseExtensions(ext)
	return search.Search(context.Background(), targetPath, opts)
}

// UndoSession reverses a recorded session from .sort_history/ in LIFO order.
func (c *Controller) UndoSession(targetPath, sessionID string) (undo.RollbackReport, error) {
	if strings.TrimSpace(sessionID) == "" {
		sessionID = "latest"
	}
	return undo.Rollback(targetPath, sessionID, false)
}

// RevealPath highlights a file or opens a folder in the OS native File Manager (Explorer / Finder).
func (c *Controller) RevealPath(target string) error {
	cleaned := filepath.Clean(target)
	info, err := os.Stat(cleaned)
	if err != nil {
		return fmt.Errorf("percorso non trovato: %w", err)
	}
	return revealInFileManager(cleaned, info.IsDir())
}

// CreateDemoSandbox builds a safe, realistic playground folder with loose files, exact duplicates,
// and an embedded .git project so users can test S.O.R.T. live in 1 click without touching real files.
func (c *Controller) CreateDemoSandbox() (string, error) {
	baseDir := os.TempDir()
	if home, err := os.UserHomeDir(); err == nil {
		dl := filepath.Join(home, "Downloads")
		if info, statErr := os.Stat(dl); statErr == nil && info.IsDir() {
			baseDir = dl
		}
	}

	demoRoot := filepath.Join(baseDir, "SORT_Demo_Sicura")
	if err := os.MkdirAll(demoRoot, 0o755); err != nil {
		return "", err
	}

	// Sample loose documents, images, archives, code, and exact SHA-256 duplicates
	dupContent := []byte("DOCUMENTO-FATTURA-IDENTICO-SHA256-DEMO-2026-CONTENUTO-REALE")
	files := map[string][]byte{
		"Appunti_Esame_Reti_2026.pdf":     []byte("%PDF-1.5 Appunti completi protocolli TCP/IP e sicurezza di rete"),
		"Fattura_Hosting_Cloud.pdf":       dupContent,
		"Fattura_Hosting_Cloud_Copia.pdf": dupContent,
		"Preventivo_Cliente_Q4.docx":      []byte("Preventivo sviluppo piattaforma software modulare"),
		"Mockup_Interfaccia_v2.png":       []byte("\x89PNG\r\n\x1a\nMOCKUP_DESIGN_PREVIEW"),
		"Backup_Vecchi_Slide.zip":         []byte("PK\x03\x04ARCHIVE_DEMO_PAYLOAD"),
		"Query_Report_Vendite.sql":        []byte("SELECT region, SUM(total) FROM orders GROUP BY region;"),
		"Note_Riunione_Team.md":           []byte("# Riunione Team\nRicordarsi di testare la funzione di ricerca veloce e Undo!\n"),
	}

	for name, body := range files {
		if err := os.WriteFile(filepath.Join(demoRoot, name), body, 0o644); err != nil {
			return "", err
		}
	}

	// Embedded real developer project (.git + package.json) that MUST remain [PROTECTED]
	repoDir := filepath.Join(demoRoot, "progetto-webapp-react")
	if err := os.MkdirAll(filepath.Join(repoDir, ".git"), 0o755); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Join(repoDir, "src"), 0o755); err != nil {
		return "", err
	}
	_ = os.WriteFile(filepath.Join(repoDir, "package.json"), []byte("{\n  \"name\": \"progetto-webapp-react\",\n  \"private\": true\n}\n"), 0o644)
	_ = os.WriteFile(filepath.Join(repoDir, "src", "App.tsx"), []byte("export function App() { return <div>Codice Protetto!</div>; }\n"), 0o644)

	return demoRoot, nil
}
