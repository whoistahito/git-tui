package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	"github.com/tahaamirhosseini/git-tui/internal/ui/styles"
)

type diffView struct {
	vp    viewport.Model
	ready bool
}

func newDiffView() *diffView { return &diffView{vp: viewport.New(80, 20)} }

func (d *diffView) setContent(s string) {
	d.vp.SetContent(colorizeDiff(s))
	d.vp.GotoTop()
}

func (d *diffView) view(w, h int) string {
	if w < 1 || h < 1 {
		return ""
	}
	d.vp.Width, d.vp.Height = w, h
	return d.vp.View()
}

// scroll forwards a key to the viewport (j/k/pgup/pgdn) when the diff is focused.
func (d *diffView) lineDown() { d.vp.ScrollDown(1) }
func (d *diffView) lineUp()   { d.vp.ScrollUp(1) }

func colorizeDiff(s string) string {
	var b strings.Builder
	for _, line := range strings.Split(s, "\n") {
		switch {
		case strings.HasPrefix(line, "+++") || strings.HasPrefix(line, "---"):
			b.WriteString(styles.Dim.Render(line))
		case strings.HasPrefix(line, "@@"):
			b.WriteString(styles.DiffHunk.Render(line))
		case strings.HasPrefix(line, "+"):
			b.WriteString(styles.DiffAdd.Render(line))
		case strings.HasPrefix(line, "-"):
			b.WriteString(styles.DiffDel.Render(line))
		default:
			b.WriteString(line)
		}
		b.WriteString("\n")
	}
	return b.String()
}
