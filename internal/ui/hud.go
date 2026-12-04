package ui

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"sort-cli/internal/dedup"
	"sort-cli/internal/organizer"
	"sort-cli/internal/scanner"
	"sort-cli/internal/search"
	"sort-cli/internal/undo"
)

// Tab identifies each of the 4 primary HUD views.
type Tab int

const (
	TabDashboard  Tab = 0
	TabDuplicates Tab = 1
	TabSearch     Tab = 2
	TabHistory    Tab = 3
)

type refreshDoneMsg struct {
	plan     organizer.Plan
	dedup    dedup.Result
	sessions []undo.SessionSummary
	err      error
}

type actionDoneMsg struct {
	status string
	isErr  bool
}

type searchDoneMsg struct {
	query  string
	result search.Result
	err    error
}

// Model holds state for the Industrial Telemetry Dark terminal HUD.
type Model struct {
	root        string
	version     string
	width       int
	height      int
	activeTab   Tab
	liveArmed   bool
	busy        bool
	statusMsg   string
	statusIsErr bool

	presets     []organizer.PresetInfo
	presetIdx   int
	plan        organizer.Plan
	moveCursor  int

	dedupRes    dedup.Result
	dupCursor   int

	searchInput   string
	searchEditing bool
	searchRes     search.Result
	searchCursor  int

	sessions   []undo.SessionSummary
	histCursor int

	st styles
}

// NewModel creates a new HUD Model initialized in safe DRY-RUN mode.
func NewModel(root, version string) Model {
	absRoot, err := filepath.Abs(filepath.Clean(root))
	if err != nil {
		absRoot = filepath.Clean(root)
	}
	presets := organizer.Presets()
	return Model{
		root:      absRoot,
		version:   version,
		width:     104,
		height:    30,
		activeTab: TabDashboard,
		liveArmed: false,
		busy:      true,
		statusMsg: "Scanning workspace and evaluating Project-Aware Guard...",
		presets:   presets,
		presetIdx: 0,
		st:        newStyles(),
	}
}

