package guard

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	// HistoryDirName stores transactional JSON undo logs on disk.
	HistoryDirName = ".sort_history"
	// QuarantineDirName isolates duplicate files without deleting them.
	QuarantineDirName = "_SORT_Duplicates"
)

// ProtectedProject represents a directory shielded by Project-Aware Guard.
type ProtectedProject struct {
	Path    string   `json:"path"`
	RelPath string   `json:"rel_path"`
	Markers []string `json:"markers"`
}

var defaultMarkers = []string{
	".git",
	"go.mod",
	"package.json",
	"Cargo.toml",
	"pyproject.toml",
	"requirements.txt",
	"pom.xml",
	"composer.json",
	".venv",
	"node_modules",
}

var systemExactNames = map[string]struct{}{
	"desktop.ini": {},
	".ds_store":   {},
	"thumbs.db":   {},
}

var transientSuffixes = []string{
	".crdownload",
	".part",
	".tmp",
	".temp",
	".download",
}

// DefaultMarkers returns a copy of the built-in developer project markers.
func DefaultMarkers() []string {
	out := make([]string, len(defaultMarkers))
	copy(out, defaultMarkers)
	return out
}

// InspectDir checks whether dir contains any project or environment markers.
// It uses targeted os.Lstat lookups on marker names first so large directories
// do not incur full directory-listing overhead unless needed.
func InspectDir(dir string, extraMarkers ...string) ([]string, bool, error) {
	cleaned := filepath.Clean(dir)
	info, err := os.Stat(cleaned)
	if err != nil {
		return nil, false, err
	}
	if !info.IsDir() {
		return nil, false, nil
	}

	seen := make(map[string]struct{}, len(defaultMarkers)+len(extraMarkers))
	var found []string

	checkMarker := func(marker string) {
		marker = strings.TrimSpace(marker)
		if marker == "" {
			return
		}
		if _, dup := seen[marker]; dup {
			return
		}
		seen[marker] = struct{}{}

		candidate := filepath.Join(cleaned, marker)
		if _, statErr := os.Lstat(candidate); statErr == nil {
			found = append(found, marker)
		}
	}

	for _, m := range defaultMarkers {
		checkMarker(m)
	}
	for _, m := range extraMarkers {
		checkMarker(m)
	}

	sort.Strings(found)
	return found, len(found) > 0, nil
}

// IsInternalDir reports whether a directory name belongs to S.O.R.T.'s own runtime storage.
func IsInternalDir(name string) bool {
	base := filepath.Base(filepath.Clean(name))
	return strings.EqualFold(base, HistoryDirName) || strings.EqualFold(base, QuarantineDirName)
}

// IsTransientOrSystemFile reports whether a filename is an OS metadata artifact,
// active browser download, or Office lock file that must never be moved mid-flight.
func IsTransientOrSystemFile(name string) bool {
	base := filepath.Base(filepath.Clean(name))
	lower := strings.ToLower(base)

	if _, ok := systemExactNames[lower]; ok {
		return true
	}
	if strings.HasPrefix(base, "~$") {
		return true
	}
	for _, suffix := range transientSuffixes {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}
