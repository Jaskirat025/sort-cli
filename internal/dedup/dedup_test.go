package dedup

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"sort-cli/internal/scanner"
)

func TestSizeFirstSkipsUniqueSizesAndFindsRenamedDuplicates(t *testing.T) {
	sandbox := t.TempDir()

	// 3 copies of the exact same content under different names and subfolders (24 bytes each)
	dupPayload := "EXACT-PDF-PAYLOAD-123456"
	writeSandboxFile(t, filepath.Join(sandbox, "notes.pdf"), dupPayload)
	writeSandboxFile(t, filepath.Join(sandbox, "notes (1).pdf"), dupPayload)
	writeSandboxFile(t, filepath.Join(sandbox, "Archive", "copy_of_notes.pdf"), dupPayload)

	// Same exact byte size (24 bytes) as dupPayload, but DIFFERENT content -> must NOT collide!
	sameSizeDiffContent := "DIFFERENT-CONTENT-999999"
	writeSandboxFile(t, filepath.Join(sandbox, "other_24b.txt"), sameSizeDiffContent)

	// Unique byte sizes -> must NEVER be hashed at all!
	writeSandboxFile(t, filepath.Join(sandbox, "unique_small.txt"), "short")
	writeSandboxFile(t, filepath.Join(sandbox, "unique_large.bin"), "this-file-has-a-completely-unique-byte-length-0123456789")
	writeSandboxFile(t, filepath.Join(sandbox, "empty.txt"), "")

	scanRes, err := scanner.Scan(context.Background(), sandbox, scanner.DefaultOptions())
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	dedupRes, err := Find(context.Background(), scanRes.Files, DefaultOptions())
	if err != nil {
		t.Fatalf("Find failed: %v", err)
	}

	// Only the four 24-byte files share a size; the 2 unique-sized + 1 empty file must NOT be hashed!
	if dedupRes.SizeCandidateFiles != 4 || dedupRes.HashedFiles != 4 {
		t.Fatalf("expected exactly 4 size candidates hashed, got candidates=%d hashed=%d",
			dedupRes.SizeCandidateFiles, dedupRes.HashedFiles)
	}

	if len(dedupRes.Groups) != 1 {
		t.Fatalf("expected 1 duplicate group, got %d", len(dedupRes.Groups))
	}

	g := dedupRes.Groups[0]
	if len(g.Duplicates) != 2 {
		t.Fatalf("expected 2 duplicate copies (keeping 1 original), got %d", len(g.Duplicates))
	}

	wantReclaim := int64(len(dupPayload) * 2)
	if dedupRes.TotalReclaimableBytes != wantReclaim {
		t.Fatalf("TotalReclaimableBytes = %d, want %d", dedupRes.TotalReclaimableBytes, wantReclaim)
	}
}

func TestQuarantineDryRunAndCollisionSafeApply(t *testing.T) {
	sandbox := t.TempDir()
	payload := "IDENTICAL-ARCHIVE-DATA-0001"

	orig := filepath.Join(sandbox, "report.pdf")
	dup1 := filepath.Join(sandbox, "SubA", "report.pdf")
	dup2 := filepath.Join(sandbox, "SubB", "report.pdf")

	writeSandboxFile(t, orig, payload)
	writeSandboxFile(t, dup1, payload)
	writeSandboxFile(t, dup2, payload)

	scanRes, err := scanner.Scan(context.Background(), sandbox, scanner.DefaultOptions())
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	dedupRes, err := Find(context.Background(), scanRes.Files, DefaultOptions())
	if err != nil {
		t.Fatalf("Find: %v", err)
	}

	// 1. Dry-Run must NOT create _SORT_Duplicates or move files
	dryMoves, err := PlanOrApplyQuarantine(sandbox, dedupRes.Groups, false)
	if err != nil {
		t.Fatalf("Dry-Run PlanOrApplyQuarantine: %v", err)
	}
	if len(dryMoves) != 2 {
		t.Fatalf("expected 2 planned moves, got %d", len(dryMoves))
	}
	if _, err := os.Stat(dup1); err != nil {
		t.Fatalf("dup1 was moved during Dry-Run: %v", err)
	}

	// 2. Apply must move both duplicates without overwriting each other (report.pdf and report_1.pdf)
	liveMoves, err := PlanOrApplyQuarantine(sandbox, dedupRes.Groups, true)
	if err != nil {
		t.Fatalf("Live PlanOrApplyQuarantine: %v", err)
	}
	for _, mv := range liveMoves {
		if !mv.Applied || mv.Error != "" {
			t.Fatalf("move failed: %+v", mv)
		}
		if _, err := os.Stat(mv.Destination); err != nil {
			t.Fatalf("quarantined file missing at %s: %v", mv.Destination, err)
		}
	}
	// Original must remain untouched!
	if _, err := os.Stat(orig); err != nil {
		t.Fatalf("original keeper file %s was unexpectedly moved!", orig)
	}
}

func writeSandboxFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
}
