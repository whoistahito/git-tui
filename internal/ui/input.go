package ui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/tahaamirhosseini/git-tui/internal/ui/styles"
)

type inputModel struct {
	title string
	kind  string // what the app should do with the value, e.g. "new-branch"
	ti    textinput.Model
}

func newInput(title, kind, placeholder string) *inputModel {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.Focus()
	return &inputModel{title: title, kind: kind, ti: ti}
}

func (m *inputModel) value() string { return m.ti.Value() }

func (m *inputModel) update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.ti, cmd = m.ti.Update(msg)
	return cmd
}

func (m *inputModel) view() string {
	body := styles.Header.Render(m.title) + "\n\n" +
		m.ti.View() + "\n\n" +
		styles.Dim.Render("enter confirm · esc cancel")
	return styles.Overlay.Render(body)
}