// Launch starts the full-screen Bubble Tea HUD when attached to an interactive terminal,
// or emits a crisp non-interactive Dry-Run telemetry snapshot in headless/test streams.
func Launch(targetDir, version string, stdout io.Writer) error {
	if !isInteractiveTTY(os.Stdin, stdout) {
		plan, err := organizer.BuildPlan(context.Background(), targetDir, organizer.DefaultOptions())
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "[HUD] S.O.R.T. v%s // target=%s // mode=DRY-RUN // files=%d protected=%d moves=%d\n",
			version, plan.Root, plan.ScannedFiles, len(plan.Protected), len(plan.Moves))
		return nil
	}

	p := tea.NewProgram(NewModel(targetDir, version), tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func isInteractiveTTY(stdin *os.File, stdout io.Writer) bool {
	outFile, ok := stdout.(*os.File)
	if !ok || stdin == nil {
		return false
	}
	inInfo, err := stdin.Stat()
	if err != nil || (inInfo.Mode()&os.ModeCharDevice) == 0 {
		return false
	}
	outInfo, err := outFile.Stat()
	if err != nil || (outInfo.Mode()&os.ModeCharDevice) == 0 {
		return false
	}
	return true
}

// Init triggers the initial asynchronous scan, deduplication, and history load.
func (m Model) Init() tea.Cmd {
	return m.refreshCmd()
}

func (m Model) refreshCmd() tea.Cmd {
	root := m.root
	preset := m.presets[m.presetIdx].Name
	return func() tea.Msg {
		ctx := context.Background()
		plan, err := organizer.BuildPlan(ctx, root, organizer.Options{Preset: preset})
		if err != nil {
			return refreshDoneMsg{err: err}
		}

		scanOpts := scanner.DefaultOptions()
		scanRes, err := scanner.Scan(ctx, root, scanOpts)
		if err != nil {
			return refreshDoneMsg{err: err}
		}

		dedupRes, err := dedup.Find(ctx, scanRes.Files, dedup.DefaultOptions())
		if err != nil {
			return refreshDoneMsg{err: err}
		}

		sessions, _ := undo.ListSessions(root)
		return refreshDoneMsg{
			plan:     plan,
			dedup:    dedupRes,
			sessions: sessions,
		}
	}
}

func (m Model) runOrganizeCmd() tea.Cmd {
	plan := m.plan
	return func() tea.Msg {
		res, err := organizer.Execute(plan, true)
		if err != nil {
			return actionDoneMsg{status: fmt.Sprintf("Organize error: %v", err), isErr: true}
		}
		return actionDoneMsg{
			status: fmt.Sprintf("Applied %d move(s) under %s [undo session: %s].", res.AppliedCount, plan.Preset, res.SessionID),
		}
	}
}

func (m Model) runQuarantineCmd() tea.Cmd {
	root := m.root
	groups := m.dedupRes.Groups
	return func() tea.Msg {
		moves, err := dedup.PlanOrApplyQuarantine(root, groups, true)
		if err != nil {
			return actionDoneMsg{status: fmt.Sprintf("Quarantine error: %v", err), isErr: true}
		}
		var recorded []undo.RecordedMove
		for _, mv := range moves {
			if mv.Applied {
				recorded = append(recorded, undo.RecordedMove{
					Source:      mv.Source,
					Destination: mv.Destination,
					Size:        mv.Size,
					Category:    "_SORT_Duplicates",
					Reason:      "sha256:" + mv.Hash[:12],
				})
			}
		}
		var sessID string
		if len(recorded) > 0 {
			sess, _, saveErr := undo.SaveSession(root, "dedup", "", recorded)
			if saveErr != nil {
				return actionDoneMsg{status: fmt.Sprintf("Quarantined %d files, journal error: %v", len(recorded), saveErr), isErr: true}
			}
			sessID = sess.ID
		}
		return actionDoneMsg{
			status: fmt.Sprintf("Quarantined %d duplicate file(s) into _SORT_Duplicates/ [undo: %s].", len(recorded), sessID),
		}
	}
}

func (m Model) runUndoCmd(sessionID string) tea.Cmd {
	root := m.root
	return func() tea.Msg {
		rep, err := undo.Rollback(root, sessionID, false)
		if err != nil {
			return actionDoneMsg{status: fmt.Sprintf("Rollback error: %v", err), isErr: true}
		}
		return actionDoneMsg{
			status: fmt.Sprintf("Rolled back session %s: restored %d file(s).", rep.SessionID, rep.RestoredCount),
		}
	}
}

func (m Model) runSearchCmd(query string) tea.Cmd {
	root := m.root
	trimmed := strings.TrimSpace(query)
	return func() tea.Msg {
		if trimmed == "" {
			return searchDoneMsg{query: query, result: search.Result{Root: root}}
		}
		res, err := search.Search(context.Background(), root, search.DefaultOptions(trimmed))
		return searchDoneMsg{query: query, result: res, err: err}
	}
}

// Update handles terminal resize, async results, and keyboard navigation across all 4 tabs.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 {
			m.width = msg.Width
		}
		if msg.Height > 0 {
			m.height = msg.Height
		}
		return m, nil

	case refreshDoneMsg:
		m.busy = false
		if msg.err != nil {
			m.statusMsg = fmt.Sprintf("Scan failed: %v", msg.err)
			m.statusIsErr = true
			return m, nil
		}
		m.plan = msg.plan
		m.dedupRes = msg.dedup
		m.sessions = msg.sessions
		m.clampCursors()
		if strings.HasPrefix(m.statusMsg, "Scanning") {
			m.statusMsg = fmt.Sprintf("Ready // %d files scanned, %d protected project(s), %d planned move(s).",
				m.plan.ScannedFiles, len(m.plan.Protected), len(m.plan.Moves))
			m.statusIsErr = false
		}
		return m, nil

	case actionDoneMsg:
		m.liveArmed = false // Auto-disarm back to safe DRY-RUN after any disk operation
		m.statusMsg = msg.status
		m.statusIsErr = msg.isErr
		m.busy = true
		return m, m.refreshCmd()

	case searchDoneMsg:
		if msg.query != m.searchInput {
			return m, nil
		}
		if msg.err != nil {
			m.statusMsg = fmt.Sprintf("Search error: %v", msg.err)
			m.statusIsErr = true
			return m, nil
		}
		m.searchRes = msg.result
		m.searchCursor = 0
		m.statusMsg = fmt.Sprintf("Search %q: %d hit(s) in %.2f ms.",
			msg.result.Query, len(msg.result.Hits), msg.result.DurationMS)
		m.statusIsErr = false
		return m, nil

	case tea.KeyMsg:
		if m.activeTab == TabSearch && m.searchEditing {
			return m.handleSearchInputKey(msg)
		}
		return m.handleGlobalKey(msg)
	}

	return m, nil
}

