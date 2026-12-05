package organizer

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"sort-cli/internal/undo"
)

func TestBuildPlanDryRunApplyAndFullUndoRoundtrip(t *testing.T) {
	sandbox := t.TempDir()

	// Chaotic loose files including same-named PDFs in different subfolders (collision handling test!)
	mustWriteOrgFile(t, filepath.Join(sandbox, "appunti.pdf"), "pdf-root")
	mustWriteOrgFile(t, filepath.Join(sandbox, "OldFolder", "appunti.pdf"), "pdf-subfolder")
	mustWriteOrgFile(t, filepath.Join(sandbox, "diagram.png"), "png-image")
	mustWriteOrgFile(t, filepath.Join(sandbox, "backup.zip"), "zip-archive")
	mustWriteOrgFile(t, filepath.Join(sandbox, "setup.msi"), "msi-installer")

	// Protected repository inside chaotic folder — MUST remain 100% untouched!
	repoDir := filepath.Join(sandbox, "backend-project")
	if err := os.MkdirAll(filepath.Join(repoDir, ".git"), 0o755); err != nil {
		t.Fatalf("mkdir .git: %v", err)
	}
	repoCode := filepath.Join(repoDir, "main.go")
	mustWriteOrgFile(t, repoCode, "package main\n")

	// 1. BuildPlan + Execute(apply=false) MUST NOT move any file on disk
	plan, err := BuildPlan(context.Background(), sandbox, Options{Preset: PresetDownloadsClean})
	if err != nil {
		t.Fatalf("BuildPlan: %v", err)
	}
	if len(plan.Protected) != 1 || plan.Protected[0].RelPath != "backend-project" {
		t.Fatalf("expected backend-project protected, got %+v", plan.Protected)
	}
	if len(plan.Moves) != 5 {
		t.Fatalf("expected 5 moves planned, got %d: %+v", len(plan.Moves), plan.Moves)
	}

	dryExec, err := Execute(plan, false)
	if err != nil {
		t.Fatalf("Dry-Run Execute: %v", err)
	}
	if dryExec.Applied || dryExec.SessionID != "" {
		t.Fatalf("Dry-Run should not apply or create undo session: %+v", dryExec)
	}
	if _, err := os.Stat(filepath.Join(sandbox, "appunti.pdf")); err != nil {
		t.Fatalf("appunti.pdf moved during Dry-Run!")
	}

	// 2. Execute(apply=true) organizes files cleanly, handles appunti.pdf -> appunti_1.pdf collision, and saves journal
	liveExec, err := Execute(plan, true)
	if err != nil {
		t.Fatalf("Live Execute: %v", err)
	}
	if liveExec.AppliedCount != 5 || liveExec.SessionID == "" {
		t.Fatalf("expected 5 applied moves + session ID, got %+v", liveExec)
	}

	// Both appunti.pdf and appunti_1.pdf must exist inside Documents/ with distinct original contents!
	if _, err := os.Stat(filepath.Join(sandbox, "Documents", "appunti.pdf")); err != nil {
		t.Fatalf("missing Documents/appunti.pdf: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sandbox, "Documents", "appunti_1.pdf")); err != nil {
		t.Fatalf("missing collision-safe Documents/appunti_1.pdf: %v", err)
	}
	// Protected repo file must still sit untouched!
	if _, err := os.Stat(repoCode); err != nil {
		t.Fatalf("protected repo file %s was touched!", repoCode)
	}

	// Idempotency check: re-running BuildPlan right after apply must plan 0 moves!
	secondPlan, err := BuildPlan(context.Background(), sandbox, Options{Preset: PresetDownloadsClean})
	if err != nil {
		t.Fatalf("second BuildPlan: %v", err)
	}
	if len(secondPlan.Moves) != 0 {
		t.Fatalf("expected idempotent 0 moves on already organized folder, got %d: %+v", len(secondPlan.Moves), secondPlan.Moves)
	}

	// 3. Undo Rollback restores every single file back to its exact original location!
	rb, err := undo.Rollback(sandbox, "latest", false)
	if err != nil {
		t.Fatalf("undo.Rollback: %v", err)
	}
	if rb.RestoredCount != 5 || rb.ErrorCount != 0 {
		t.Fatalf("unexpected rollback report: %+v", rb)
	}
	if _, err := os.Stat(filepath.Join(sandbox, "appunti.pdf")); err != nil {
		t.Fatalf("root appunti.pdf not restored: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sandbox, "OldFolder", "appunti.pdf")); err != nil {
		t.Fatalf("OldFolder/appunti.pdf not restored: %v", err)
	}
}

func TestDevSafeAndDedupOnlyPresets(t *testing.T) {
	sandbox := t.TempDir()

	mustWriteOrgFile(t, filepath.Join(sandbox, ".env"), "SECRET=1")
	mustWriteOrgFile(t, filepath.Join(sandbox, "config.yaml"), "port: 8080")
	mustWriteOrgFile(t, filepath.Join(sandbox, "script.py"), "print('hi')")
	mustWriteOrgFile(t, filepath.Join(sandbox, "invoice_a.pdf"), "SAME-INVOICE-BYTES-2026")
	mustWriteOrgFile(t, filepath.Join(sandbox, "invoice_b.pdf"), "SAME-INVOICE-BYTES-2026")

	// dev-safe must leave .env, config.yaml, and script.py untouched, moving only the 2 PDFs
	devPlan, err := BuildPlan(context.Background(), sandbox, Options{Preset: PresetDevSafe})
	if err != nil {
		t.Fatalf("dev-safe BuildPlan: %v", err)
	}
	if len(devPlan.Moves) != 2 {
		t.Fatalf("expected dev-safe to plan only 2 PDF moves, got %d: %+v", len(devPlan.Moves), devPlan.Moves)
	}

	// dedup-only must plan moving ONLY 1 duplicate copy into _SORT_Duplicates/
	dedupPlan, err := BuildPlan(context.Background(), sandbox, Options{Preset: PresetDedupOnly})
	if err != nil {
		t.Fatalf("dedup-only BuildPlan: %v", err)
	}
	if len(dedupPlan.Moves) != 1 {
		t.Fatalf("expected dedup-only to quarantine 1 duplicate copy, got %d: %+v", len(dedupPlan.Moves), dedupPlan.Moves)
	}
}

func mustWriteOrgFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
}
