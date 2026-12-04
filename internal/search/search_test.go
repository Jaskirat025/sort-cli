package search

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSearchFindsFilenameAndContentMatchesWhileSkippingBinaries(t *testing.T) {
	sandbox := t.TempDir()

	// Content match in .sql and .go
	writeSearchFile(t, filepath.Join(sandbox, "db", "schema.sql"), []byte("CREATE TABLE users (\n  id SERIAL PRIMARY KEY,\n  tiger_token TEXT NOT NULL\n);\n"))
	writeSearchFile(t, filepath.Join(sandbox, "app", "config.go"), []byte("package app\n// Tiger_Token configuration loader\n"))

	// Filename match on binary PDF (content is binary with NUL byte -> content skipped, filename matched!)
	writeSearchFile(t, filepath.Join(sandbox, "tiger_token_guide.pdf"), []byte("%PDF-1.5\x00\x01\x02tiger_token_binary_payload"))

	// Disguised binary file with .txt extension containing NUL bytes -> must be skipped safely!
	writeSearchFile(t, filepath.Join(sandbox, "corrupted.txt"), []byte("header\x00tiger_token\x00binary"))

	// node_modules bloat -> must be ignored automatically!
	writeSearchFile(t, filepath.Join(sandbox, "node_modules", "pkg", "index.js"), []byte("const tiger_token = 1;"))

	res, err := Search(context.Background(), sandbox, DefaultOptions("tiger_token"))
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if res.SkippedBinary != 1 {
		t.Fatalf("expected 1 disguised binary .txt skipped, got %d", res.SkippedBinary)
	}

	// Expect 1 filename match (tiger_token_guide.pdf) + 2 content matches (config.go, schema.sql) = 3 hits
	if len(res.Hits) != 3 {
		t.Fatalf("expected 3 hits, got %d: %+v", len(res.Hits), res.Hits)
	}

	if res.Hits[0].MatchType != "filename" || res.Hits[0].Name != "tiger_token_guide.pdf" {
		t.Fatalf("expected filename match first, got %+v", res.Hits[0])
	}

	foundSQL := false
	for _, h := range res.Hits {
		if strings.HasSuffix(h.RelPath, "schema.sql") && h.MatchType == "content" {
			foundSQL = true
			if h.Line != 3 {
				t.Fatalf("expected match on line 3 of schema.sql, got line %d", h.Line)
			}
			if !strings.Contains(h.Snippet, "tiger_token TEXT NOT NULL") {
				t.Fatalf("unexpected snippet: %q", h.Snippet)
			}
		}
	}
	if !foundSQL {
		t.Fatal("did not find content hit in schema.sql")
	}
}

func TestSearchExtensionAndSizeFilters(t *testing.T) {
	sandbox := t.TempDir()

	writeSearchFile(t, filepath.Join(sandbox, "small.md"), []byte("deploy checklist"))
	writeSearchFile(t, filepath.Join(sandbox, "large.md"), []byte("deploy checklist with much more detailed release documentation attached"))
	writeSearchFile(t, filepath.Join(sandbox, "notes.txt"), []byte("deploy checklist in txt"))

	opts := DefaultOptions("deploy")
	opts.Extensions = ParseExtensions("md")
	opts.MinSize = 30
	opts.MaxSize = 200

	res, err := Search(context.Background(), sandbox, opts)
	if err != nil {
		t.Fatalf("Search with filters failed: %v", err)
	}

	if len(res.Hits) != 1 || res.Hits[0].Name != "large.md" {
		t.Fatalf("expected only large.md to pass ext+size filter, got %+v", res.Hits)
	}
}

func writeSearchFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
}