func (m Model) handleSearchInputKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit
	case tea.KeyEsc, tea.KeyEnter:
		m.searchEditing = false
		m.statusMsg = "Exited search input. Use Up/Down to inspect hits or press [/] to edit query."
		m.statusIsErr = false
		return m, nil
	case tea.KeyBackspace, tea.KeyDelete:
		if len(m.searchInput) > 0 {
			_, size := utf8.DecodeLastRuneInString(m.searchInput)
			m.searchInput = m.searchInput[:len(m.searchInput)-size]
			return m, m.runSearchCmd(m.searchInput)
		}
		return m, nil
	case tea.KeySpace:
		m.searchInput += " "
		return m, m.runSearchCmd(m.searchInput)
	case tea.KeyRunes:
		m.searchInput += string(msg.Runes)
		return m, m.runSearchCmd(m.searchInput)
	}
	return m, nil
}

func (m Model) handleGlobalKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "tab", "right", "l":
		m.activeTab = (m.activeTab + 1) % 4
		return m, nil
	case "shift+tab", "left", "h":
		m.activeTab = (m.activeTab + 3) % 4
		return m, nil
	case "1":
		m.activeTab = TabDashboard
		return m, nil
	case "2":
		m.activeTab = TabDuplicates
		return m, nil
	case "3":
		m.activeTab = TabSearch
		return m, nil
	case "4":
		m.activeTab = TabHistory
		return m, nil
	case "m":
		m.liveArmed = !m.liveArmed
		if m.liveArmed {
			m.statusMsg = "LIVE MODE ARMED: pressing Enter/x will execute real moves and write an Undo journal."
		} else {
			m.statusMsg = "Switched to safe DRY-RUN mode: no disk changes will occur."
		}
		m.statusIsErr = false
		return m, nil
	case "r":
		m.busy = true
		m.statusMsg = "Scanning workspace..."
		m.statusIsErr = false
		return m, m.refreshCmd()
	}

	switch m.activeTab {
	case TabDashboard:
		switch key {
		case "p":
			m.presetIdx = (m.presetIdx + 1) % len(m.presets)
			m.moveCursor = 0
			m.busy = true
			m.statusMsg = fmt.Sprintf("Switched preset to %s — recomputing Dry-Run plan...", m.presets[m.presetIdx].Name)
			m.statusIsErr = false
			return m, m.refreshCmd()
		case "up", "k":
			if m.moveCursor > 0 {
				m.moveCursor--
			}
		case "down", "j":
			if m.moveCursor+1 < len(m.plan.Moves) {
				m.moveCursor++
			}
		case "enter":
			if !m.liveArmed {
				m.statusMsg = "DRY-RUN active (0 files moved). Press [m] to arm LIVE mode, then [Enter] to apply."
				m.statusIsErr = false
				return m, nil
			}
			if len(m.plan.Moves) == 0 {
				m.statusMsg = "Nothing to move under the selected preset."
				m.liveArmed = false
				return m, nil
			}
			m.busy = true
			m.statusMsg = "Applying organization plan and recording Undo journal..."
			return m, m.runOrganizeCmd()
		}

	case TabDuplicates:
		switch key {
		case "up", "k":
			if m.dupCursor > 0 {
				m.dupCursor--
			}
		case "down", "j":
			if m.dupCursor+1 < len(m.dedupRes.Groups) {
				m.dupCursor++
			}
		case "enter", "x":
			if !m.liveArmed {
				m.statusMsg = "DRY-RUN active. Press [m] to arm LIVE mode, then [x] or [Enter] to quarantine duplicates."
				m.statusIsErr = false
				return m, nil
			}
			if len(m.dedupRes.Groups) == 0 {
				m.statusMsg = "No duplicate files detected."
				m.liveArmed = false
				return m, nil
			}
			m.busy = true
			m.statusMsg = "Quarantining duplicates into _SORT_Duplicates/..."
			return m, m.runQuarantineCmd()
		}

	case TabSearch:
		switch key {
		case "/", "enter", "i":
			m.searchEditing = true
			m.statusMsg = "Type search query (live filename + content). Press [Esc] or [Enter] to browse hits."
			m.statusIsErr = false
			return m, nil
		case "up", "k":
			if m.searchCursor > 0 {
				m.searchCursor--
			}
		case "down", "j":
			if m.searchCursor+1 < len(m.searchRes.Hits) {
				m.searchCursor++
			}
		}

	case TabHistory:
		switch key {
		case "up", "k":
			if m.histCursor > 0 {
				m.histCursor--
			}
		case "down", "j":
			if m.histCursor+1 < len(m.sessions) {
				m.histCursor++
			}
		case "enter", "u":
			if len(m.sessions) == 0 {
				m.statusMsg = "No saved sessions in .sort_history/ to roll back."
				m.statusIsErr = false
				return m, nil
			}
			targetID := m.sessions[m.histCursor].ID
			m.busy = true
			m.statusMsg = fmt.Sprintf("Rolling back session %s...", targetID)
			m.statusIsErr = false
			return m, m.runUndoCmd(targetID)
		}
	}

	return m, nil
}

