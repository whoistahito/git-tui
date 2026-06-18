package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/tahaamirhosseini/git-tui/internal/git"
	"github.com/tahaamirhosseini/git-tui/internal/ui/styles"
)

type treeView struct {
	rows   []git.GraphRow
	cursor int
	top    int // first visible row (scroll offset)
}

func newTreeView() *treeView { return &treeView{} }

func (t *treeView) setCommits(c []git.Commit) {
	t.rows = git.AssignLanes(c)
	if t.cursor >= len(t.rows) {
		t.cursor = 0
	}
}

func (t *treeView) selected() git.Commit {
	if len(t.rows) == 0 {
		return git.Commit{}
	}
	return t.rows[t.cursor].Commit
}

func (t *treeView) hasSelection() bool { return len(t.rows) > 0 }

// commits returns the commits in display order (newest first).
func (t *treeView) commits() []git.Commit {
	out := make([]git.Commit, len(t.rows))
	for i, r := range t.rows {
		out[i] = r.Commit
	}
	return out
}

func (t *treeView) moveUp() {
	if t.cursor > 0 {
		t.cursor--
	}
}

func (t *treeView) moveDown() {
	if t.cursor < len(t.rows)-1 {
		t.cursor++
	}
}

func (t *treeView) view(w, h int, focused bool) string {
	if h < 1 {
		return ""
	}
	// keep cursor visible
	if t.cursor < t.top {
		t.top = t.cursor
	}
	if t.cursor >= t.top+h {
		t.top = t.cursor - h + 1
	}
	var b strings.Builder
	for i := t.top; i < len(t.rows) && i < t.top+h; i++ {
		row := t.rows[i]
		c := row.Commit
		indent := strings.Repeat("│ ", row.Lane)
		hash := c.Hash
		if len(hash) > 7 {
			hash = hash[:7]
		}
		refs := ""
		if len(c.Refs) > 0 {
			refs = " (" + strings.Join(c.Refs, ", ") + ")"
		}
		if focused && i == t.cursor {
			line := fmt.Sprintf("› %s● %s%s %s", indent, hash, refs, c.Subject)
			b.WriteString(styles.Selected.Render(ansi.Truncate(line, w, "…")) + "\n")
			continue
		}
		line := fmt.Sprintf("  %s● %s%s %s", indent, styles.Dim.Render(hash), styles.Header.Render(refs), c.Subject)
		// ponytail: truncate to one line per commit so long subjects/refs can't
		// wrap and push the tree past its box (which scrolls other panes off-screen).
		b.WriteString(ansi.Truncate(line, w, "…") + "\n")
	}
	return b.String()
}
