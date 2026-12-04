package guard

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestInspectDirDetectsProjectMarkers(t *testing.T) {
	sandbox := t.TempDir()

	goRepo := filepath.Join(sandbox, "service-api")
	if err := os.MkdirAll(filepath.Join(goRepo, ".git"), 0o755); err != nil {
		t.Fatalf("mkdir .git: %v", err)
	}
	if err := os.WriteFile(filepath.Join(goRepo, "go.mod"), []byte("module example.com/api\n"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}

	markers, protected, err := InspectDir(goRepo)
	if err != nil {
		t.Fatalf("InspectDir error: %v", err)
	}
	if !protected {
		t.Fatalf("expected %s to be protected", goRepo)
	}
	want := []string{".git", "go.mod"}
	if !reflect.DeepEqual(markers, want) {
		t.Fatalf("markers = %v, want %v", markers, want)
	}
}

func TestInspectDirAllowsPlainFolder(t *testing.T) {
	sandbox := t.TempDir()
	plain := filepath.Join(sandbox, "MiscInvoices")
	if err := os.MkdirAll(plain, 0o755); err != nil {
		t.Fatalf("mkdir plain: %v", err)
	}
	if err := os.WriteFile(filepath.Join(plain, "receipt.pdf"), []byte("%PDF-1.4"), 0o644); err != nil {
		t.Fatalf("write receipt: %v", err)
	}

	markers, protected, err := InspectDir(plain)
	if err != nil {
		t.Fatalf("InspectDir error: %v", err)
	}
	if protected || len(markers) != 0 {
		t.Fatalf("expected plain directory to be unprotected, got protected=%t markers=%v", protected, markers)
	}
}

func TestTransientAndInternalDetection(t *testing.T) {
	transientCases := []struct {
		name string
		want bool
	}{
		{"Ubuntu.iso.crdownload", true},
		{"archive.zip.part", true},
		{"~$budget.xlsx", true},
		{"desktop.ini", true},
		{".DS_Store", true},
		{"lecture_notes.pdf", false},
		{"main.go", false},
	}

	for _, tc := range transientCases {
		if got := IsTransientOrSystemFile(tc.name); got != tc.want {
			t.Errorf("IsTransientOrSystemFile(%q) = %t, want %t", tc.name, got, tc.want)
		}
	}

	if !IsInternalDir(".sort_history") || !IsInternalDir("_SORT_Duplicates") {
		t.Fatal("expected internal S.O.R.T. directories to be recognized")
	}
	if IsInternalDir("Documents") {
		t.Fatal("did not expect Documents to be treated as internal")
	}
}
