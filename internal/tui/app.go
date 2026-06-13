// Package tui contains the Bubble Tea TUI for cram.
package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/mbbennis/cram/internal/session"
)

// Settings carries the runtime knobs shown on the welcome screen.
type Settings struct {
	Iterations int
	Attempts   int
	Shuffle    bool
}

type screen int

const (
	screenWelcome screen = iota
	screenDrill
	screenSummary
)

// Model is the root Bubble Tea model.
type Model struct {
	deck     []session.Prompt
	cursor   int
	settings Settings
	stats    *session.Stats
	screen   screen
	drill    drillModel
	width    int
	height   int
}

// New constructs a TUI model around a prebuilt deck.
func New(deck []session.Prompt, s Settings) Model {
	return Model{
		deck:     deck,
		settings: s,
		stats:    session.NewStats(),
		screen:   screenWelcome,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if sz, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = sz.Width, sz.Height
	}

	switch m.screen {
	case screenWelcome:
		if key, ok := msg.(tea.KeyMsg); ok {
			switch key.String() {
			case "ctrl+c", "esc", "q":
				return m, tea.Quit
			case "enter":
				if len(m.deck) == 0 {
					m.screen = screenSummary
					return m, nil
				}
				m.screen = screenDrill
				m.drill = newDrillModel(m.deck[0], m.settings.Attempts)
				return m, m.drill.Init()
			}
		}
		return m, nil

	case screenDrill:
		if done, ok := msg.(drillDoneMsg); ok {
			m.stats.Record(done.name, done.attempts)
			m.cursor++
			if m.cursor >= len(m.deck) {
				m.screen = screenSummary
				return m, nil
			}
			m.drill = newDrillModel(m.deck[m.cursor], m.settings.Attempts)
			return m, m.drill.Init()
		}
		var cmd tea.Cmd
		m.drill, cmd = m.drill.Update(msg)
		if cmd != nil {
			// drillModel may emit tea.Quit (Esc/Ctrl+C); propagate as-is.
			return m, cmd
		}
		return m, nil

	case screenSummary:
		if _, ok := msg.(tea.KeyMsg); ok {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) View() string {
	var body string
	switch m.screen {
	case screenWelcome:
		body = renderWelcome(m)
	case screenDrill:
		body = m.drill.View()
	case screenSummary:
		body = renderSummary(m)
	default:
		return ""
	}
	if m.width == 0 || m.height == 0 {
		return body
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, body)
}
