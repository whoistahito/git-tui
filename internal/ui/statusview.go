package ui

import (
	"fmt"
	"strings"

	"github.com/tahaamirhosseini/git-tui/internal/git"
	"github.com/tahaamirhosseini/git-tui/internal/ui/styles"
)

// svRow is one rendered line in the status pane: either a section header or a
// file entry.
type svRow struct {
	header bool
	staged bool // which section this row belongs to
	file   git.FileChange
}

type statusView struct {
	staged           []git.FileChange
	unstaged         []git.FileChange
	stagedExpanded   bool
	unstagedExpanded bool
	selected         map[string]bool // staged paths checked for commit
	cursor           int             // index into visibleRows()

	// cursorPath/cursorStaged exist for the direct API used in tests.
	cursorPath   string
	cursorStaged bool
}

func newStatusView() *statusView {
	return &statusView{
		stagedExpanded:   true,
		unstagedExpanded: false,
		selected:         map[string]bool{},
	}
}

func (s *statusView) setChanges(all []git.FileChange) {
	s.staged, s.unstaged = nil, nil
	next := map[string]bool{}
	for _, c := range all {
		if c.Staged {
			s.staged = append(s.staged, c)
			// default new staged files to selected; preserve prior choice.
			if v, ok := s.selected[c.Path]; ok {
				next[c.Path] = v
			} else {
				next[c.Path] = true
			}
		}
		if c.Unstaged {
			s.unstaged = append(s.unstaged, c)
		}
	}
	s.selected = next
	if rows := s.visibleRows(); s.cursor >= len(rows) {
		s.cursor = len(rows) - 1
	}
	if s.cursor < 0 {
		s.cursor = 0
	}
}

func (s *statusView) visibleRows() []svRow {
	var rows []svRow
	rows = append(rows, svRow{header: true, staged: true})
	if s.stagedExpanded {
		for _, f := range s.staged {
			rows = append(rows, svRow{staged: true, file: f})
		}
	}
	rows = append(rows, svRow{header: true, staged: false})
	if s.unstagedExpanded {
		for _, f := range s.unstaged {
			rows = append(rows, svRow{staged: false, file: f})
		}
	}
	return rows
}

func (s *statusView) current() (svRow, bool) {
	rows := s.visibleRows()
	if s.cursor < 0 || s.cursor >= len(rows) {
		return svRow{}, false
	}
	return rows[s.cursor], true
}

func (s *statusView) moveUp() {
	if s.cursor > 0 {
		s.cursor--
	}
	s.syncCursorPath()
}

func (s *statusView) moveDown() {
	if s.cursor < len(s.visibleRows())-1 {
		s.cursor++
	}
	s.syncCursorPath()
}

func (s *statusView) syncCursorPath() {
	if r, ok := s.current(); ok && !r.header {
		s.cursorPath, s.cursorStaged = r.file.Path, r.staged
	} else {
		s.cursorPath = ""
	}
}

// currentFile returns the file under the cursor (if any), and whether it is in
// the staged section.
func (s *statusView) currentFile() (git.FileChange, bool, bool) {
	if r, ok := s.current(); ok && !r.header {
		return r.file, r.staged, true
	}
	return git.FileChange{}, false, false
}

// onHeader reports whether the cursor sits on a section header, and which one.
func (s *statusView) onHeader() (staged bool, ok bool) {
	if r, ok := s.current(); ok && r.header {
		return r.staged, true
	}
	return false, false
}

func (s *statusView) toggleCollapse() {
	if staged, ok := s.onHeader(); ok {
		if staged {
			s.stagedExpanded = !s.stagedExpanded
		} else {
			s.unstagedExpanded = !s.unstagedExpanded
		}
		if rows := s.visibleRows(); s.cursor >= len(rows) {
			s.cursor = len(rows) - 1
		}
	}
}

// focusStagedFile positions the cursor on the named staged file (used in tests).
func (s *statusView) focusStagedFile(path string) {
	if !s.stagedExpanded {
		s.stagedExpanded = true
	}
	for i, r := range s.visibleRows() {
		if !r.header && r.staged && r.file.Path == path {
			s.cursor = i
			s.cursorPath, s.cursorStaged = path, true
			return
		}
	}
}

func (s *statusView) toggleSelect() {
	if f, staged, ok := s.currentFile(); ok && staged {
		s.selected[f.Path] = !s.selected[f.Path]
		return
	}
	// fall back to the directly-set cursor path (test helper path)
	if s.cursorStaged && s.cursorPath != "" {
		s.selected[s.cursorPath] = !s.selected[s.cursorPath]
	}
}

func (s *statusView) isSelected(path string) bool { return s.selected[path] }

func (s *statusView) selectedPaths() []string {
	var out []string
	for _, c := range s.staged {
		if s.selected[c.Path] {
			out = append(out, c.Path)
		}
	}
	return out
}

func fileLabel(f git.FileChange) string {
	code := string(f.Index) + string(f.Worktree)
	name := f.Path
	if f.OrigPath != "" {
		name = f.OrigPath + " → " + f.Path
	}
	return fmt.Sprintf("%s %s", code, name)
}

func (s *statusView) view(w, h int, focused bool) string {
	rows := s.visibleRows()
	var b strings.Builder
	for i, r := range rows {
		if i >= h {
			break
		}
		var line string
		switch {
		case r.header && r.staged:
			arrow := "▾"
			if !s.stagedExpanded {
				arrow = "▸"
			}
			line = styles.Staged.Render(fmt.Sprintf("%s Staged (%d)", arrow, len(s.staged)))
		case r.header && !r.staged:
			arrow := "▾"
			if !s.unstagedExpanded {
				arrow = "▸"
			}
			line = styles.Unstaged.Render(fmt.Sprintf("%s Unstaged (%d)", arrow, len(s.unstaged)))
		default:
			check := "[ ]"
			if r.staged {
				if s.selected[r.file.Path] {
					check = "[x]"
				}
				line = "   " + check + " " + fileLabel(r.file)
			} else {
				line = "    " + fileLabel(r.file)
			}
			if r.file.Conflict {
				line = styles.Conflict.Render(line)
			}
		}
		if focused && i == s.cursor {
			line = styles.Selected.Render("› " + stripLead(line))
		} else {
			line = "  " + line
		}
		b.WriteString(line + "\n")
	}
	return b.String()
}

// stripLead removes a leading indent so the selection marker aligns.
func stripLead(s string) string { return strings.TrimLeft(s, " ") }
