package tui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

func renderWelcome(m Model) string {
	secretCount := 0
	if m.settings.Iterations > 0 {
		secretCount = len(m.deck) / m.settings.Iterations
	}
	title := header.Render("cram")
	subtitle := dim.Render("Memorize creds through repetition")

	cap := "unlimited (drill until correct)"
	if m.settings.Attempts > 0 {
		cap = fmt.Sprintf("%d attempts per secret", m.settings.Attempts)
	}
	shuffle := "shuffled"
	if !m.settings.Shuffle {
		shuffle = "in config order"
	}
	info := fmt.Sprintf(
		"%d secrets × %d iterations = %d prompts\nAttempt cap: %s\nDeck order:  %s",
		secretCount, m.settings.Iterations, len(m.deck), cap, shuffle,
	)
	body := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		subtitle,
		"",
		info,
	)
	return card(body, hint.Render("Enter to start  •  Esc to quit"))
}
