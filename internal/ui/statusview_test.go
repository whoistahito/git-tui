package ui

import (
	"testing"

	"github.com/tahaamirhosseini/git-tui/internal/git"
)

func TestStatusViewToggleSelect(t *testing.T) {
	sv := newStatusView()
	sv.setChanges([]git.FileChange{
		{Path: "u.txt", Unstaged: true, Worktree: 'M'},
		{Path: "s.txt", Staged: true, Index: 'M'},
	})
	if !sv.stagedExpanded || sv.unstagedExpanded {
		t.Fatalf("expected staged expanded, unstaged collapsed")
	}
	sv.focusStagedFile("s.txt")
	sv.toggleSelect()
	if sv.isSelected("s.txt") {
		t.Fatalf("s.txt was selected by default; toggle should have deselected it")
	}
	sv.toggleSelect()
	if !sv.isSelected("s.txt") {
		t.Fatalf("s.txt should be selected again after second toggle")
	}
}

func TestSelectedPathsDefaultsAllStaged(t *testing.T) {
	sv := newStatusView()
	sv.setChanges([]git.FileChange{
		{Path: "s1.txt", Staged: true, Index: 'A'},
		{Path: "s2.txt", Staged: true, Index: 'M'},
	})
	got := sv.selectedPaths()
	if len(got) != 2 {
		t.Fatalf("new staged files should default to selected, got %v", got)
	}
}

func TestStatusViewCollapseToggle(t *testing.T) {
	sv := newStatusView()
	sv.setChanges([]git.FileChange{
		{Path: "u.txt", Unstaged: true, Worktree: 'M'},
	})
	// cursor starts on the staged header; toggle collapses staged section.
	sv.toggleCollapse()
	if sv.stagedExpanded {
		t.Fatalf("staged section should be collapsed after toggle")
	}
}
