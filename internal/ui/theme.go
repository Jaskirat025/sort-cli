package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Industrial Telemetry Dark — Strict 60-30-10 Palette
const (
	// 60% Base Canvas
	ColorCanvas = lipgloss.Color("#0D0E10")

	// 30% Structural Panels, Hairlines & Technical Ivory Typography
	ColorPanel       = lipgloss.Color("#181A1F")
	ColorBorder      = lipgloss.Color("#2A2D34")
	ColorTextPrimary = lipgloss.Color("#E8E6E1")
	ColorTextMuted   = lipgloss.Color("#8E929B")

	// 10% Functional Accents (Signal Ochre, Technical Green, Dry Red)
	ColorAmber = lipgloss.Color("#E59838")
	ColorGreen = lipgloss.Color("#4ADE80")
	ColorRed   = lipgloss.Color("#EF4444")
)

type styles struct {
	canvas        lipgloss.Style
	headerBar     lipgloss.Style
	brand         lipgloss.Style
	badgeDryRun   lipgloss.Style
	badgeLive     lipgloss.Style
	tabInactive   lipgloss.Style
	tabActive     lipgloss.Style
	panel         lipgloss.Style
	sectionTitle  lipgloss.Style
	textPrimary   lipgloss.Style
	textMuted     lipgloss.Style
	accent        lipgloss.Style
	protectedTag  lipgloss.Style
	errorTag      lipgloss.Style
	selectedRow   lipgloss.Style
	footerBar     lipgloss.Style
	footerKey     lipgloss.Style
}

func newStyles() styles {
	return styles{
		canvas: lipgloss.NewStyle().
			Background(ColorCanvas).
			Foreground(ColorTextPrimary),

		headerBar: lipgloss.NewStyle().
			Background(ColorPanel).
			Foreground(ColorTextPrimary).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(ColorBorder).
			Padding(0, 1),

		brand: lipgloss.NewStyle().
			Foreground(ColorAmber).
			Bold(true),

		badgeDryRun: lipgloss.NewStyle().
			Background(ColorAmber).
			Foreground(ColorCanvas).
			Bold(true).
			Padding(0, 1),

		badgeLive: lipgloss.NewStyle().
			Background(ColorRed).
			Foreground(ColorTextPrimary).
			Bold(true).
			Padding(0, 1),

		tabInactive: lipgloss.NewStyle().
			Foreground(ColorTextMuted).
			Background(ColorCanvas).
			Padding(0, 2),

		tabActive: lipgloss.NewStyle().
			Foreground(ColorCanvas).
			Background(ColorAmber).
			Bold(true).
			Padding(0, 2),

		panel: lipgloss.NewStyle().
			Background(ColorPanel).
			Foreground(ColorTextPrimary).
			Border(lipgloss.NormalBorder()).
			BorderForeground(ColorBorder).
			Padding(0, 1),

		sectionTitle: lipgloss.NewStyle().
			Foreground(ColorAmber).
			Bold(true),

		textPrimary: lipgloss.NewStyle().
			Foreground(ColorTextPrimary),

		textMuted: lipgloss.NewStyle().
			Foreground(ColorTextMuted),

		accent: lipgloss.NewStyle().
			Foreground(ColorAmber).
			Bold(true),

		protectedTag: lipgloss.NewStyle().
			Foreground(ColorGreen).
			Bold(true),

		errorTag: lipgloss.NewStyle().
			Foreground(ColorRed).
			Bold(true),

		selectedRow: lipgloss.NewStyle().
			Foreground(ColorAmber).
			Bold(true),

		footerBar: lipgloss.NewStyle().
			Background(ColorPanel).
			Foreground(ColorTextMuted).
			BorderStyle(lipgloss.NormalBorder()).
			BorderTop(true).
			BorderForeground(ColorBorder).
			Padding(0, 1),

		footerKey: lipgloss.NewStyle().
			Foreground(ColorAmber).
			Bold(true),
	}
}

// FormatBytes formats byte counts with fixed-precision tabular numerals.
func FormatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func truncateMiddle(s string, maxLen int) string {
	if maxLen <= 6 || len(s) <= maxLen {
		return s
	}
	left := (maxLen - 3) / 2
	right := maxLen - 3 - left
	return s[:left] + "..." + s[len(s)-right:]
}

func padOrTrim(s string, width int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if width <= 0 {
		return ""
	}
	if len(s) > width {
		if width <= 3 {
			return s[:width]
		}
		return s[:width-3] + "..."
	}
	return s + strings.Repeat(" ", width-len(s))
}
