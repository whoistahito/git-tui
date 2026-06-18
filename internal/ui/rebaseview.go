package ui

import (
	"strings"

	"github.com/tahaamirhosseini/git-tui/internal/git"
	"github.com/tahaamirhosseini/git-tui/internal/ui/styles"
)

// rebaseModel edits a list of rebase actions. Actions are stored in todo order
// (oldest first), which is how git presents and applies them.
type rebaseModel struct {
	actions []git.RebaseAction
	baseRef string
	cursor  int
}

// newRebaseModel seeds actions from commits (newest-first as returned by Log)
// covering selected..HEAD, reversed into oldest-first todo order.
func newRebaseModel(commits []git.Commit, fromIdx int) *rebaseModel {
	// commits[0] is HEAD (newest); fromIdx is the oldest commit to include.
	var actions []git.RebaseAction
	for i := fromIdx; i >= 0; i-- {
		c := commits[i]
		h := c.Hash
		if len(h) > 7 {
			h = h[:7]
		}
		actions = append(actions, git.RebaseAction{Hash: h, Op: "pick", Subject: c.Subject})
	}
	baseRef := commits[fromIdx].Hash + "^"
	return &rebaseModel{actions: actions, baseRef: baseRef}
}

func (m *rebaseModel) up() {
	if m.cursor > 0 {
		m.cursor--
	}
}
func (m *rebaseModel) down() {
	if m.cursor < len(m.actions)-1 {
		m.cursor++
	}
}
func (m *rebaseModel) setOp(op string) { m.actions[m.cursor].Op = op }

// moveDown swaps the current action with the one below (reorder).
func (m *rebaseModel) reorderDown() {
	if m.cursor < len(m.actions)-1 {
		m.actions[m.cursor], m.actions[m.cursor+1] = m.actions[m.cursor+1], m.actions[m.cursor]
		m.cursor++
	}
}
func (m *rebaseModel) reorderUp() {
	if m.cursor > 0 {
		m.actions[m.cursor], m.actions[m.cursor-1] = m.actions[m.cursor-1], m.actions[m.cursor]
		m.cursor--
	}
}

func (m *rebaseModel) view() string {
	var b strings.Builder
	b.WriteString(styles.Header.Render("Interactive rebase") + "  " + styles.Dim.Render("(top = oldest)") + "\n\n")
	for i, a := range m.actions {
		op := a.Op
		opStyled := op
		switch op {
		case "drop":
			opStyled = styles.Conflict.Render(op)
		case "squash", "fixup":
			opStyled = styles.Header.Render(op)
		}
		line := opStyled + " " + a.Hash + " " + a.Subject
		if i == m.cursor {
			b.WriteString(styles.Selected.Render("› "+op+" "+a.Hash+" "+a.Subject) + "\n")
		} else {
			b.WriteString("  " + line + "\n")
		}
	}
	b.WriteString("\n" + styles.Dim.Render("p pick · s squash · f fixup · r reword · d drop · J/K reorder · enter apply · esc cancel"))
	return styles.Overlay.Render(b.String())
}
