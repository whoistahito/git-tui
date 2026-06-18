package ui

import (
	"strings"

	"github.com/tahaamirhosseini/git-tui/internal/ui/styles"
)

type branchListModel struct {
	branches []string
	current  string
	cursor   int
}

func newBranchList(branches []string, current string) *branchListModel {
	m := &branchListModel{branches: branches, current: current}
	for i, b := range branches {
		if b == current {
			m.cursor = i
		}
	}
	return m
}

func (m *branchListModel) up() {
	if m.cursor > 0 {
		m.cursor--
	}
}
func (m *branchListModel) down() {
	if m.cursor < len(m.branches)-1 {
		m.cursor++
	}
}
func (m *branchListModel) selected() string {
	if len(m.branches) == 0 {
		return ""
	}
	return m.branches[m.cursor]
}

func (m *branchListModel) view() string {
	var b strings.Builder
	b.WriteString(styles.Header.Render("Branches") + "\n\n")
	for i, name := range m.branches {
		marker := "  "
		if name == m.current {
			marker = "* "
		}
		line := marker + name
		if i == m.cursor {
			b.WriteString(styles.Selected.Render("› "+line) + "\n")
		} else {
			b.WriteString("  " + line + "\n")
		}
	}
	b.WriteString("\n" + styles.Dim.Render("enter checkout · n new · d delete · esc cancel"))
	return styles.Overlay.Render(b.String())
}
