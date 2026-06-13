package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/mbbennis/cram/internal/diff"
	"github.com/mbbennis/cram/internal/session"
)

type drillPhase int

const (
	phaseTyping drillPhase = iota
	phaseCorrect
	phaseRevealed
	phaseResolveError
)

type drillModel struct {
	prompt      session.Prompt
	target      string
	targetErr   error
	input       textinput.Model
	phase       drillPhase
	attempts    int
	maxAttempts int
	lastDiff    []diff.Segment
	showReveal  bool // user pressed Ctrl+R to peek at the answer
}

// drillDoneMsg is emitted when the prompt is finished and the parent should advance.
type drillDoneMsg struct {
	name     string
	attempts int
}

func newDrillModel(p session.Prompt, maxAttempts int) drillModel {
	ti := textinput.New()
	ti.Focus()
	ti.CharLimit = 1024
	ti.Width = 40
	ti.Prompt = "› "
	if p.Secret.Mask {
		ti.EchoMode = textinput.EchoPassword
		ti.EchoCharacter = '•'
	}

	target, err := p.Secret.Resolve()
	phase := phaseTyping
	if err != nil {
		phase = phaseResolveError
	}

	return drillModel{
		prompt:      p,
		target:      target,
		targetErr:   err,
		input:       ti,
		phase:       phase,
		maxAttempts: maxAttempts,
	}
}

func (m drillModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m drillModel) Update(msg tea.Msg) (drillModel, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "enter":
			return m.handleEnter()
		case "ctrl+r":
			switch m.phase {
			case phaseTyping:
				if m.lastDiff != nil {
					m.showReveal = !m.showReveal
				}
			case phaseRevealed:
				m.showReveal = !m.showReveal
			}
			return m, nil
		}
	}

	if m.phase == phaseTyping {
		// Any keystroke that flows into the input also closes the reveal —
		// the user must explicitly re-peek if they want to see it again.
		if _, isKey := msg.(tea.KeyMsg); isKey {
			m.showReveal = false
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m drillModel) handleEnter() (drillModel, tea.Cmd) {
	switch m.phase {
	case phaseTyping:
		got := m.input.Value()
		if got == m.target {
			m.attempts++
			m.phase = phaseCorrect
			name := m.prompt.Secret.Name
			attempts := m.attempts
			return m, tea.Tick(450*time.Millisecond, func(time.Time) tea.Msg {
				return drillDoneMsg{name: name, attempts: attempts}
			})
		}
		m.attempts++
		m.lastDiff = diff.Compare(got, m.target)
		m.input.SetValue("")
		m.showReveal = false
		if m.maxAttempts > 0 && m.attempts >= m.maxAttempts {
			m.phase = phaseRevealed
		}
		return m, nil
	case phaseRevealed:
		name := m.prompt.Secret.Name
		attempts := m.attempts
		return m, func() tea.Msg {
			return drillDoneMsg{name: name, attempts: attempts}
		}
	case phaseResolveError:
		name := m.prompt.Secret.Name
		return m, func() tea.Msg {
			return drillDoneMsg{name: name, attempts: 0}
		}
	}
	return m, nil
}

func (m drillModel) View() string {
	title := header.Render(m.prompt.Secret.Name)
	progress := dim.Render(fmt.Sprintf("[%d / %d]", m.prompt.Index, m.prompt.Total))
	titleLine := lipgloss.JoinHorizontal(lipgloss.Top, title, "   ", progress)

	var body, hintLine string
	switch m.phase {
	case phaseTyping:
		body = m.input.View()
		if m.lastDiff != nil {
			body += "\n\n" + bad.Render("✗ incorrect")
			if m.showReveal {
				body += "\n\n" + dim.Render(fmt.Sprintf("%-14s", "you typed")) + renderDiff(m.lastDiff)
				body += "\n" + dim.Render(fmt.Sprintf("%-14s", "expected")) + success.Render(m.target)
			} else {
				body += "\n\n\n"
			}
			if m.maxAttempts > 0 {
				body += "\n\n" + dim.Render(fmt.Sprintf("attempts: %d / %d", m.attempts, m.maxAttempts))
			} else {
				body += "\n\n" + dim.Render(fmt.Sprintf("attempts: %d", m.attempts))
			}
		}
		hintLine = hint.Render(m.typingHint())
	case phaseCorrect:
		body = success.Render("✓ correct")
		body += "\n\n" + dim.Render(fmt.Sprintf("on attempt %d", m.attempts))
	case phaseRevealed:
		body = warn.Render("✗ out of attempts")
		if m.showReveal {
			body += "\n\n" + dim.Render(fmt.Sprintf("%-14s", "you typed")) + renderDiff(m.lastDiff)
			body += "\n" + dim.Render(fmt.Sprintf("%-14s", "expected")) + success.Render(m.target)
			hintLine = hint.Render("Ctrl+R to hide  •  Enter to advance")
		} else {
			body += "\n\n\n"
			hintLine = hint.Render("Ctrl+R to reveal  •  Enter to advance")
		}
	case phaseResolveError:
		body = bad.Render("✗ resolve failed")
		body += "\n\n" + dim.Render(m.targetErr.Error())
		hintLine = hint.Render("Enter to skip")
	}

	return card(lipgloss.JoinVertical(lipgloss.Left, titleLine, "", body), hintLine)
}

func (m drillModel) typingHint() string {
	base := "Enter to submit  •  Esc to quit"
	if m.lastDiff == nil {
		return base
	}
	if m.showReveal {
		return "Enter to submit  •  Ctrl+R to hide  •  Esc to quit"
	}
	return "Enter to submit  •  Ctrl+R to reveal  •  Esc to quit"
}

func renderDiff(segs []diff.Segment) string {
	var b strings.Builder
	for _, s := range segs {
		switch s.Kind {
		case diff.Correct:
			b.WriteString(diffCorrect.Render(string(s.Rune)))
		case diff.Wrong:
			b.WriteString(diffWrong.Render(string(s.Rune)))
		case diff.Extra:
			b.WriteString(diffExtra.Render(string(s.Rune)))
		case diff.Missing:
			b.WriteString(diffMissing.Render("·"))
		}
	}
	return b.String()
}
