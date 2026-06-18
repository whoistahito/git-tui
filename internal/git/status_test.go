package git

import "testing"

func TestParseStatusV2(t *testing.T) {
	fixture := "1 .M N... 100644 100644 100644 aaa bbb internal/ui/app.go\x00" +
		"1 M. N... 100644 100644 100644 ccc ddd README.md\x00" +
		"? notes.txt\x00" +
		"u UU N... 100644 100644 100644 100644 eee fff ggg conflict.go\x00"
	got, err := parseStatus(fixture)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(got) != 4 {
		t.Fatalf("want 4 changes, got %d: %+v", len(got), got)
	}
	if got[0].Path != "internal/ui/app.go" || got[0].Worktree != 'M' || got[0].Staged {
		t.Errorf("rec0 wrong: %+v", got[0])
	}
	if got[1].Path != "README.md" || got[1].Index != 'M' || !got[1].Staged {
		t.Errorf("rec1 wrong: %+v", got[1])
	}
	if got[2].Path != "notes.txt" || !got[2].Untracked {
		t.Errorf("rec2 wrong: %+v", got[2])
	}
	if got[3].Path != "conflict.go" || !got[3].Conflict {
		t.Errorf("rec3 wrong: %+v", got[3])
	}
}

func TestParseStatusRename(t *testing.T) {
	fixture := "2 R. N... 100644 100644 100644 aaa bbb R100 new.go\x00old.go\x00"
	got, err := parseStatus(fixture)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(got) != 1 || got[0].Path != "new.go" || got[0].OrigPath != "old.go" || !got[0].Staged {
		t.Fatalf("rename wrong: %+v", got)
	}
}
