package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// selfExeOnce builds the real git-tui binary once so the rebase tests can point
// git's GIT_SEQUENCE_EDITOR/GIT_EDITOR at it. Without this, os.Executable()
// resolves to the test binary, which git would re-invoke as its editor — that
// re-runs the whole test suite recursively and deadlocks.
var (
	selfExeOnce sync.Once
	selfExePath string
	selfExeErr  error
)

func buildSelfExe(t *testing.T) string {
	t.Helper()
	selfExeOnce.Do(func() {
		dir, err := os.MkdirTemp("", "gittui-bin-*")
		if err != nil {
			selfExeErr = err
			return
		}
		out := filepath.Join(dir, "git-tui")
		cmd := exec.Command("go", "build", "-o", out, "github.com/tahaamirhosseini/git-tui/cmd/git-tui")
		if b, err := cmd.CombinedOutput(); err != nil {
			selfExeErr = err
			t.Logf("go build git-tui: %s", b)
			return
		}
		selfExePath = out
	})
	if selfExeErr != nil {
		t.Fatalf("build git-tui: %v", selfExeErr)
	}
	return selfExePath
}

func TestBuildTodo(t *testing.T) {
	actions := []RebaseAction{
		{Hash: "aaaaaaa", Op: "pick", Subject: "base"},
		{Hash: "bbbbbbb", Op: "squash", Subject: "more"},
		{Hash: "ccccccc", Op: "reword", Subject: "fix"},
		{Hash: "ddddddd", Op: "drop", Subject: "junk"},
	}
	todo := BuildTodo(actions)
	lines := strings.Split(strings.TrimSpace(todo), "\n")
	if lines[0] != "pick aaaaaaa base" {
		t.Errorf("line0: %q", lines[0])
	}
	if lines[1] != "squash bbbbbbb more" {
		t.Errorf("line1: %q", lines[1])
	}
	if lines[3] != "drop ddddddd junk" {
		t.Errorf("line3: %q", lines[3])
	}
}

func TestInteractiveRebaseSquash(t *testing.T) {
	r := tempRepo(t) // has 1 commit "init"
	r.SelfExe = buildSelfExe(t)
	ctx := context.Background()
	os.WriteFile(filepath.Join(r.Dir, "a.txt"), []byte("one\ntwo\n"), 0o644)
	r.Stage(ctx, "a.txt")
	r.Commit(ctx, "second", false)
	os.WriteFile(filepath.Join(r.Dir, "a.txt"), []byte("one\ntwo\nthree\n"), 0o644)
	r.Stage(ctx, "a.txt")
	r.Commit(ctx, "third", false)

	log, _ := r.Log(ctx, 10)
	if len(log) != 3 {
		t.Fatalf("expected 3 commits, got %d", len(log))
	}
	second := log[1].Hash
	third := log[0].Hash
	actions := []RebaseAction{
		{Hash: second[:7], Op: "pick", Subject: "second"},
		{Hash: third[:7], Op: "squash", Subject: "third"},
	}
	if err := r.InteractiveRebase(ctx, second+"^", actions); err != nil {
		t.Fatalf("rebase: %v", err)
	}
	log, _ = r.Log(ctx, 10)
	if len(log) != 2 {
		t.Fatalf("after squash expected 2 commits, got %d", len(log))
	}
}

func TestInteractiveRebaseReword(t *testing.T) {
	r := tempRepo(t)
	r.SelfExe = buildSelfExe(t)
	ctx := context.Background()
	os.WriteFile(filepath.Join(r.Dir, "a.txt"), []byte("one\ntwo\n"), 0o644)
	r.Stage(ctx, "a.txt")
	r.Commit(ctx, "old subject", false)

	log, _ := r.Log(ctx, 10)
	top := log[0].Hash
	actions := []RebaseAction{
		{Hash: top[:7], Op: "reword", Subject: "old subject", NewMsg: "shiny new subject"},
	}
	if err := r.InteractiveRebase(ctx, top+"^", actions); err != nil {
		t.Fatalf("rebase: %v", err)
	}
	log, _ = r.Log(ctx, 10)
	if log[0].Subject != "shiny new subject" {
		t.Fatalf("reword failed, subject=%q", log[0].Subject)
	}
}
