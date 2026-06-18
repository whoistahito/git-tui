package ui

import (
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
)

type commitBox struct {
	ta    textarea.Model
	amend bool
}

func newCommitBox() *commitBox {
	ta := textarea.New()
	ta.Placeholder = "Commit message…"
	ta.ShowLineNumbers = false
	ta.SetHeight(3)
	return &commitBox{ta: ta}
}

func (c *commitBox) message() string { return c.ta.Value() }
func (c *commitBox) reset()          { c.ta.Reset() }
func (c *commitBox) focus() tea.Cmd  { return c.ta.Focus() }
func (c *commitBox) blur()           { c.ta.Blur() }

func (c *commitBox) update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	c.ta, cmd = c.ta.Update(msg)
	return cmd
}

func (c *commitBox) view(w, h int) string {
	if w > 0 {
		c.ta.SetWidth(w)
	}
	title := "Commit"
	if c.amend {
		title = "Commit (amend)"
	}
	return title + "\n" + c.ta.View()
}
