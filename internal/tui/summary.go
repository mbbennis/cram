package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func renderSummary(m Model) string {
	title := header.Render("Session summary")

	stats := m.stats.Secrets()
	exitHint := hint.Render("Any key to exit")
	if len(stats) == 0 {
		body := dim.Render("No prompts completed.")
		return card(lipgloss.JoinVertical(lipgloss.Left, title, "", body), exitHint)
	}

	var rows []string
	rows = append(rows, dim.Render(
		fmt.Sprintf("%-30s  %8s  %10s  %8s", "Secret", "attempts", "first-try", "avg"),
	))
	for _, e := range stats {
		var avg float64
		var rate float64
		if e.Total > 0 {
			avg = float64(e.Attempts) / float64(e.Total)
			rate = float64(e.FirstTry) / float64(e.Total) * 100
		}
		row := fmt.Sprintf("%-30s  %8d  %9.0f%%  %8.2f",
			truncate(e.Name, 30), e.Attempts, rate, avg,
		)
		rows = append(rows, row)
	}
	body := strings.Join(rows, "\n")

	return card(lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		body,
	), exitHint)
}

func truncate(s string, n int) string {
	if len([]rune(s)) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n-1]) + "…"
}
