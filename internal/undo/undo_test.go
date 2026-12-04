package undo

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveListAndRollbackLIFOWithCollisionProtection(t *testing.T) {
	sandbox := t.TempDir()

	origA := filepath.Join(sandbox, "notes.pdf")
	destA := filepath.Join(sandbox, "Documents", "notes.pdf")
	origB := filepath.Join(sandbox, "photo.png")
	destB := filepath.Join(sandbox, "Images", "photo.png")

	if err := os.MkdirAll(filepath.Dir(destA), 0o755); err != nil {
		t.Fatalf("mkdir Documents: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(destB), 0o755); err != nil {
		t.Fatalf("mkdir Images: %v", err)
	}
	if err := os.WriteFile(destA, []byte("original-notes"), 0o644); err != nil {
		t.Fatalf("write destA: %v", err)
	}
	if err := os.WriteFile(destB, []byte("original-photo"), 0o644); err != nil {
		t.Fatalf("write destB: %v", err)
	}

	ops := []RecordedMove{
		{Source: origA, Destination: destA, Size: 14, Category: "Documents"},
		{Source: origB, Destination: destB, Size: 14, Category: "Images"},
	}

	sess, journalPath, err := SaveSession(sandbox, "organize", "downloads-clean", ops)
	if err != nil {
		t.Fatalf("SaveSession: %v", err)
	}
	if _, err := os.Stat(journalPath); err != nil {
		t.Fatalf("journal file missing: %v", err)
	}

	sessions, err := ListSessions(sandbox)
	if err != nil || len(sessions) != 1 || sessions[0].ID != sess.ID {
		t.Fatalf("ListSessions unexpected: %+v, err=%v", sessions, err)
	}

	// Simulate user creating a brand-new notes.pdf at origA AFTER organizing -> Rollback MUST NOT overwrite it!
	if err := os.WriteFile(origA, []byte("BRAND-NEW-DATA"), 0o644); err != nil {
		t.Fatalf("write conflicting origA: %v", err)
	}

	// 1. Dry-Run rollback must not touch disk
	dryRep, err := Rollback(sandbox, "latest", true)
	if err != nil {
		t.Fatalf("Dry-Run Rollback: %v", err)
	}
	if dryRep.RestoredCount != 2 {
		t.Fatalf("expected 2 dry-run restores, got %d", dryRep.RestoredCount)
	}
	if _, err := os.Stat(destB); err != nil {
		t.Fatalf("destB moved during dry-run rollback: %v", err)
	}

	// 2. Live rollback restores photo.png to origB, restores notes.pdf to notes_restored_1.pdf, and preserves BRAND-NEW-DATA
	liveRep, err := Rollback(sandbox, "latest", false)
	if err != nil {
		t.Fatalf("Live Rollback: %v", err)
	}
	if liveRep.RestoredCount != 2 || liveRep.ErrorCount != 0 {
		t.Fatalf("unexpected rollback report: %+v", liveRep)
	}

	gotNew, err := os.ReadFile(origA)
	if err != nil || string(gotNew) != "BRAND-NEW-DATA" {
		t.Fatalf("conflicting file at origA was overwritten! got=%q err=%v", string(gotNew), err)
	}

	restoredCollision := filepath.Join(sandbox, "notes_restored_1.pdf")
	gotRestored, err := os.ReadFile(restoredCollision)
	if err != nil || string(gotRestored) != "original-notes" {
		t.Fatalf("expected collision-safe restore at %s, got=%q err=%v", restoredCollision, string(gotRestored), err)
	}

	if _, err := os.Stat(origB); err != nil {
		t.Fatalf("expected photo.png restored to %s: %v", origB, err)
	}

	// Empty category folders must be pruned cleanly, and consumed journal removed
	if _, err := os.Stat(filepath.Join(sandbox, "Images")); !os.IsNotExist(err) {
		t.Fatalf("expected empty Images folder to be pruned after rollback")
	}
	if _, _, err := LoadSession(sandbox, "latest"); !errors.Is(err, ErrNoSessions) {
		t.Fatalf("expected ErrNoSessions after consuming single session, got %v", err)
	}
}
