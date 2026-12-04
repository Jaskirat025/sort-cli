package undo

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"sort-cli/internal/guard"
)

var sessionSeq atomic.Uint64

// ErrNoSessions indicates no undo history journals exist for the target directory.
var ErrNoSessions = errors.New("no undo sessions found in .sort_history")

// RecordedMove stores a single executed file move for exact reversal.
type RecordedMove struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Size        int64  `json:"size_bytes"`
	Category    string `json:"category,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

// Session represents a persisted batch of file operations written during --apply.
type Session struct {
	ID         string         `json:"id"`
	CreatedAt  time.Time      `json:"created_at"`
	Root       string         `json:"root"`
	Command    string         `json:"command"`
	Preset     string         `json:"preset,omitempty"`
	Operations []RecordedMove `json:"operations"`
}

// SessionSummary provides lightweight metadata for listing undo history in CLI and HUD.
type SessionSummary struct {
	ID             string    `json:"id"`
	CreatedAt      time.Time `json:"created_at"`
	Command        string    `json:"command"`
	Preset         string    `json:"preset,omitempty"`
	OperationCount int       `json:"operation_count"`
	TotalBytes     int64     `json:"total_bytes"`
	JournalPath    string    `json:"journal_path"`
}

// RestoredMove reports the outcome of reversing a single RecordedMove.
type RestoredMove struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Restored bool   `json:"restored"`
	Renamed  bool   `json:"renamed,omitempty"`
	Skipped  string `json:"skipped,omitempty"`
	Error    string `json:"error,omitempty"`
}

// RollbackReport summarizes a Dry-Run or Live undo operation.
type RollbackReport struct {
	SessionID     string         `json:"session_id"`
	Root          string         `json:"root"`
	DryRun        bool           `json:"dry_run"`
	RestoredCount int            `json:"restored_count"`
	SkippedCount  int            `json:"skipped_count"`
	ErrorCount    int            `json:"error_count"`
	Moves         []RestoredMove `json:"moves"`
}

// HistoryDir returns the path to <root>/.sort_history.
func HistoryDir(root string) (string, error) {
	absRoot, err := filepath.Abs(filepath.Clean(root))
	if err != nil {
		return "", fmt.Errorf("resolve root %q: %w", root, err)
	}
	return filepath.Join(absRoot, guard.HistoryDirName), nil
}

// SaveSession atomically writes a JSON journal to <root>/.sort_history/<id>.json.
func SaveSession(root, command, preset string, ops []RecordedMove) (Session, string, error) {
	if len(ops) == 0 {
		return Session{}, "", nil
	}

	absRoot, err := filepath.Abs(filepath.Clean(root))
	if err != nil {
		return Session{}, "", fmt.Errorf("resolve root %q: %w", root, err)
	}

	histDir := filepath.Join(absRoot, guard.HistoryDirName)
	if err := os.MkdirAll(histDir, 0o755); err != nil {
		return Session{}, "", fmt.Errorf("create history dir: %w", err)
	}

	now := time.Now().UTC()
	seq := sessionSeq.Add(1)
	id := fmt.Sprintf("%s_%03d_%d", now.Format("20060102_150405"), now.Nanosecond()/1e6, seq)

	sess := Session{
		ID:         id,
		CreatedAt:  now,
		Root:       absRoot,
		Command:    command,
		Preset:     preset,
		Operations: ops,
	}

	data, err := json.MarshalIndent(sess, "", "  ")
	if err != nil {
		return Session{}, "", fmt.Errorf("marshal undo journal: %w", err)
	}

	finalPath := filepath.Join(histDir, id+".json")
	tmpPath := finalPath + ".tmp"

	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		return Session{}, "", fmt.Errorf("write temporary journal: %w", err)
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		return Session{}, "", fmt.Errorf("commit undo journal: %w", err)
	}

	return sess, finalPath, nil
}

// ListSessions returns all persisted sessions in <root>/.sort_history ordered newest-first.
func ListSessions(root string) ([]SessionSummary, error) {
	histDir, err := HistoryDir(root)
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(histDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []SessionSummary{}, nil
		}
		return nil, fmt.Errorf("read history dir: %w", err)
	}

	var summaries []SessionSummary
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			continue
		}
		fullPath := filepath.Join(histDir, entry.Name())
		sess, loadErr := readJournalFile(fullPath)
		if loadErr != nil {
			continue
		}
		var totalBytes int64
		for _, op := range sess.Operations {
			totalBytes += op.Size
		}
		summaries = append(summaries, SessionSummary{
			ID:             sess.ID,
			CreatedAt:      sess.CreatedAt,
			Command:        sess.Command,
			Preset:         sess.Preset,
			OperationCount: len(sess.Operations),
			TotalBytes:     totalBytes,
			JournalPath:    fullPath,
		})
	}

	sort.Slice(summaries, func(i, j int) bool {
		if !summaries[i].CreatedAt.Equal(summaries[j].CreatedAt) {
			return summaries[i].CreatedAt.After(summaries[j].CreatedAt)
		}
		return summaries[i].ID > summaries[j].ID
	})

	return summaries, nil
}

// LoadSession loads either "latest" or a specific session ID from <root>/.sort_history.
func LoadSession(root, sessionID string) (Session, string, error) {
	summaries, err := ListSessions(root)
	if err != nil {
		return Session{}, "", err
	}
	if len(summaries) == 0 {
		return Session{}, "", ErrNoSessions
	}

	targetID := strings.TrimSpace(sessionID)
	if targetID == "" || strings.EqualFold(targetID, "latest") {
		s, err := readJournalFile(summaries[0].JournalPath)
		return s, summaries[0].JournalPath, err
	}

	targetID = strings.TrimSuffix(targetID, ".json")
	for _, sum := range summaries {
		if sum.ID == targetID {
			s, err := readJournalFile(sum.JournalPath)
			return s, sum.JournalPath, err
		}
	}

	return Session{}, "", fmt.Errorf("undo session %q not found", sessionID)
}

// Rollback reverses a recorded session in reverse operation order without overwriting new files.
func Rollback(root, sessionID string, dryRun bool) (RollbackReport, error) {
	sess, journalPath, err := LoadSession(root, sessionID)
	if err != nil {
		return RollbackReport{}, err
	}

	report := RollbackReport{
		SessionID: sess.ID,
		Root:      sess.Root,
		DryRun:    dryRun,
		Moves:     make([]RestoredMove, 0, len(sess.Operations)),
	}

	reserved := make(map[string]struct{})
	touchedDirs := make(map[string]struct{})

	// Execute strictly in reverse order (LIFO)
	for i := len(sess.Operations) - 1; i >= 0; i-- {
		op := sess.Operations[i]

		if _, statErr := os.Lstat(op.Destination); os.IsNotExist(statErr) {
			report.SkippedCount++
			report.Moves = append(report.Moves, RestoredMove{
				From:    op.Destination,
				To:      op.Source,
				Skipped: "source file at destination no longer exists",
			})
			continue
		}

		restoreTarget, renamed := safeRestorePath(op.Source, reserved)
		rm := RestoredMove{
			From:    op.Destination,
			To:      restoreTarget,
			Renamed: renamed,
		}

		if dryRun {
			rm.Restored = true
			report.RestoredCount++
			report.Moves = append(report.Moves, rm)
			continue
		}

		if mkErr := os.MkdirAll(filepath.Dir(restoreTarget), 0o755); mkErr != nil {
			rm.Error = mkErr.Error()
			report.ErrorCount++
			report.Moves = append(report.Moves, rm)
			continue
		}

		if renErr := os.Rename(op.Destination, restoreTarget); renErr != nil {
			rm.Error = renErr.Error()
			report.ErrorCount++
			report.Moves = append(report.Moves, rm)
			continue
		}

		rm.Restored = true
		report.RestoredCount++
		report.Moves = append(report.Moves, rm)
		touchedDirs[filepath.Dir(op.Destination)] = struct{}{}
	}

	if !dryRun && report.ErrorCount == 0 {
		_ = os.Remove(journalPath)
		pruneEmptyDirs(sess.Root, touchedDirs)
	}

	return report, nil
}

func readJournalFile(path string) (Session, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Session{}, err
	}
	var sess Session
	if err := json.Unmarshal(raw, &sess); err != nil {
		return Session{}, err
	}
	return sess, nil
}

func safeRestorePath(originalPath string, reserved map[string]struct{}) (string, bool) {
	dir := filepath.Dir(originalPath)
	base := filepath.Base(originalPath)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	if stem == "" {
		stem = "restored"
	}

	for attempt := 0; ; attempt++ {
		candidate := originalPath
		renamed := false
		if attempt > 0 {
			candidate = filepath.Join(dir, fmt.Sprintf("%s_restored_%d%s", stem, attempt, ext))
			renamed = true
		}
		key := strings.ToLower(candidate)
		if _, taken := reserved[key]; taken {
			continue
		}
		if _, err := os.Lstat(candidate); os.IsNotExist(err) {
			reserved[key] = struct{}{}
			return candidate, renamed
		}
	}
}

func pruneEmptyDirs(root string, dirs map[string]struct{}) {
	cleanRoot := filepath.Clean(root)
	for dir := range dirs {
		cur := filepath.Clean(dir)
		for cur != cleanRoot && strings.HasPrefix(cur, cleanRoot) {
			entries, err := os.ReadDir(cur)
			if err != nil || len(entries) > 0 {
				break
			}
			if err := os.Remove(cur); err != nil {
				break
			}
			cur = filepath.Dir(cur)
		}
	}
}
