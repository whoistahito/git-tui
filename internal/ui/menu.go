package ui

import (
	"strings"

	"github.com/tahaamirhosseini/git-tui/internal/ui/styles"
)

type menuItem struct {
	id     string
	label  string
	danger bool
}

type menuModel struct {
	title  string
	items  []menuItem
	cursor int
}

func newCommitMenu(subject string) *menuModel {
	return &menuModel{
		title: "Commit: " + truncate(subject, 40),
		items: []menuItem{
			{id: "reword", label: "Reword message"},
			{id: "rebase", label: "Interactive rebase from here"},
			{id: "revert", label: "Revert commit", danger: true},
			{id: "undo", label: "Undo last commit (soft reset)", danger: true},
			{id: "reset-mixed", label: "Reset --mixed to here", danger: true},
			{id: "reset-hard", label: "Reset --hard to here", danger: true},
		},
	}
}

func (m *menuModel) up() {
	if m.cursor > 0 {
		m.cursor--
	}
}
func (m *menuModel) down() {
	if m.cursor < len(m.items)-1 {
		m.cursor++
	}
}
func (m *menuModel) selected() menuItem { return m.items[m.cursor] }

func (m *menuModel) view() string {
	var b strings.Builder
	b.WriteString(styles.Header.Render(m.title) + "\n\n")
	for i, it := range m.items {
		label := it.label
		if it.danger {
			label = styles.Conflict.Render(label)
		}
		if i == m.cursor {
			b.WriteString(styles.Selected.Render("› "+it.label) + "\n")
		} else {
			b.WriteString("  " + label + "\n")
		}
	}
	b.WriteString("\n" + styles.Dim.Render("↑/↓ move · enter select · esc cancel"))
	return styles.Overlay.Render(b.String())
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}
