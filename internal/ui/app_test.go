package ui

import (
	"testing"

	"github.com/tahaamirhosseini/git-tui/internal/git"
)

func TestAppHandlesStatusMsg(t *testing.T) {
	m := NewApp(nil) // nil repo ok; we inject the msg directly
	updated, _ := m.Update(statusMsg{changes: []git.FileChange{{Path: "x", Staged: true, Index: 'M'}}})
	app := updated.(App)
	if len(app.status.staged) != 1 {
		t.Fatalf("expected status applied, got %+v", app.status.staged)
	}
}

func TestAppHandlesLogMsg(t *testing.T) {
	m := NewApp(nil)
	updated, _ := m.Update(logMsg{commits: []git.Commit{{Hash: "abc", Subject: "hi"}}})
	app := updated.(App)
	if !app.tree.hasSelection() || app.tree.selected().Hash != "abc" {
		t.Fatalf("expected log applied, got %+v", app.tree.rows)
	}
}

func TestAppDoneMsgClearsError(t *testing.T) {
	m := NewApp(nil)
	m.errMsg = "boom"
	updated, _ := m.Update(doneMsg{})
	app := updated.(App)
	if app.errMsg != "" {
		t.Fatalf("doneMsg should clear error, got %q", app.errMsg)
	}
}