func (m *Model) clampCursors() {
	if m.moveCursor >= len(m.plan.Moves) {
		m.moveCursor = maxInt(0, len(m.plan.Moves)-1)
	}
	if m.dupCursor >= len(m.dedupRes.Groups) {
		m.dupCursor = maxInt(0, len(m.dedupRes.Groups)-1)
	}
	if m.searchCursor >= len(m.searchRes.Hits) {
		m.searchCursor = maxInt(0, len(m.searchRes.Hits)-1)
	}
	if m.histCursor >= len(m.sessions) {
		m.histCursor = maxInt(0, len(m.sessions)-1)
	}
}

// View renders the complete 60-30-10 Industrial Telemetry Dark interface.
func (m Model) View() string {
	w := m.width
	if w < 72 {
		w = 72
	}

	header := m.renderHeader(w)
	tabs := m.renderTabs(w)

	bodyHeight := m.height - 9
	if bodyHeight < 10 {
		bodyHeight = 10
	}

	var body string
	switch m.activeTab {
	case TabDashboard:
		body = m.renderDashboard(w, bodyHeight)
	case TabDuplicates:
		body = m.renderDuplicates(w, bodyHeight)
	case TabSearch:
		body = m.renderSearch(w, bodyHeight)
	case TabHistory:
		body = m.renderHistory(w, bodyHeight)
	}

	footer := m.renderFooter(w)
	return lipgloss.JoinVertical(lipgloss.Left, header, tabs, body, footer)
}

func (m Model) renderHeader(w int) string {
	modeBadge := m.st.badgeDryRun.Render("DRY-RUN")
	if m.liveArmed {
		modeBadge = m.st.badgeLive.Render("LIVE ARMED")
	}

	left := fmt.Sprintf("%s %s  %s",
		m.st.brand.Render("S.O.R.T. // v"+m.version),
		modeBadge,
		m.st.textPrimary.Render(truncateMiddle(m.root, maxInt(24, w-58))),
	)

	telemetry := fmt.Sprintf("FILES:%d  GUARD:%d  DUP:%s  %.1fms",
		m.plan.ScannedFiles,
		len(m.plan.Protected),
		FormatBytes(m.dedupRes.TotalReclaimableBytes),
		m.plan.DurationMS,
	)

	gap := w - lipgloss.Width(left) - len(telemetry) - 4
	if gap < 2 {
		gap = 2
	}
	row := left + strings.Repeat(" ", gap) + m.st.textMuted.Render(telemetry)
	return m.st.headerBar.Width(w).Render(row)
}

