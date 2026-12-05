package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLISubcommandsAndDryRunDefault(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name       string
		args       []string
		wantStdout string
		wantErr    bool
	}{
		{
			name:       "default launches HUD in dry-run",
			args:       []string{"ui", tmpDir},
			wantStdout: "[HUD] S.O.R.T. v1.2.0",
		},
		{
			name:       "organize defaults to DRY-RUN even with positional path before flags",
			args:       []string{"organize", tmpDir, "--preset", "dev-safe"},
			wantStdout: "[DRY-RUN] S.O.R.T. organize",
		},
		{
			name:       "organize switches to LIVE only with explicit --apply",
			args:       []string{"organize", tmpDir, "--apply"},
			wantStdout: "[LIVE] S.O.R.T. organize",
		},
		{
			name:    "organize rejects unknown preset",
			args:    []string{"organize", tmpDir, "--preset", "invalid-profile"},
			wantErr: true,
		},
		{
			name:       "dedup defaults to DRY-RUN",
			args:       []string{"dedup", tmpDir},
			wantStdout: "[DRY-RUN] S.O.R.T. dedup",
		},
		{
			name:       "search parses query and target directory",
			args:       []string{"search", "invoice", tmpDir, "--ext", ".pdf,.md"},
			wantStdout: `[SEARCH] S.O.R.T. query="invoice"`,
		},
		{
			name:    "search fails without query",
			args:    []string{"search"},
			wantErr: true,
		},
		{
			name:       "undo defaults to latest session",
			args:       []string{"undo", tmpDir, "--dry-run"},
			wantStdout: "[DRY-RUN] S.O.R.T. undo",
		},
		{
			name:       "version prints metadata",
			args:       []string{"version"},
			wantStdout: "S.O.R.T. (Smart Organizer & Retrieval Toolkit) v1.2.0",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			err := run(tc.args, &out, &errBuf)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for args %v, got nil", tc.args)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for args %v: %v", tc.args, err)
			}
			if !strings.Contains(out.String(), tc.wantStdout) {
				t.Fatalf("stdout %q does not contain %q", out.String(), tc.wantStdout)
			}
		})
	}
}

func TestCLIScanReportsProtectedRepoAndDuplicates(t *testing.T) {
	sandbox := t.TempDir()

	if err := os.MkdirAll(filepath.Join(sandbox, "my-repo", ".git"), 0o755); err != nil {
		t.Fatalf("mkdir .git: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sandbox, "my-repo", "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatalf("write main.go: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sandbox, "slide_a.pdf"), []byte("DUPLICATE-SLIDES-CONTENT"), 0o644); err != nil {
		t.Fatalf("write slide_a: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sandbox, "slide_b.pdf"), []byte("DUPLICATE-SLIDES-CONTENT"), 0o644); err != nil {
		t.Fatalf("write slide_b: %v", err)
	}

	var out, errBuf bytes.Buffer
	if err := run([]string{"scan", sandbox}, &out, &errBuf); err != nil {
		t.Fatalf("scan error: %v", err)
	}
	got := out.String()
	if !strings.Contains(got, "[PROTECTED] my-repo (.git)") {
		t.Fatalf("expected protected repo line in output, got:\n%s", got)
	}
	if !strings.Contains(got, "Exact duplicates   : 1") {
		t.Fatalf("expected 1 exact duplicate in output, got:\n%s", got)
	}
}

func TestCLIOrganizeApplyAndUndoEndToEnd(t *testing.T) {
	sandbox := t.TempDir()

	origPDF := filepath.Join(sandbox, "syllabus.pdf")
	if err := os.WriteFile(origPDF, []byte("PDF-DATA"), 0o644); err != nil {
		t.Fatalf("write syllabus: %v", err)
	}

	// 1. Organize with --apply
	var out, errBuf bytes.Buffer
	if err := run([]string{"organize", sandbox, "--apply"}, &out, &errBuf); err != nil {
		t.Fatalf("organize --apply failed: %v", err)
	}
	movedPDF := filepath.Join(sandbox, "Documents", "syllabus.pdf")
	if _, err := os.Stat(movedPDF); err != nil {
		t.Fatalf("expected moved PDF at %s: %v", movedPDF, err)
	}

	// 2. Undo restores syllabus.pdf back to sandbox root
	out.Reset()
	if err := run([]string{"undo", sandbox}, &out, &errBuf); err != nil {
		t.Fatalf("undo failed: %v", err)
	}
	if _, err := os.Stat(origPDF); err != nil {
		t.Fatalf("expected restored PDF at %s: %v", origPDF, err)
	}
}

func TestCLISearchContentSnippet(t *testing.T) {
	sandbox := t.TempDir()

	notePath := filepath.Join(sandbox, "architecture.md")
	if err := os.WriteFile(notePath, []byte("# Design\nSHA-256 size-first deduplication engine\n"), 0o644); err != nil {
		t.Fatalf("write note: %v", err)
	}

	var out, errBuf bytes.Buffer
	if err := run([]string{"search", "size-first", sandbox, "--ext", ".md"}, &out, &errBuf); err != nil {
		t.Fatalf("search failed: %v", err)
	}
	got := out.String()
	if !strings.Contains(got, "[L2   ] architecture.md") || !strings.Contains(got, "SHA-256 size-first") {
		t.Fatalf("expected line 2 snippet in output, got:\n%s", got)
	}
}
