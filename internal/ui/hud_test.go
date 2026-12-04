package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestHUDViewsDryRunGuardApplyAndUndoFlow(t *testing.T) {
	sandbox := t.TempDir()

	// Protected repo + loose files + duplicate files + searchable markdown
	if err := os.MkdirAll(filepath.Join(sandbox, "api-service", ".git"), 0o755); err != nil {
		t.Fatalf("mkdir .git: %v", err)
	}
	mustWriteUIFile(t, filepath.Join(sandbox, "api-service", "main.go"), "package main\n")
	mustWriteUIFile(t, filepath.Join(sandbox, "report_a.pdf"), "IDENTICAL-PDF-BYTES-1234")
	mustWriteUIFile(t, filepath.Join(sandbox, "report_b.pdf"), "IDENTICAL-PDF-BYTES-1234")
	mustWriteUIFile(t, filepath.Join(sandbox, "notes.md"), "Telemetry architecture specification\n")

	m := NewModel(sandbox, "1.0.0")

	// Execute initial refresh command synchronously
	initMsg := m.Init()()
	updated, _ := m.Update(initMsg)
	m = updated.(Model)

	// 1. Dashboard view renders DRY-RUN, PROTECTED project, and planned moves
	dashView := m.View()
	if !strings.Contains(dashView, "DRY-RUN") || !strings.Contains(dashView, "[PROTECTED] api-service") {
		t.Fatalf("dashboard missing DRY-RUN or PROTECTED indicator:\n%s", dashView)
	}

	// Pressing Enter while in DRY-RUN must NOT move files
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if cmd != nil {
		t.Fatal("expected nil command when pressing Enter in safe DRY-RUN mode")
	}

	// 2. Switch to Tab 2 (Duplicates) and verify SHA-256 group renders
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = updated.(Model)
	dupView := m.View()
	if !strings.Contains(dupView, "SIZE-FIRST SHA-256 DUPLICATES") || !strings.Contains(dupView, "COPIES:1") {
		t.Fatalf("duplicates tab missing expected group:\n%s", dupView)
	}

	// 3. Switch to Tab 3 (Search), focus input with '/', type "Telemetry"
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)
	updated, searchCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Telemetry")})
	m = updated.(Model)
	if searchCmd == nil {
		t.Fatal("expected async search command on typing")
	}
	updated, _ = m.Update(searchCmd())
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)
	if !strings.Contains(m.View(), "notes.md") {
		t.Fatalf("search tab did not render notes.md hit:\n%s", m.View())
	}

	// 4. Return to Tab 1, arm LIVE mode ('m'), press Enter to execute, verify auto-disarm + History Tab 4 rollback!
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = updated.(Model)
	if !m.liveArmed {
		t.Fatal("expected liveArmed=true after pressing 'm'")
	}

	updated, applyCmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if applyCmd == nil {
		t.Fatal("expected organize command when pressing Enter in LIVE mode")
	}
	actionMsg := applyCmd()
	updated, refreshAfterApply := m.Update(actionMsg)
	m = updated.(Model)
	if m.liveArmed {
		t.Fatal("expected HUD to auto-disarm back to DRY-RUN immediately after apply")
	}
	updated, _ = m.Update(refreshAfterApply())
	m = updated.(Model)

	// Switch to Tab 4 (History / Undo) and trigger rollback via 'u'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'4'}})
	m = updated.(Model)
	if len(m.sessions) != 1 {
		t.Fatalf("expected 1 undo session in Tab 4, got %d", len(m.sessions))
	}
	updated, undoCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u'}})
	m = updated.(Model)
	undoMsg := undoCmd()
	updated, refreshAfterUndo := m.Update(undoMsg)
	m = updated.(Model)
	updated, _ = m.Update(refreshAfterUndo())
	m = updated.(Model)

	if _, err := os.Stat(filepath.Join(sandbox, "notes.md")); err != nil {
		t.Fatalf("expected notes.md restored to root after HUD undo: %v", err)
	}
}

func mustWriteUIFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
}
