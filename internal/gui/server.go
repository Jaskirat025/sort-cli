package gui

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"

	"sort-cli/internal/dedup"
	"sort-cli/internal/guard"
	"sort-cli/internal/organizer"
	"sort-cli/internal/scanner"
	"sort-cli/internal/search"
	"sort-cli/internal/undo"
)

//go:embed web/*
var embeddedWeb embed.FS

// Options configures the local S.O.R.T. Studio desktop server.
type Options struct {
	InitialDir  string
	Version     string
	OpenBrowser bool
	Port        int // 0 selects an ephemeral loopback port on 127.0.0.1
}

type quickFolder struct {
	Label string `json:"label"`
	Path  string `json:"path"`
}

type folderEntry struct {
	Name      string   `json:"name"`
	Path      string   `json:"path"`
	Protected bool     `json:"protected"`
	Markers   []string `json:"markers,omitempty"`
}

// Server hosts the loopback-only HTTP API and embedded Studio frontend.
type Server struct {
	version    string
	initialDir string
	csrfToken  string
	mux        *http.ServeMux
}

// NewServer constructs a CSRF-protected local Studio Server.
func NewServer(initialDir, version string) (*Server, error) {
	tokBytes := make([]byte, 16)
	if _, err := rand.Read(tokBytes); err != nil {
		return nil, fmt.Errorf("generate session token: %w", err)
	}

	resolved := resolveInitialDirectory(initialDir)

	s := &Server{
		version:    version,
		initialDir: resolved,
		csrfToken:  hex.EncodeToString(tokBytes),
		mux:        http.NewServeMux(),
	}
	s.routes()
	return s, nil
}

// Handler returns the HTTP handler for testing and serving.
func (s *Server) Handler() http.Handler {
	return s.mux
}

// Launch opens the native OS desktop Studio window on Windows (zero browser, zero localhost port),
// falling back to local Studio only on non-Windows platforms.
func Launch(opts Options, stdout io.Writer) error {
	return LaunchNative(opts, stdout)
}

// LaunchServerFallback serves Studio over loopback for non-Windows platforms or headless tests.
func LaunchServerFallback(opts Options, stdout io.Writer) error {
	srv, err := NewServer(opts.InitialDir, opts.Version)
	if err != nil {
		return err
	}

	addr := fmt.Sprintf("127.0.0.1:%d", opts.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("bind local studio port: %w", err)
	}
	defer ln.Close()

	url := "http://" + ln.Addr().String()
	fmt.Fprintf(stdout, "[STUDIO] S.O.R.T. Desktop Studio v%s active at %s (target=%s)\n",
		opts.Version, url, srv.initialDir)
	fmt.Fprintf(stdout, "         Keep this background process open while using Studio, or press Ctrl+C to quit.\n")

	httpSrv := &http.Server{
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	if opts.OpenBrowser {
		go func() {
			time.Sleep(120 * time.Millisecond)
			_ = openDesktopWindow(url)
		}()
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(ctx)
	}()

	err = httpSrv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *Server) routes() {
	subFS, err := fs.Sub(embeddedWeb, "web")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(subFS))

	s.mux.Handle("/", fileServer)
	s.mux.HandleFunc("/api/bootstrap", s.handleBootstrap)
	s.mux.HandleFunc("/api/folders", s.handleFolders)
	s.mux.HandleFunc("/api/plan", s.handlePlan)
	s.mux.HandleFunc("/api/apply", s.requireToken(s.handleApply))
	s.mux.HandleFunc("/api/dedup-apply", s.requireToken(s.handleDedupApply))
	s.mux.HandleFunc("/api/search", s.requireToken(s.handleSearch))
	s.mux.HandleFunc("/api/undo", s.requireToken(s.handleUndo))
	s.mux.HandleFunc("/api/open", s.requireToken(s.handleOpenInOS))
	s.mux.HandleFunc("/api/create-demo", s.requireToken(s.handleCreateDemo))
}

func (s *Server) handleCreateDemo(w http.ResponseWriter, r *http.Request) {
	ctrl := NewController(s.initialDir, s.version)
	demoPath, err := ctrl.CreateDemoSandbox()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSONResp(w, http.StatusOK, map[string]string{"path": demoPath})
}

func (s *Server) requireToken(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "POST required")
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			if !strings.HasPrefix(origin, "http://127.0.0.1:") && !strings.HasPrefix(origin, "http://localhost:") {
				writeErr(w, http.StatusForbidden, "cross-origin request blocked")
				return
			}
		}
		if r.Header.Get("X-Sort-Token") != s.csrfToken {
			writeErr(w, http.StatusForbidden, "invalid session token")
			return
		}
		next(w, r)
	}
}

