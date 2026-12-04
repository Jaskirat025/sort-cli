package scanner

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestScanProtectsDeveloperRepositoriesZeroFilesTouched(t *testing.T) {
	sandbox := t.TempDir()

	// Loose files that SHOULD be discovered
	mustWrite(t, filepath.Join(sandbox, "invoice_2026.pdf"), "pdf-content-1")
	mustWrite(t, filepath.Join(sandbox, "SubFolder", "screenshot.png"), "png-bytes")

	// Transient/system files that MUST be skipped
	mustWrite(t, filepath.Join(sandbox, "chrome_installer.exe.crdownload"), "partial")
	mustWrite(t, filepath.Join(sandbox, "desktop.ini"), "[.ShellClassInfo]")

	// Internal S.O.R.T. directories that MUST be ignored silently
	mustWrite(t, filepath.Join(sandbox, ".sort_history", "session.json"), "{}")
	mustWrite(t, filepath.Join(sandbox, "_SORT_Duplicates", "dup.pdf"), "dup")

	// Protected Git + Node repository inside sandbox — ZERO files inside may appear in res.Files
	repoDir := filepath.Join(sandbox, "webapp-project")
	if err := os.MkdirAll(filepath.Join(repoDir, ".git"), 0o755); err != nil {
		t.Fatalf("mkdir .git: %v", err)
	}
	mustWrite(t, filepath.Join(repoDir, "package.json"), `{"name":"webapp"}`)
	mustWrite(t, filepath.Join(repoDir, "src", "index.ts"), "console.log('do not touch')")
	mustWrite(t, filepath.Join(repoDir, "assets", "logo.png"), "repo-asset")

	res, err := Scan(context.Background(), sandbox, DefaultOptions())
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	if len(res.Protected) != 1 {
		t.Fatalf("expected 1 protected project, got %d (%+v)", len(res.Protected), res.Protected)
	}
	if res.Protected[0].RelPath != "webapp-project" {
		t.Fatalf("protected RelPath = %q, want %q", res.Protected[0].RelPath, "webapp-project")
	}

	if len(res.Files) != 2 {
		t.Fatalf("expected exactly 2 regular loose files, got %d: %+v", len(res.Files), res.Files)
	}
	for _, f := range res.Files {
		if filepath.Dir(f.Path) == repoDir || filepath.HasPrefix(f.Path, repoDir) {
			t.Fatalf("file inside protected repo leaked into scan results: %s", f.Path)
		}
	}

	if len(res.Skipped) != 2 {
		t.Fatalf("expected 2 transient/system files skipped, got %d: %+v", len(res.Skipped), res.Skipped)
	}
}

func TestScanProtectsRootWhenTargetItselfIsARepo(t *testing.T) {
	repoRoot := t.TempDir()
	mustWrite(t, filepath.Join(repoRoot, "go.mod"), "module demo\n")
	mustWrite(t, filepath.Join(repoRoot, "main.go"), "package main\n")

	res, err := Scan(context.Background(), repoRoot, DefaultOptions())
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	if !res.RootProtected {
		t.Fatal("expected RootProtected=true when scanning directly inside a Go module")
	}
	if len(res.Files) != 0 {
		t.Fatalf("expected 0 files eligible for moving when root is a protected repo, got %d", len(res.Files))
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
