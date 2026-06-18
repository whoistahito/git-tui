package ui

import (
	"testing"

	"github.com/tahaamirhosseini/git-tui/internal/git"
)

func TestTreeViewSelection(t *testing.T) {
	tv := newTreeView()
	tv.setCommits([]git.Commit{
		{Hash: "aaa", Subject: "first"},
		{Hash: "bbb", Subject: "second"},
	})
	if tv.selected().Hash != "aaa" {
		t.Fatalf("default selection should be top commit")
	}
	tv.moveDown()
	if tv.selected().Hash != "bbb" {
		t.Fatalf("after moveDown should select bbb")
	}
	tv.moveUp()
	if tv.selected().Hash != "aaa" {
		t.Fatalf("after moveUp should select aaa")
	}
}