func (s *Server) handleBootstrap(w http.ResponseWriter, r *http.Request) {
	writeJSONResp(w, http.StatusOK, map[string]any{
		"version":       s.version,
		"csrf_token":    s.csrfToken,
		"initial_path":  s.initialDir,
		"quick_folders": discoverQuickFolders(),
		"presets":       organizer.Presets(),
	})
}

func (s *Server) handleFolders(w http.ResponseWriter, r *http.Request) {
	rawPath := strings.TrimSpace(r.URL.Query().Get("path"))
	if rawPath == "" {
		rawPath = s.initialDir
	}

	// Special virtual root for listing Windows drives
	if rawPath == "::drives::" && runtime.GOOS == "windows" {
		var drives []folderEntry
		for c := 'A'; c <= 'Z'; c++ {
			drive := fmt.Sprintf("%c:\\", c)
			if info, err := os.Stat(drive); err == nil && info.IsDir() {
				drives = append(drives, folderEntry{Name: drive, Path: drive})
			}
		}
		writeJSONResp(w, http.StatusOK, map[string]any{
			"current": "Computer",
			"parent":  "",
			"folders": drives,
		})
		return
	}

	abs, err := filepath.Abs(filepath.Clean(rawPath))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("cannot read folder: %v", err))
		return
	}

	parent := filepath.Dir(abs)
	if parent == abs {
		if runtime.GOOS == "windows" {
			parent = "::drives::"
		} else {
			parent = ""
		}
	}

	folders := make([]folderEntry, 0)
	for _, e := range entries {
		if !e.IsDir() || (e.Type()&os.ModeSymlink != 0) {
			continue
		}
		name := e.Name()
		if guard.IsInternalDir(name) || strings.HasPrefix(name, ".") {
			continue
		}
		full := filepath.Join(abs, name)
		markers, prot, _ := guard.InspectDir(full)
		folders = append(folders, folderEntry{
			Name:      name,
			Path:      full,
			Protected: prot,
			Markers:   markers,
		})
	}

	sort.Slice(folders, func(i, j int) bool {
		return strings.ToLower(folders[i].Name) < strings.ToLower(folders[j].Name)
	})

	writeJSONResp(w, http.StatusOK, map[string]any{
		"current": abs,
		"parent":  parent,
		"folders": folders,
	})
}

func (s *Server) handlePlan(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	rawPath := strings.TrimSpace(q.Get("path"))
	if rawPath == "" {
		rawPath = s.initialDir
	}
	preset := strings.TrimSpace(q.Get("preset"))
	if preset == "" {
		preset = organizer.PresetDownloadsClean
	}
	recursive := q.Get("recursive") == "true"

	ctx := r.Context()
	plan, err := organizer.BuildPlan(ctx, rawPath, organizer.Options{
		Preset:       preset,
		TopLevelOnly: !recursive,
	})
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	// Always perform full recursive scan for Duplicate tab so duplicates in subfolders are visible too
	fullScan, err := scanner.Scan(ctx, plan.Root, scanner.DefaultOptions())
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	dedupRes, err := dedup.Find(ctx, fullScan.Files, dedup.DefaultOptions())
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	sessions, _ := undo.ListSessions(plan.Root)

	catBytes := make(map[string]int64)
	for _, mv := range plan.Moves {
		catBytes[mv.Category] += mv.Size
	}

	writeJSONResp(w, http.StatusOK, map[string]any{
		"plan":           plan,
		"category_bytes": catBytes,
		"dedup":          dedupRes,
		"protected_all":  fullScan.Protected,
		"sessions":       sessions,
	})
}