func (m Model) renderTabs(w int) string {
	labels := []string{
		"1 DASHBOARD & PRESETS",
		"2 DUPLICATES",
		"3 SEARCH",
		"4 HISTORY / UNDO",
	}
	var rendered []string
	for i, lbl := range labels {
		if Tab(i) == m.activeTab {
			rendered = append(rendered, m.st.tabActive.Render(lbl))
		} else {
			rendered = append(rendered, m.st.tabInactive.Render(lbl))
		}
	}
	bar := lipgloss.JoinHorizontal(lipgloss.Top, rendered...)
	return m.st.canvas.Width(w).Render(bar)
}

func (m Model) renderDashboard(w, bodyH int) string {
	innerW := w - 4
	curPreset := m.presets[m.presetIdx]

	var presetTags []string
	for i, p := range m.presets {
		if i == m.presetIdx {
			presetTags = append(presetTags, m.st.accent.Render("["+p.Name+"]"))
		} else {
			presetTags = append(presetTags, m.st.textMuted.Render(" "+p.Name+" "))
		}
	}

	var top strings.Builder
	top.WriteString(m.st.sectionTitle.Render("PRESET PROFILE [p]") + "  " + strings.Join(presetTags, "  ") + "\n")
	top.WriteString(m.st.textMuted.Render(curPreset.Description) + "\n\n")

	top.WriteString(m.st.sectionTitle.Render("PROJECT-AWARE GUARD") + "  ")
	if m.plan.RootProtected {
		top.WriteString(m.st.protectedTag.Render("[PROTECTED ROOT REPOSITORY — 0 FILES ELIGIBLE]") + "\n")
	} else if len(m.plan.Protected) == 0 {
		top.WriteString(m.st.textMuted.Render("0 developer repositories in target (all subfolders safe to inspect)") + "\n")
	} else {
		var guards []string
		for _, g := range m.plan.Protected {
			guards = append(guards, fmt.Sprintf("[PROTECTED] %s (%s)", g.RelPath, strings.Join(g.Markers, ",")))
		}
		top.WriteString(m.st.protectedTag.Render(truncateMiddle(strings.Join(guards, "  |  "), innerW-22)) + "\n")
	}

	topPanel := m.st.panel.Width(w - 2).Render(top.String())

	listRows := maxInt(4, bodyH-8)
	var movesBuf strings.Builder
	movesBuf.WriteString(fmt.Sprintf("%s  %s\n",
		m.st.sectionTitle.Render(fmt.Sprintf("PLANNED OPERATIONS (%d moves, %s)", len(m.plan.Moves), FormatBytes(m.plan.TotalMoveBytes))),
		m.st.textMuted.Render("[Up/Down] Scroll  [m] Arm Live  [Enter] Execute"),
	))

	if len(m.plan.Moves) == 0 {
		movesBuf.WriteString(m.st.textMuted.Render("  No file moves needed under this preset."))
	} else {
		start, end := visibleWindow(m.moveCursor, len(m.plan.Moves), listRows)
		colW := maxInt(20, (innerW-26)/2)
		for i := start; i < end; i++ {
			mv := m.plan.Moves[i]
			prefix := "  "
			if i == m.moveCursor {
				prefix = "> "
			}
			line := fmt.Sprintf("%s%-*s -> %-*s  %10s",
				prefix,
				colW, padOrTrim(mv.RelSource, colW),
				colW, padOrTrim(mv.RelDest, colW),
				FormatBytes(mv.Size),
			)
			if i == m.moveCursor {
				movesBuf.WriteString(m.st.selectedRow.Render(line) + "\n")
			} else {
				movesBuf.WriteString(m.st.textPrimary.Render(line) + "\n")
			}
		}
	}

	bottomPanel := m.st.panel.Width(w - 2).Render(strings.TrimRight(movesBuf.String(), "\n"))
	return lipgloss.JoinVertical(lipgloss.Left, topPanel, bottomPanel)
}

