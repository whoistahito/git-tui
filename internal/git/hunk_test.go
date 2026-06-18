package git

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitHunks(t *testing.T) {
	diff := `diff --git a/f.txt b/f.txt
index 111..222 100644
--- a/f.txt
+++ b/f.txt
@@ -1,2 +1,3 @@
 a
+b
 c
@@ -10,2 +11,3 @@
 x
+y
 z
`
	header, hunks := SplitHunks(diff)
	if !strings.Contains(header, "diff --git") {
		t.Fatalf("header missing: %q", header)
	}
	if len(hunks) != 2 {
		t.Fatalf("want 2 hunks, got %d", len(hunks))
	}
	if !strings.HasPrefix(hunks[0], "@@ -1,2 +1,3 @@") {
		t.Fatalf("hunk0 wrong: %q", hunks[0])
	}
}

func TestStageHunkApplies(t *testing.T) {
	r := tempRepo(t)
	ctx := context.Background()
	os.WriteFile(filepath.Join(r.Dir, "a.txt"), []byte("one\ntwo\n"), 0o644)
	d, _ := r.Diff(ctx, "a.txt", false)
	hdr, hunks := SplitHunks(d)
	if len(hunks) == 0 {
		t.Fatal("no hunks")
	}
	if err := r.StageHunk(ctx, hdr, hunks[0], false); err != nil {
		t.Fatalf("stage hunk: %v", err)
	}
	st, _ := r.Status(ctx)
	if len(st) == 0 || !st[0].Staged {
		t.Fatalf("expected staged change, got %+v", st)
	}
}
