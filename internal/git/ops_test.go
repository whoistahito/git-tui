package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// tempRepo creates an initialized repo with one committed file.
func tempRepo(t *testing.T) *Repo {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"config", "user.email", "t@t.t"},
		{"config", "user.name", "t"},
	} {
		c := exec.Command("git", args...)
		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("setup %v: %v: %s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(dir)
	ctx := context.Background()
	if _, err := r.run(ctx, "add", "a.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.run(ctx, "commit", "-qm", "init"); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestStageUnstage(t *testing.T) {
	r := tempRepo(t)
	ctx := context.Background()
	os.WriteFile(filepath.Join(r.Dir, "a.txt"), []byte("one\ntwo\n"), 0o644)

	if err := r.Stage(ctx, "a.txt"); err != nil {
		t.Fatal(err)
	}
	st, _ := r.Status(ctx)
	if len(st) != 1 || !st[0].Staged {
		t.Fatalf("expected staged a.txt, got %+v", st)
	}
	if err := r.Unstage(ctx, "a.txt"); err != nil {
		t.Fatal(err)
	}
	st, _ = r.Status(ctx)
	if len(st) != 1 || st[0].Staged {
		t.Fatalf("expected unstaged a.txt, got %+v", st)
	}
}

func TestCommitOnlyPaths(t *testing.T) {
	r := tempRepo(t)
	ctx := context.Background()
	os.WriteFile(filepath.Join(r.Dir, "a.txt"), []byte("one\nx\n"), 0o644)
	os.WriteFile(filepath.Join(r.Dir, "b.txt"), []byte("bee\n"), 0o644)
	r.Stage(ctx, "a.txt")
	r.Stage(ctx, "b.txt")
	if err := r.Commit(ctx, "msg", false, "a.txt"); err != nil {
		t.Fatal(err)
	}
	st, _ := r.Status(ctx)
	if len(st) != 1 || st[0].Path != "b.txt" || !st[0].Staged {
		t.Fatalf("b.txt should remain staged, got %+v", st)
	}
}

func TestRevert(t *testing.T) {
	r := tempRepo(t)
	ctx := context.Background()
	os.WriteFile(filepath.Join(r.Dir, "a.txt"), []byte("one\ntwo\n"), 0o644)
	r.Stage(ctx, "a.txt")
	r.Commit(ctx, "add two", false)
	head, _ := r.run(ctx, "rev-parse", "HEAD")
	if err := r.Revert(ctx, strings.TrimSpace(head)); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(r.Dir, "a.txt"))
	if string(data) != "one\n" {
		t.Fatalf("revert did not restore file: %q", data)
	}
}

func TestResetHardToHead(t *testing.T) {
	r := tempRepo(t)
	ctx := context.Background()
	head, _ := r.run(ctx, "rev-parse", "HEAD")
	if err := r.Reset(ctx, "hard", strings.TrimSpace(head)); err != nil {
		t.Fatal(err)
	}
}