func (m Model) renderDuplicates(w, bodyH int) string {
	innerW := w - 4
	listRows := maxInt(4, bodyH-8)

	var buf strings.Builder
	buf.WriteString(fmt.Sprintf("%s  %s\n",
		m.st.sectionTitle.Render(fmt.Sprintf("SIZE-FIRST SHA-256 DUPLICATES // %d groups (%d extra copies, %s reclaimable)",
			len(m.dedupRes.Groups), m.dedupRes.DuplicateCount, FormatBytes(m.dedupRes.TotalReclaimableBytes))),
		m.st.textMuted.Render(fmt.Sprintf("Hashed %d/%d size candidates", m.dedupRes.HashedFiles, m.dedupRes.TotalInputFiles)),
	))

	if len(m.dedupRes.Groups) == 0 {
		buf.WriteString("\n" + m.st.textMuted.Render("  Zero byte-identical duplicate files detected."))
		return m.st.panel.Width(w - 2).Render(buf.String())
	}

	start, end := visibleWindow(m.dupCursor, len(m.dedupRes.Groups), listRows)
	keepW := maxInt(24, innerW-44)
	for i := start; i < end; i++ {
		g := m.dedupRes.Groups[i]
		prefix := "  "
		if i == m.dupCursor {
			prefix = "> "
		}
		row := fmt.Sprintf("%sSHA256:%s  KEEP:%-*s  COPIES:%-3d  RECLAIM:%10s",
			prefix,
			g.Hash[:12],
			keepW, padOrTrim(g.Original.RelPath, keepW),
			len(g.Duplicates),
			FormatBytes(g.ReclaimableBytes),
		)
		if i == m.dupCursor {
			buf.WriteString(m.st.selectedRow.Render(row) + "\n")
		} else {
			buf.WriteString(m.st.textPrimary.Render(row) + "\n")
		}
	}

	sel := m.dedupRes.Groups[m.dupCursor]
	var detail strings.Builder
	detail.WriteString(m.st.sectionTitle.Render("SELECTED GROUP COPIES (quarantine target: _SORT_Duplicates/)") + "\n")
	detail.WriteString(m.st.protectedTag.Render("  [KEEP ORIGINAL] "+sel.Original.RelPath) + "\n")
	for idx, d := range sel.Duplicates {
		if idx >= 4 {
			detail.WriteString(m.st.textMuted.Render(fmt.Sprintf("  ... +%d more duplicate copy(s)", len(sel.Duplicates)-4)) + "\n")
			break
		}
		detail.WriteString(m.st.textPrimary.Render("  [QUARANTINE]    "+d.RelPath) + "\n")
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		m.st.panel.Width(w-2).Render(strings.TrimRight(buf.String(), "\n")),
		m.st.panel.Width(w-2).Render(strings.TrimRight(detail.String(), "\n")),
	)
}

func (m Model) renderSearch(w, bodyH int) string {
	innerW := w - 4
	cursorGlyph := ""
	modeHint := "[/] Focus Search Input"
	if m.searchEditing {
		cursorGlyph = "_"
		modeHint = "[TYPING LIVE — Esc/Enter to finish]"
	}

	queryBox := fmt.Sprintf("%s  %s%s   %s",
		m.st.sectionTitle.Render("QUERY >"),
		m.st.textPrimary.Render(m.searchInput),
		m.st.accent.Render(cursorGlyph),
		m.st.textMuted.Render(modeHint),
	)
	inputPanel := m.st.panel.Width(w - 2).Render(queryBox)

	listRows := maxInt(5, bodyH-7)
	var hitsBuf strings.Builder
	hitsBuf.WriteString(fmt.Sprintf("%s  %s\n",
		m.st.sectionTitle.Render(fmt.Sprintf("RESULTS (%d hits)", len(m.searchRes.Hits))),
		m.st.textMuted.Render(fmt.Sprintf("Inspected %d text files in %.2f ms", m.searchRes.InspectedText, m.searchRes.DurationMS)),
	))

	if strings.TrimSpace(m.searchInput) == "" {
		hitsBuf.WriteString(m.st.textMuted.Render("  Press [/] and type to search filenames and text contents instantly."))
	} else if len(m.searchRes.Hits) == 0 {
		hitsBuf.WriteString(m.st.textMuted.Render("  No matching files or lines found."))
	} else {
		start, end := visibleWindow(m.searchCursor, len(m.searchRes.Hits), listRows)
		for i := start; i < end; i++ {
			h := m.searchRes.Hits[i]
			prefix := "  "
			if i == m.searchCursor {
				prefix = "> "
			}
			var line string
			if h.MatchType == "filename" {
				line = fmt.Sprintf("%s[FILE ] %-32s  (%s)", prefix, padOrTrim(h.RelPath, 32), FormatBytes(h.Size))
			} else {
				snipW := maxInt(20, innerW-46)
				line = fmt.Sprintf("%s[L%-4d] %-30s | %s",
					prefix, h.Line, padOrTrim(h.RelPath, 30), padOrTrim(h.Snippet, snipW))
			}
			if i == m.searchCursor {
				hitsBuf.WriteString(m.st.selectedRow.Render(line) + "\n")
			} else {
				hitsBuf.WriteString(m.st.textPrimary.Render(line) + "\n")
			}
		}
	}

	resultsPanel := m.st.panel.Width(w - 2).Render(strings.TrimRight(hitsBuf.String(), "\n"))
	return lipgloss.JoinVertical(lipgloss.Left, inputPanel, resultsPanel)
}

