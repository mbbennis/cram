package tui

import "github.com/charmbracelet/lipgloss"

// Fixed card dimensions — every screen renders into this footprint so the
// border doesn't change size between welcome / drill / summary.
const (
	cardWidth  = 64
	cardHeight = 12
)

// card lays out body at the top of a fixed-size card with hintLine pinned to
// the bottom row. Pass an empty hintLine to leave the bottom row blank.
func card(body, hintLine string) string {
	bodyBox := lipgloss.NewStyle().Width(cardWidth).Height(cardHeight - 1).Render(body)
	content := lipgloss.JoinVertical(lipgloss.Left, bodyBox, hintLine)
	return border.Render(content)
}

// Palette — kept central so the look stays consistent across screens.
var (
	header  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7ee8ff"))
	dim     = lipgloss.NewStyle().Foreground(lipgloss.Color("#6f7378"))
	hint    = lipgloss.NewStyle().Foreground(lipgloss.Color("#a0a0a0")).Italic(true)
	success = lipgloss.NewStyle().Foreground(lipgloss.Color("#56d364"))
	warn    = lipgloss.NewStyle().Foreground(lipgloss.Color("#f2cc60"))
	bad     = lipgloss.NewStyle().Foreground(lipgloss.Color("#ff7d8a"))

	border = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(1, 2).
		BorderForeground(lipgloss.Color("#3a3f47"))

	diffCorrect = lipgloss.NewStyle().Foreground(lipgloss.Color("#56d364"))
	diffWrong   = lipgloss.NewStyle().Foreground(lipgloss.Color("#ff7d8a")).Bold(true)
	diffExtra   = lipgloss.NewStyle().Foreground(lipgloss.Color("#ff7d8a")).Strikethrough(true)
	diffMissing = lipgloss.NewStyle().Foreground(lipgloss.Color("#6f7378"))
)