func (s *Server) handleApply(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path            string   `json:"path"`
		Preset          string   `json:"preset"`
		Recursive       bool     `json:"recursive"`
		SelectedSources []string `json:"selected_sources"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	plan, err := organizer.BuildPlan(r.Context(), req.Path, organizer.Options{
		Preset:       req.Preset,
		TopLevelOnly: !req.Recursive,
	})
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	var sel map[string]bool
	if req.SelectedSources != nil {
		sel = make(map[string]bool, len(req.SelectedSources))
		for _, src := range req.SelectedSources {
			sel[filepath.Clean(src)] = true
		}
	}

	execRes, err := organizer.ExecuteSelected(plan, true, sel)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSONResp(w, http.StatusOK, execRes)
}

func (s *Server) handleDedupApply(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path            string   `json:"path"`
		SelectedSources []string `json:"selected_sources"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	scanRes, err := scanner.Scan(r.Context(), req.Path, scanner.DefaultOptions())
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	dedupRes, err := dedup.Find(r.Context(), scanRes.Files, dedup.DefaultOptions())
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	filteredGroups := dedupRes.Groups
	if len(req.SelectedSources) > 0 {
		allow := make(map[string]bool, len(req.SelectedSources))
		for _, p := range req.SelectedSources {
			allow[filepath.Clean(p)] = true
		}
		filteredGroups = make([]dedup.Group, 0, len(dedupRes.Groups))
		for _, g := range dedupRes.Groups {
			var dups []scanner.FileEntry
			for _, d := range g.Duplicates {
				if allow[filepath.Clean(d.Path)] {
					dups = append(dups, d)
				}
			}
			if len(dups) > 0 {
				g.Duplicates = dups
				filteredGroups = append(filteredGroups, g)
			}
		}
	}

	moves, err := dedup.PlanOrApplyQuarantine(scanRes.Root, filteredGroups, true)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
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
			writeErr(w, http.StatusInternalServerError, saveErr.Error())
			return
		}
		sessionID = sess.ID
	}

	writeJSONResp(w, http.StatusOK, map[string]any{
		"quarantined_count": len(recorded),
		"undo_session_id":   sessionID,
		"moves":             moves,
	})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path  string `json:"path"`
		Query string `json:"query"`
		Ext   string `json:"ext"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if strings.TrimSpace(req.Query) == "" {
		writeJSONResp(w, http.StatusOK, search.Result{Root: req.Path, Hits: []search.Hit{}})
		return
	}

	opts := search.DefaultOptions(req.Query)
	opts.Extensions = search.ParseExtensions(req.Ext)
	res, err := search.Search(r.Context(), req.Path, opts)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSONResp(w, http.StatusOK, res)
}

func (s *Server) handleUndo(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path      string `json:"path"`
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if strings.TrimSpace(req.SessionID) == "" {
		req.SessionID = "latest"
	}

	rep, err := undo.Rollback(req.Path, req.SessionID, false)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSONResp(w, http.StatusOK, rep)
}

func (s *Server) handleOpenInOS(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	cleaned := filepath.Clean(req.Path)
	info, err := os.Stat(cleaned)
	if err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("path not found: %v", err))
		return
	}

	if err := revealInFileManager(cleaned, info.IsDir()); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSONResp(w, http.StatusOK, map[string]bool{"opened": true})
}

func resolveInitialDirectory(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed != "" && trimmed != "." {
		if abs, err := filepath.Abs(filepath.Clean(trimmed)); err == nil {
			if info, statErr := os.Stat(abs); statErr == nil && info.IsDir() {
				return abs
			}
		}
	}

	// If launched without explicit folder (e.g. double-clicking sort.exe), prefer ~/Downloads if it exists!
	if home, err := os.UserHomeDir(); err == nil {
		dl := filepath.Join(home, "Downloads")
		if info, statErr := os.Stat(dl); statErr == nil && info.IsDir() {
			if trimmed == "" {
				return dl
			}
		}
	}

	if abs, err := filepath.Abs("."); err == nil {
		return abs
	}
	return "."
}

func discoverQuickFolders() []quickFolder {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	candidates := []struct {
		label string
		sub   string
	}{
		{"Downloads", "Downloads"},
		{"Desktop", "Desktop"},
		{"Documents", "Documents"},
		{"Home", ""},
	}
	var out []quickFolder
	for _, c := range candidates {
		p := home
		if c.sub != "" {
			p = filepath.Join(home, c.sub)
		}
		if info, statErr := os.Stat(p); statErr == nil && info.IsDir() {
			out = append(out, quickFolder{Label: c.label, Path: p})
		}
	}
	return out
}

func openDesktopWindow(url string) error {
	switch runtime.GOOS {
	case "windows":
		edgeCandidates := []string{
			filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "Edge", "Application", "msedge.exe"),
		}
		for _, edge := range edgeCandidates {
			if edge != "" {
				if _, err := os.Stat(edge); err == nil {
					if startErr := exec.Command(edge, "--app="+url, "--window-size=1280,820").Start(); startErr == nil {
						return nil
					}
				}
			}
		}
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		return exec.Command("open", url).Start()
	default:
		return exec.Command("xdg-open", url).Start()
	}
}

func revealInFileManager(target string, isDir bool) error {
	switch runtime.GOOS {
	case "windows":
		if isDir {
			return exec.Command("explorer.exe", target).Start()
		}
		return exec.Command("explorer.exe", "/select,"+target).Start()
	case "darwin":
		if isDir {
			return exec.Command("open", target).Start()
		}
		return exec.Command("open", "-R", target).Start()
	default:
		dir := target
		if !isDir {
			dir = filepath.Dir(target)
		}
		return exec.Command("xdg-open", dir).Start()
	}
}

func writeJSONResp(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSONResp(w, status, map[string]string{"error": msg})
}