func (m Model) renderHistory(w, bodyH int) string {
	listRows := maxInt(5, bodyH-5)
	var buf strings.Builder
	buf.WriteString(fmt.Sprintf("%s  %s\n",
		m.st.sectionTitle.Render(fmt.Sprintf("DISK UNDO JOURNALS (.sort_history/) // %d session(s)", len(m.sessions))),
		m.st.textMuted.Render("[Up/Down] Select Session  [u / Enter] Rollback Immediately"),
	))

	if len(m.sessions) == 0 {
		buf.WriteString("\n" + m.st.textMuted.Render("  No applied sessions recorded yet. Every --apply writes a reversible JSON journal here."))
		return m.st.panel.Width(w - 2).Render(buf.String())
	}

	start, end := visibleWindow(m.histCursor, len(m.sessions), listRows)
	for i := start; i < end; i++ {
		s := m.sessions[i]
		prefix := "  "
		if i == m.histCursor {
			prefix = "> "
		}
		presetLbl := s.Preset
		if presetLbl == "" {
			presetLbl = "-"
		}
		line := fmt.Sprintf("%s%-20s  CMD:%-9s  PRESET:%-15s  OPS:%-4d  SIZE:%10s  %s",
			prefix,
			s.ID,
			s.Command,
			padOrTrim(presetLbl, 15),
			s.OperationCount,
			FormatBytes(s.TotalBytes),
			s.CreatedAt.Format("2006-01-02 15:04:05 UTC"),
		)
		if i == m.histCursor {
			buf.WriteString(m.st.selectedRow.Render(line) + "\n")
		} else {
			buf.WriteString(m.st.textPrimary.Render(line) + "\n")
		}
	}

	return m.st.panel.Width(w - 2).Render(strings.TrimRight(buf.String(), "\n"))
}

func (m Model) renderFooter(w int) string {
	statusStyle := m.st.textPrimary
	if m.statusIsErr {
		statusStyle = m.st.errorTag
	}
	statusLine := statusStyle.Render(padOrTrim(m.statusMsg, maxInt(30, w-4)))

	keys := fmt.Sprintf("%s Views  %s Navigate  %s Preset  %s Toggle Dry/Live  %s Search  %s Rescan  %s Quit",
		m.st.footerKey.Render("[Tab/1-4]"),
		m.st.footerKey.Render("[Up/Down]"),
		m.st.footerKey.Render("[p]"),
		m.st.footerKey.Render("[m]"),
		m.st.footerKey.Render("[/]"),
		m.st.footerKey.Render("[r]"),
		m.st.footerKey.Render("[q]"),
	)
	return m.st.footerBar.Width(w).Render(statusLine + "\n" + keys)
}

func visibleWindow(cursor, total, maxRows int) (int, int) {
	if total <= maxRows {
		return 0, total
	}
	start := cursor - maxRows/2
	if start < 0 {
		start = 0
	}
	end := start + maxRows
	if end > total {
		end = total
		start = end - maxRows
	}
	return start, end
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
