//go:build windows

package gui

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/jchv/go-webview2"
)

// LaunchNative opens a true native Win32 Desktop Window (zero external browser, zero localhost port).
func LaunchNative(opts Options, stdout io.Writer) error {
	HideTransientConsole()

	ctrl := NewController(opts.InitialDir, opts.Version)

	dataPath := filepath.Join(os.TempDir(), "SORT_Studio_WebView2")
	_ = os.MkdirAll(dataPath, 0o755)

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  dataPath,
		WindowOptions: webview2.WindowOptions{
			Title:  fmt.Sprintf("S.O.R.T. Studio v%s — Smart Organizer & Retrieval Toolkit", opts.Version),
			Width:  1280,
			Height: 820,
			IconId: 2,
			Center: true,
		},
	})
	if w == nil {
		// Fallback to local server only if WebView2 initialization fails on a stripped Windows Server
		return LaunchServerFallback(opts, stdout)
	}
	defer w.Destroy()

	w.SetSize(1280, 820, webview2.HintNone)

	// Bind native Go methods directly into the desktop window (in-memory IPC, zero HTTP ports!)
	_ = w.Bind("nativeBootstrap", func() (map[string]any, error) {
		return ctrl.Bootstrap(), nil
	})

	_ = w.Bind("nativePickFolder", func(currentPath string) (string, error) {
		var picked string
		var pickErr error
		hwnd := uintptr(w.Window())
		picked, pickErr = PickFolderDialog(hwnd, "Seleziona la cartella da analizzare con S.O.R.T. Studio", currentPath)
		return picked, pickErr
	})

	_ = w.Bind("nativeCreateDemo", func() (string, error) {
		return ctrl.CreateDemoSandbox()
	})

	_ = w.Bind("nativeScanPlan", func(targetPath, preset string, recursive bool) (map[string]any, error) {
		return ctrl.ScanAndPlan(targetPath, preset, recursive)
	})

	_ = w.Bind("nativeApply", func(targetPath, preset string, recursive bool, selected []string) (any, error) {
		return ctrl.ApplyMoves(targetPath, preset, recursive, selected)
	})

	_ = w.Bind("nativeDedupApply", func(targetPath string, selected []string) (map[string]any, error) {
		return ctrl.QuarantineDuplicates(targetPath, selected)
	})

	_ = w.Bind("nativeSearch", func(targetPath, query, ext string) (any, error) {
		return ctrl.SearchFiles(targetPath, query, ext)
	})

	_ = w.Bind("nativeUndo", func(targetPath, sessionID string) (any, error) {
		return ctrl.UndoSession(targetPath, sessionID)
	})

	_ = w.Bind("nativeReveal", func(targetPath string) (bool, error) {
		if err := ctrl.RevealPath(targetPath); err != nil {
			return false, err
		}
		return true, nil
	})

	htmlDoc, err := buildInlineDesktopHTML()
	if err != nil {
		return err
	}

	w.SetHtml(htmlDoc)
	w.Run()
	return nil
}

func buildInlineDesktopHTML() (string, error) {
	rawHTML, err := embeddedWeb.ReadFile("web/index.html")
	if err != nil {
		return "", err
	}
	rawCSS, err := embeddedWeb.ReadFile("web/style.css")
	if err != nil {
		return "", err
	}
	rawJS, err := embeddedWeb.ReadFile("web/app.js")
	if err != nil {
		return "", err
	}

	doc := string(rawHTML)
	doc = strings.Replace(doc, `<link rel="stylesheet" href="style.css" />`, "<style>\n"+string(rawCSS)+"\n</style>", 1)
	doc = strings.Replace(doc, `<script src="app.js" defer></script>`, "<script>\n"+string(rawJS)+"\n</script>", 1)
	return doc, nil
}
