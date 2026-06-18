# git-tui MVP Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the MVP of a JetBrains-inspired terminal Git UI: a status/commit pane (staged expanded, unstaged collapsed, checkbox commit-selection) beside a commit tree with history editing (reword/squash/fixup/drop/reorder/revert/undo/reset) and branch+remote ops.

**Architecture:** Go + Bubble Tea (Elm-style Model/Update/View). A `internal/git` package shells out to the real `git` binary and parses typed structs; `internal/ui` holds Bubble Tea models. Git calls run as async `tea.Cmd`s; mutating ops trigger a refresh. Interactive rebase is driven by re-invoking the binary as `GIT_SEQUENCE_EDITOR`/`GIT_EDITOR`.

**Tech Stack:** Go 1.22+, github.com/charmbracelet/{bubbletea,lipgloss,bubbles}.

---

## Milestones (sequence, no time estimates)

- **M0** — Toolchain + project scaffold
- **M1** — git runner + status parser
- **M2** — log + refs parsers + graph lanes
- **M3** — diff retrieval + hunk staging
- **M4** — UI shell: layout, focus, keymap, status view
- **M5** — diff preview + commit box (commit checked files, amend)
- **M6** — tree view + commit detail + commit diff
- **M7** — simple history ops: revert, undo, reset
- **M8** — interactive rebase: reword/squash/fixup/drop/reorder (self-as-editor)
- **M9** — branch + remote ops
- **M10** — help overlay, refresh wiring, error surfacing, polish

---

## M0 — Toolchain + Scaffold

### Task 0.1: Install Go & init module

- [ ] **Step 1: Install Go**

Run: `brew install go && go version`
Expected: prints `go version go1.2x ...`

- [ ] **Step 2: Init module**

Run from `git-tui/`:
```bash
go mod init github.com/tahaamirhosseini/git-tui
go get github.com/charmbracelet/bubbletea@latest
go get github.com/charmbracelet/lipgloss@latest
go get github.com/charmbracelet/bubbles@latest
```
Expected: `go.mod` + `go.sum` created with the three deps.

- [ ] **Step 3: Minimal entrypoint**

Create `cmd/git-tui/main.go`:
```go
package main

import (
	"fmt"
	"os"
)

func main() {
	// Hidden helper subcommands used as git's editor during rebase.
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "__rebase-todo", "__commit-msg":
			if err := runEditorHelper(os.Args[1], os.Args[2]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		}
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	fmt.Println("git-tui: scaffold ok")
	return nil
}

// runEditorHelper is implemented in M8; stub for now.
func runEditorHelper(kind, path string) error { return nil }
```

- [ ] **Step 4: Build & run**

Run: `go build ./... && go run ./cmd/git-tui`
Expected: prints `git-tui: scaffold ok`

- [ ] **Step 5: Commit**

```bash
git add -A && git commit -m "chore: scaffold Go module and entrypoint"
```

---

## M1 — git runner + status parser

### Task 1.1: Command runner

**Files:** Create `internal/git/runner.go`, `internal/git/runner_test.go`

- [ ] **Step 1: Failing test**

`internal/git/runner_test.go`:
```go
package git

import (
	"context"
	"testing"
)

func TestRunCapturesStdout(t *testing.T) {
	r := New(".")
	out, err := r.run(context.Background(), "version")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) == 0 || out[:11] != "git version" {
		t.Fatalf("expected git version output, got %q", out)
	}
}
```

- [ ] **Step 2: Run, expect fail**

Run: `go test ./internal/git/ -run TestRunCapturesStdout`
Expected: FAIL (undefined: New)

- [ ] **Step 3: Implement runner**

`internal/git/runner.go`:
```go
package git

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
)

// Repo runs git commands inside a working directory.
type Repo struct {
	Dir string
	Env []string // extra env appended to os.Environ() by callers that need it
}

func New(dir string) *Repo { return &Repo{Dir: dir} }

// run executes `git <args...>` and returns stdout. stderr is included in errors.
func (r *Repo) run(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = r.Dir
	if r.Env != nil {
		cmd.Env = r.Env
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return stdout.String(), fmt.Errorf("git %v: %w: %s", args, err, stderr.String())
	}
	return stdout.String(), nil
}
```

- [ ] **Step 4: Run, expect pass**

Run: `go test ./internal/git/ -run TestRunCapturesStdout`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add -A && git commit -m "feat(git): add command runner"
```

### Task 1.2: Status parser (`--porcelain=v2 -z`)

**Files:** Create `internal/git/status.go`, `internal/git/status_test.go`

- [ ] **Step 1: Failing test with fixture**

`internal/git/status_test.go`:
```go
package git

import "testing"

// porcelain=v2 -z fields are NUL-separated; renames use a second NUL for the
// original path. We test the common 1 (ordinary) and 2 (rename) record types
// plus untracked (?) and unmerged (u).
func TestParseStatusV2(t *testing.T) {
	// Records separated by NUL. Fields within a record separated by space.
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
	// rename record: "2 <XY> <sub> <mH> <mI> <mW> <hH> <hI> <score> <path>\x00<orig>\x00"
	fixture := "2 R. N... 100644 100644 100644 aaa bbb R100 new.go\x00old.go\x00"
	got, err := parseStatus(fixture)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(got) != 1 || got[0].Path != "new.go" || got[0].OrigPath != "old.go" || !got[0].Staged {
		t.Fatalf("rename wrong: %+v", got)
	}
}
```

- [ ] **Step 2: Run, expect fail**

Run: `go test ./internal/git/ -run TestParseStatus`
Expected: FAIL (undefined: parseStatus)

- [ ] **Step 3: Implement parser + types + Status()**

`internal/git/status.go`:
```go
package git

import (
	"context"
	"fmt"
	"strings"
)

// FileChange is one entry from `git status`.
type FileChange struct {
	Path      string
	OrigPath  string // set for renames
	Index     byte   // staged-side status code (X)
	Worktree  byte   // worktree-side status code (Y)
	Staged    bool   // has staged changes (Index != '.')
	Unstaged  bool   // has worktree changes (Worktree != '.')
	Untracked bool
	Conflict  bool
}

// Status returns the parsed working-tree status.
func (r *Repo) Status(ctx context.Context) ([]FileChange, error) {
	out, err := r.run(ctx, "status", "--porcelain=v2", "-z")
	if err != nil {
		return nil, err
	}
	return parseStatus(out)
}

func parseStatus(out string) ([]FileChange, error) {
	var changes []FileChange
	tokens := strings.Split(out, "\x00")
	for i := 0; i < len(tokens); i++ {
		rec := tokens[i]
		if rec == "" {
			continue
		}
		switch rec[0] {
		case '1': // ordinary change
			f := strings.Fields(rec)
			if len(f) < 9 {
				return nil, fmt.Errorf("bad ordinary record: %q", rec)
			}
			xy := f[1]
			changes = append(changes, mkChange(xy, strings.Join(f[8:], " "), ""))
		case '2': // rename/copy: path is field[8], orig is the NEXT NUL token
			f := strings.Fields(rec)
			if len(f) < 9 {
				return nil, fmt.Errorf("bad rename record: %q", rec)
			}
			xy := f[1]
			path := strings.Join(f[8:], " ")
			orig := ""
			if i+1 < len(tokens) {
				orig = tokens[i+1]
				i++
			}
			changes = append(changes, mkChange(xy, path, orig))
		case 'u': // unmerged (conflict)
			f := strings.Fields(rec)
			if len(f) < 11 {
				return nil, fmt.Errorf("bad unmerged record: %q", rec)
			}
			c := mkChange(f[1], strings.Join(f[10:], " "), "")
			c.Conflict = true
			changes = append(changes, c)
		case '?': // untracked
			path := strings.TrimSpace(rec[1:])
			changes = append(changes, FileChange{Path: path, Untracked: true, Unstaged: true, Index: '.', Worktree: '?'})
		case '!': // ignored — skip
		}
	}
	return changes, nil
}

func mkChange(xy, path, orig string) FileChange {
	x, y := byte('.'), byte('.')
	if len(xy) >= 1 {
		x = xy[0]
	}
	if len(xy) >= 2 {
		y = xy[1]
	}
	return FileChange{
		Path:     path,
		OrigPath: orig,
		Index:    x,
		Worktree: y,
		Staged:   x != '.',
		Unstaged: y != '.',
	}
}
```

- [ ] **Step 4: Run, expect pass**

Run: `go test ./internal/git/ -run TestParseStatus`
Expected: PASS (both)

- [ ] **Step 5: Commit**

```bash
git add -A && git commit -m "feat(git): parse porcelain=v2 status"
```

### Task 1.3: Stage / unstage / discard by path

**Files:** Modify `internal/git/ops.go` (create), add integration test `internal/git/ops_test.go`

- [ ] **Step 1: Failing integration test (real git in temp repo)**

`internal/git/ops_test.go`:
```go
package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// tempRepo creates an initialized repo with one committed file.
func tempRepo(t *testing.T) *Repo {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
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
```

- [ ] **Step 2: Run, expect fail**

Run: `go test ./internal/git/ -run TestStageUnstage`
Expected: FAIL (undefined: Stage)

- [ ] **Step 3: Implement ops**

`internal/git/ops.go`:
```go
package git

import "context"

func (r *Repo) Stage(ctx context.Context, paths ...string) error {
	args := append([]string{"add", "--"}, paths...)
	_, err := r.run(ctx, args...)
	return err
}

func (r *Repo) Unstage(ctx context.Context, paths ...string) error {
	args := append([]string{"reset", "-q", "HEAD", "--"}, paths...)
	_, err := r.run(ctx, args...)
	return err
}

// Discard reverts worktree changes for tracked files (does not delete untracked).
func (r *Repo) Discard(ctx context.Context, paths ...string) error {
	args := append([]string{"checkout", "--"}, paths...)
	_, err := r.run(ctx, args...)
	return err
}
```

- [ ] **Step 4: Run, expect pass**

Run: `go test ./internal/git/ -run TestStageUnstage`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add -A && git commit -m "feat(git): stage/unstage/discard by path"
```

---

## M2 — log + refs + graph

### Task 2.1: Commit log parser

**Files:** Create `internal/git/log.go`, `internal/git/log_test.go`

- [ ] **Step 1: Failing test**

`internal/git/log_test.go`:
```go
package git

import "testing"

// We format with: --format=%x1f-separated fields, %x1e record terminator.
// Fields: hash, parents(space sep), authorName, authorEmail, unixTime, refs, subject
func TestParseLog(t *testing.T) {
	const US = "\x1f"
	const RS = "\x1e"
	fixture := "a1b2c3" + US + "d4e5f6" + US + "Taha" + US + "t@t.t" + US + "1700000000" + US + "HEAD -> main, origin/main" + US + "Fix focus" + RS +
		"d4e5f6" + US + "" + US + "Taha" + US + "t@t.t" + US + "1699990000" + US + "" + US + "Initial commit" + RS
	got, err := parseLog(fixture)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 commits, got %d", len(got))
	}
	if got[0].Hash != "a1b2c3" || got[0].Subject != "Fix focus" || got[0].AuthorName != "Taha" {
		t.Errorf("c0 wrong: %+v", got[0])
	}
	if len(got[0].Parents) != 1 || got[0].Parents[0] != "d4e5f6" {
		t.Errorf("c0 parents wrong: %+v", got[0].Parents)
	}
	if len(got[0].Refs) != 2 || got[0].Refs[0] != "HEAD -> main" {
		t.Errorf("c0 refs wrong: %+v", got[0].Refs)
	}
	if len(got[1].Parents) != 0 {
		t.Errorf("c1 should be root: %+v", got[1].Parents)
	}
}
```

- [ ] **Step 2: Run, expect fail**

Run: `go test ./internal/git/ -run TestParseLog`
Expected: FAIL (undefined: parseLog)

- [ ] **Step 3: Implement**

`internal/git/log.go`:
```go
package git

import (
	"context"
	"strconv"
	"strings"
	"time"
)

type Commit struct {
	Hash        string
	Parents     []string
	AuthorName  string
	AuthorEmail string
	When        time.Time
	Refs        []string
	Subject     string
}

const logFormat = "%H%x1f%P%x1f%an%x1f%ae%x1f%at%x1f%D%x1f%s%x1e"

func (r *Repo) Log(ctx context.Context, max int) ([]Commit, error) {
	out, err := r.run(ctx, "log", "--format="+logFormat, "-n", strconv.Itoa(max))
	if err != nil {
		return nil, err
	}
	return parseLog(out)
}

func parseLog(out string) ([]Commit, error) {
	var commits []Commit
	for _, rec := range strings.Split(out, "\x1e") {
		rec = strings.Trim(rec, "\n")
		if rec == "" {
			continue
		}
		f := strings.Split(rec, "\x1f")
		if len(f) < 7 {
			continue
		}
		var parents []string
		if strings.TrimSpace(f[1]) != "" {
			parents = strings.Fields(f[1])
		}
		var refs []string
		if strings.TrimSpace(f[5]) != "" {
			for _, ref := range strings.Split(f[5], ",") {
				refs = append(refs, strings.TrimSpace(ref))
			}
		}
		sec, _ := strconv.ParseInt(f[4], 10, 64)
		commits = append(commits, Commit{
			Hash:        f[0],
			Parents:     parents,
			AuthorName:  f[2],
			AuthorEmail: f[3],
			When:        time.Unix(sec, 0),
			Refs:        refs,
			Subject:     f[6],
		})
	}
	return commits, nil
}
```

- [ ] **Step 4: Run, expect pass**

Run: `go test ./internal/git/ -run TestParseLog`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add -A && git commit -m "feat(git): parse commit log"
```

### Task 2.2: Refs / HEAD / ahead-behind

**Files:** Create `internal/git/refs.go`, `internal/git/refs_test.go`

- [ ] **Step 1: Failing integration test**

`internal/git/refs_test.go`:
```go
package git

import (
	"context"
	"testing"
)

func TestCurrentBranch(t *testing.T) {
	r := tempRepo(t)
	br, err := r.CurrentBranch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if br != "main" && br != "master" {
		t.Fatalf("unexpected branch %q", br)
	}
}

func TestBranches(t *testing.T) {
	r := tempRepo(t)
	ctx := context.Background()
	r.run(ctx, "branch", "feature")
	got, err := r.Branches(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 branches, got %v", got)
	}
}
```

- [ ] **Step 2: Run, expect fail**

Run: `go test ./internal/git/ -run 'TestCurrentBranch|TestBranches'`
Expected: FAIL (undefined: CurrentBranch)

- [ ] **Step 3: Implement**

`internal/git/refs.go`:
```go
package git

import (
	"context"
	"sort"
	"strings"
)

func (r *Repo) CurrentBranch(ctx context.Context) (string, error) {
	out, err := r.run(ctx, "rev-parse", "--abbrev-ref", "HEAD")
	return strings.TrimSpace(out), err
}

// Branches returns local branch names, sorted.
func (r *Repo) Branches(ctx context.Context) ([]string, error) {
	out, err := r.run(ctx, "for-each-ref", "--format=%(refname:short)", "refs/heads/")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			names = append(names, l)
		}
	}
	sort.Strings(names)
	return names, nil
}

// AheadBehind returns commits ahead/behind the upstream, or (0,0) if no upstream.
func (r *Repo) AheadBehind(ctx context.Context) (ahead, behind int, _ error) {
	out, err := r.run(ctx, "rev-list", "--left-right", "--count", "@{upstream}...HEAD")
	if err != nil {
		return 0, 0, nil // no upstream configured — not an error for the UI
	}
	f := strings.Fields(out)
	if len(f) == 2 {
		behind = atoi(f[0])
		ahead = atoi(f[1])
	}
	return ahead, behind, nil
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}
```

- [ ] **Step 4: Run, expect pass**

Run: `go test ./internal/git/ -run 'TestCurrentBranch|TestBranches'`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add -A && git commit -m "feat(git): current branch, branch list, ahead/behind"
```

### Task 2.3: Graph lane assignment

**Files:** Create `internal/git/graph.go`, `internal/git/graph_test.go`

- [ ] **Step 1: Failing test (linear + one merge)**

`internal/git/graph_test.go`:
```go
package git

import "testing"

func TestGraphLinear(t *testing.T) {
	commits := []Commit{
		{Hash: "c", Parents: []string{"b"}},
		{Hash: "b", Parents: []string{"a"}},
		{Hash: "a", Parents: nil},
	}
	rows := AssignLanes(commits)
	for i, row := range rows {
		if row.Lane != 0 {
			t.Errorf("row %d expected lane 0, got %d", i, row.Lane)
		}
	}
}

func TestGraphMerge(t *testing.T) {
	// c merges b (feature) into main; a is root.
	commits := []Commit{
		{Hash: "m", Parents: []string{"a", "b"}}, // merge
		{Hash: "b", Parents: []string{"a"}},      // feature commit
		{Hash: "a", Parents: nil},
	}
	rows := AssignLanes(commits)
	if rows[0].Lane != 0 {
		t.Errorf("merge should be lane 0, got %d", rows[0].Lane)
	}
	// b should occupy a separate lane (>0) since it's the second parent branch.
	if rows[1].Lane == 0 {
		t.Errorf("feature commit expected non-zero lane, got %d", rows[1].Lane)
	}
}
```

- [ ] **Step 2: Run, expect fail**

Run: `go test ./internal/git/ -run TestGraph`
Expected: FAIL (undefined: AssignLanes)

- [ ] **Step 3: Implement a simple lane allocator**

`internal/git/graph.go`:
```go
package git

// GraphRow pairs a commit with its rendering lane.
type GraphRow struct {
	Commit Commit
	Lane   int
}

// AssignLanes does a simple top-down lane assignment: each commit takes the
// lane reserved by its first child (or a fresh lane). Additional parents of a
// merge reserve new lanes. Good enough for the MVP's mostly-linear histories.
func AssignLanes(commits []Commit) []GraphRow {
	rows := make([]GraphRow, len(commits))
	// reserved[hash] = lane that the (already-seen) child reserved for this hash
	reserved := map[string]int{}
	used := map[int]bool{}

	freeLane := func() int {
		for l := 0; ; l++ {
			if !used[l] {
				return l
			}
		}
	}

	for i, c := range commits {
		lane, ok := reserved[c.Hash]
		if !ok {
			lane = freeLane()
		}
		used[lane] = true
		delete(reserved, c.Hash)
		rows[i] = GraphRow{Commit: c, Lane: lane}

		// First parent continues this lane; others get fresh lanes.
		for j, p := range c.Parents {
			if _, seen := reserved[p]; seen {
				continue
			}
			if j == 0 {
				reserved[p] = lane
			} else {
				reserved[p] = freeLane()
				used[reserved[p]] = true
			}
		}
		// If nothing continues this lane, free it.
		if !laneStillReserved(reserved, lane) {
			used[lane] = false
		}
	}
	return rows
}

func laneStillReserved(reserved map[string]int, lane int) bool {
	for _, l := range reserved {
		if l == lane {
			return true
		}
	}
	return false
}
```

- [ ] **Step 4: Run, expect pass**

Run: `go test ./internal/git/ -run TestGraph`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add -A && git commit -m "feat(git): simple graph lane assignment"
```

---

## M3 — diff + hunk staging

### Task 3.1: File diff retrieval

**Files:** Modify `internal/git/diff.go` (create), `internal/git/diff_test.go`

- [ ] **Step 1: Failing integration test**

`internal/git/diff_test.go`:
```go
package git

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiffUnstaged(t *testing.T) {
	r := tempRepo(t)
	ctx := context.Background()
	os.WriteFile(filepath.Join(r.Dir, "a.txt"), []byte("one\ntwo\n"), 0o644)
	d, err := r.Diff(ctx, "a.txt", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(d, "+two") {
		t.Fatalf("diff missing addition: %q", d)
	}
}
```

- [ ] **Step 2: Run, expect fail**

Run: `go test ./internal/git/ -run TestDiffUnstaged`
Expected: FAIL (undefined: Diff)

- [ ] **Step 3: Implement Diff + CommitDiff**

`internal/git/diff.go`:
```go
package git

import "context"

// Diff returns the unified diff for a path. staged=true diffs the index vs HEAD,
// staged=false diffs the worktree vs index. Untracked files: caller falls back.
func (r *Repo) Diff(ctx context.Context, path string, staged bool) (string, error) {
	args := []string{"diff"}
	if staged {
		args = append(args, "--cached")
	}
	args = append(args, "--", path)
	return r.run(ctx, args...)
}

// CommitDiff returns the diff a commit introduced (vs its first parent).
func (r *Repo) CommitDiff(ctx context.Context, hash string) (string, error) {
	return r.run(ctx, "show", "--format=medium", hash)
}

// CommitFiles returns the files changed by a commit.
func (r *Repo) CommitFiles(ctx context.Context, hash string) ([]string, error) {
	out, err := r.run(ctx, "show", "--name-only", "--format=", hash)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, l := range splitLines(out) {
		if l != "" {
			files = append(files, l)
		}
	}
	return files, nil
}
```

Add helper in `internal/git/log.go` (or a `util.go`):
```go
func splitLines(s string) []string {
	var out []string
	cur := ""
	for _, c := range s {
		if c == '\n' {
			out = append(out, cur)
			cur = ""
		} else {
			cur += string(c)
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}
```

- [ ] **Step 4: Run, expect pass**

Run: `go test ./internal/git/ -run TestDiffUnstaged`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add -A && git commit -m "feat(git): file diff, commit diff, commit files"
```

### Task 3.2: Hunk staging via `git apply --cached`

**Files:** Modify `internal/git/diff.go`, add `internal/git/hunk.go`, `internal/git/hunk_test.go`

- [ ] **Step 1: Failing test for hunk extraction**

`internal/git/hunk_test.go`:
```go
package git

import (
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
```

- [ ] **Step 2: Run, expect fail**

Run: `go test ./internal/git/ -run TestSplitHunks`
Expected: FAIL (undefined: SplitHunks)

- [ ] **Step 3: Implement SplitHunks + StageHunk**

`internal/git/hunk.go`:
```go
package git

import (
	"context"
	"strings"
)

// SplitHunks separates a unified diff into its file header (everything up to
// the first @@) and the individual @@ hunk blocks.
func SplitHunks(diff string) (header string, hunks []string) {
	lines := strings.SplitAfter(diff, "\n")
	var hdr strings.Builder
	var cur strings.Builder
	inHunk := false
	flush := func() {
		if cur.Len() > 0 {
			hunks = append(hunks, cur.String())
			cur.Reset()
		}
	}
	for _, l := range lines {
		if strings.HasPrefix(l, "@@") {
			flush()
			inHunk = true
		}
		if inHunk {
			cur.WriteString(l)
		} else {
			hdr.WriteString(l)
		}
	}
	flush()
	return hdr.String(), hunks
}

// StageHunk applies a single hunk to the index. reverse=true unstages it.
func (r *Repo) StageHunk(ctx context.Context, header, hunk string, reverse bool) error {
	patch := header + hunk
	if !strings.HasSuffix(patch, "\n") {
		patch += "\n"
	}
	args := []string{"apply", "--cached", "--unidiff-zero"}
	if reverse {
		args = append(args, "--reverse")
	}
	args = append(args, "-")
	return r.runStdin(ctx, patch, args...)
}
```

Add `runStdin` to `internal/git/runner.go`:
```go
func (r *Repo) runStdin(ctx context.Context, stdin string, args ...string) error {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = r.Dir
	if r.Env != nil {
		cmd.Env = r.Env
	}
	cmd.Stdin = strings.NewReader(stdin)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git %v: %w: %s", args, err, stderr.String())
	}
	return nil
}
```
(Add `"strings"` to runner.go imports.)

- [ ] **Step 4: Run, expect pass**

Run: `go test ./internal/git/ -run TestSplitHunks`
Expected: PASS

- [ ] **Step 5: Integration test for StageHunk**

Append to `hunk_test.go`:
```go
import (
	"context"
	"os"
	"path/filepath"
)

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
```
Run: `go test ./internal/git/ -run TestStageHunk`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add -A && git commit -m "feat(git): split and stage individual hunks"
```

---

## M4 — UI shell: layout, focus, keymap, status view

### Task 4.1: Keymap + styles

**Files:** Create `internal/ui/keys/keys.go`, `internal/ui/styles/styles.go`

- [ ] **Step 1: Define keymap (no test — declarative)**

`internal/ui/keys/keys.go`:
```go
package keys

import "github.com/charmbracelet/bubbles/key"

type Map struct {
	Up, Down, Tab, Stage, ToggleSel, Collapse, Commit, Amend,
	Enter, Rebase, Revert, Reset, Refresh, Help, Quit key.Binding
}

func Default() Map {
	return Map{
		Up:        key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:      key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Tab:       key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "switch pane")),
		Stage:     key.NewBinding(key.WithKeys(" "), key.WithHelp("space", "stage/unstage")),
		ToggleSel: key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "toggle commit-select")),
		Collapse:  key.NewBinding(key.WithKeys("z"), key.WithHelp("z", "collapse/expand")),
		Commit:    key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "commit")),
		Amend:     key.NewBinding(key.WithKeys("A"), key.WithHelp("A", "amend")),
		Enter:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "menu")),
		Rebase:    key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "rebase")),
		Revert:    key.NewBinding(key.WithKeys("R"), key.WithHelp("R", "revert")),
		Reset:     key.NewBinding(key.WithKeys("ctrl+r"), key.WithHelp("ctrl+r", "reset")),
		Refresh:   key.NewBinding(key.WithKeys("f5"), key.WithHelp("f5", "refresh")),
		Help:      key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit:      key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}
```

`internal/ui/styles/styles.go`:
```go
package styles

import "github.com/charmbracelet/lipgloss"

var (
	Border      = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("240"))
	FocusBorder = Border.BorderForeground(lipgloss.Color("205"))
	Header      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	Staged      = lipgloss.NewStyle().Foreground(lipgloss.Color("78"))
	Unstaged    = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	Conflict    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	Dim         = lipgloss.NewStyle().Foreground(lipgloss.Color("242"))
	Selected    = lipgloss.NewStyle().Background(lipgloss.Color("236"))
	ErrBar      = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
)
```

- [ ] **Step 2: Build check**

Run: `go build ./...`
Expected: success

- [ ] **Step 3: Commit**

```bash
git add -A && git commit -m "feat(ui): keymap and styles"
```

### Task 4.2: Status view model (sections, collapse, checkbox state)

**Files:** Create `internal/ui/statusview.go`, `internal/ui/statusview_test.go`

- [ ] **Step 1: Failing test for selection model**

`internal/ui/statusview_test.go`:
```go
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
	// staged section expanded by default; unstaged collapsed.
	if !sv.stagedExpanded || sv.unstagedExpanded {
		t.Fatalf("expected staged expanded, unstaged collapsed")
	}
	// move cursor onto the staged file and toggle commit-selection
	sv.focusStagedFile("s.txt")
	sv.toggleSelect()
	if !sv.isSelected("s.txt") {
		t.Fatalf("s.txt should be selected for commit")
	}
	sv.toggleSelect()
	if sv.isSelected("s.txt") {
		t.Fatalf("s.txt should be deselected")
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
```

- [ ] **Step 2: Run, expect fail**

Run: `go test ./internal/ui/ -run TestStatusView`
Expected: FAIL (undefined: newStatusView)

- [ ] **Step 3: Implement statusview model**

`internal/ui/statusview.go`:
```go
package ui

import (
	"github.com/tahaamirhosseini/git-tui/internal/git"
)

type statusView struct {
	staged          []git.FileChange
	unstaged        []git.FileChange
	stagedExpanded  bool
	unstagedExpanded bool
	selected        map[string]bool // staged paths checked for commit
	cursorPath      string
	cursorStaged    bool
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
}

func (s *statusView) focusStagedFile(path string) { s.cursorPath, s.cursorStaged = path, true }
func (s *statusView) toggleSelect() {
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
```

- [ ] **Step 4: Run, expect pass**

Run: `go test ./internal/ui/ -run 'TestStatusView|TestSelectedPaths'`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add -A && git commit -m "feat(ui): status view selection/collapse model"
```

### Task 4.3: Root app model + layout + async refresh

**Files:** Create `internal/ui/app.go`; modify `cmd/git-tui/main.go` `run()`

- [ ] **Step 1: Failing test for refresh message handling**

`internal/ui/app_test.go`:
```go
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
```

- [ ] **Step 2: Run, expect fail**

Run: `go test ./internal/ui/ -run TestAppHandlesStatusMsg`
Expected: FAIL (undefined: NewApp)

- [ ] **Step 3: Implement App with messages + layout**

`internal/ui/app.go` (core skeleton — focus enum, msgs, Update routing, View layout with lipgloss.JoinHorizontal/Vertical; async cmds call repo methods):
```go
package ui

import (
	"context"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/tahaamirhosseini/git-tui/internal/git"
	"github.com/tahaamirhosseini/git-tui/internal/ui/keys"
	"github.com/tahaamirhosseini/git-tui/internal/ui/styles"
)

type focus int

const (
	focusStatus focus = iota
	focusCommit
	focusTree
)

type App struct {
	repo   *git.Repo
	keys   keys.Map
	focus  focus
	width  int
	height int

	status *statusView
	commit *commitBox
	tree   *treeView
	diff   *diffView

	branch  string
	ahead   int
	behind  int
	errMsg  string
	showHelp bool
}

// messages
type statusMsg struct{ changes []git.FileChange }
type logMsg struct{ commits []git.Commit }
type refsMsg struct {
	branch        string
	ahead, behind int
}
type diffMsg struct{ text string }
type errMsg struct{ err error }
type doneMsg struct{}

func NewApp(repo *git.Repo) App {
	return App{
		repo:   repo,
		keys:   keys.Default(),
		status: newStatusView(),
		commit: newCommitBox(),
		tree:   newTreeView(),
		diff:   newDiffView(),
	}
}

func (a App) Init() tea.Cmd { return a.refresh() }

func (a App) refresh() tea.Cmd {
	return tea.Batch(a.loadStatus(), a.loadLog(), a.loadRefs())
}

func (a App) loadStatus() tea.Cmd {
	return func() tea.Msg {
		c, err := a.repo.Status(context.Background())
		if err != nil {
			return errMsg{err}
		}
		return statusMsg{c}
	}
}
func (a App) loadLog() tea.Cmd {
	return func() tea.Msg {
		c, err := a.repo.Log(context.Background(), 200)
		if err != nil {
			return errMsg{err}
		}
		return logMsg{c}
	}
}
func (a App) loadRefs() tea.Cmd {
	return func() tea.Msg {
		br, _ := a.repo.CurrentBranch(context.Background())
		ah, be, _ := a.repo.AheadBehind(context.Background())
		return refsMsg{branch: br, ahead: ah, behind: be}
	}
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = m.Width, m.Height
		return a, nil
	case statusMsg:
		a.status.setChanges(m.changes)
		return a, nil
	case logMsg:
		a.tree.setCommits(m.commits)
		return a, nil
	case refsMsg:
		a.branch, a.ahead, a.behind = m.branch, m.ahead, m.behind
		return a, nil
	case diffMsg:
		a.diff.setContent(m.text)
		return a, nil
	case errMsg:
		a.errMsg = m.err.Error()
		return a, nil
	case doneMsg:
		a.errMsg = ""
		return a, a.refresh()
	case tea.KeyMsg:
		return a.handleKey(m)
	}
	return a, nil
}

func (a App) handleKey(m tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key_matches(m, a.keys.Quit):
		return a, tea.Quit
	case key_matches(m, a.keys.Help):
		a.showHelp = !a.showHelp
		return a, nil
	case key_matches(m, a.keys.Tab):
		a.focus = (a.focus + 1) % 3
		return a, nil
	case key_matches(m, a.keys.Refresh):
		return a, a.refresh()
	}
	// delegate to focused pane (implemented incrementally in later tasks)
	return a.delegateKey(m)
}

func (a App) View() string {
	header := styles.Header.Render(fmt.Sprintf(" Branch: %s ↑%d ↓%d ", a.branch, a.ahead, a.behind))
	// Top row: status|commit on left, diff on right. Bottom: tree. Status bar last.
	leftW := a.width/2 - 2
	rightW := a.width - leftW - 4
	topH := a.height/2 - 2

	left := a.renderLeft(leftW, topH)
	right := a.diff.view(rightW, topH)
	top := lipgloss.JoinHorizontal(lipgloss.Top, paneBox(left, a.focus == focusStatus || a.focus == focusCommit), paneBox(right, false))
	bottom := paneBox(a.tree.view(a.width-4, a.height-topH-6), a.focus == focusTree)

	body := lipgloss.JoinVertical(lipgloss.Left, header, top, bottom, a.statusBar())
	if a.showHelp {
		return helpOverlay(a.keys)
	}
	return body
}

func (a App) statusBar() string {
	if a.errMsg != "" {
		return styles.ErrBar.Render(" " + a.errMsg + " ")
	}
	return styles.Dim.Render(" [tab] switch  [space] stage  [x] select  [c] commit  [r] rebase  [?] help  [q] quit ")
}

func paneBox(content string, focused bool) string {
	if focused {
		return styles.FocusBorder.Render(content)
	}
	return styles.Border.Render(content)
}
```

Add small helpers `key_matches`, `(a App) renderLeft`, `(a App) delegateKey`, `helpOverlay` in app.go (or a `helpers.go`). `key_matches` wraps `key.Matches`. `renderLeft` stacks `a.status.view(...)` + `a.commit.view(...)`. `delegateKey` switches on `a.focus` and routes to pane handlers (filled in M5–M7). `helpOverlay` renders bindings from the keymap.

Modify `cmd/git-tui/main.go` `run()`:
```go
func run() error {
	repo := git.New(".")
	if _, err := repo.CurrentBranch(context.Background()); err != nil {
		return fmt.Errorf("not a git repository (or git not found): %w", err)
	}
	p := tea.NewProgram(ui.NewApp(repo), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
```
(Update imports in main.go: add context, the git + ui packages, tea.)

- [ ] **Step 4: Run, expect pass + manual smoke**

Run: `go test ./internal/ui/ -run TestAppHandlesStatusMsg && go build ./...`
Expected: PASS + build ok. Then `go run ./cmd/git-tui` inside this repo shows the layout; `q` quits.

- [ ] **Step 5: Commit**

```bash
git add -A && git commit -m "feat(ui): root app model, layout, async refresh"
```

> NOTE for executor: Tasks 4.1–4.3 introduce references to `commitBox`, `treeView`, `diffView`, `delegateKey`, `renderLeft`, `helpOverlay`. Create minimal stubs (constructors returning empty structs with `view(w,h int) string` returning "") so the package compiles, then flesh them out in M5/M6. Stub creation is part of Task 4.3 Step 3.

---

## M5 — diff preview + commit box

### Task 5.1: Diff view (viewport)

**Files:** Create `internal/ui/diffview.go`

- [ ] **Step 1:** Implement `diffView` wrapping `bubbles/viewport`:
```go
package ui

import "github.com/charmbracelet/bubbles/viewport"

type diffView struct{ vp viewport.Model }

func newDiffView() *diffView { return &diffView{} }
func (d *diffView) setContent(s string) { d.vp.SetContent(s) }
func (d *diffView) view(w, h int) string {
	d.vp.Width, d.vp.Height = w, h
	return d.vp.View()
}
```

- [ ] **Step 2:** Wire: when status cursor moves, app issues `loadDiff(path, staged)` cmd returning `diffMsg`. Add to app.go:
```go
func (a App) loadDiff(path string, staged bool) tea.Cmd {
	return func() tea.Msg {
		t, err := a.repo.Diff(context.Background(), path, staged)
		if err != nil {
			return errMsg{err}
		}
		return diffMsg{t}
	}
}
```

- [ ] **Step 3:** Build: `go build ./...` → success.

- [ ] **Step 4: Commit**

```bash
git add -A && git commit -m "feat(ui): diff preview viewport"
```

### Task 5.2: Commit box + commit checked files + amend

**Files:** Create `internal/ui/commitbox.go`; add ops to `internal/git/ops.go`; tests.

- [ ] **Step 1: Failing git test — Commit only given paths**

Append to `internal/git/ops_test.go`:
```go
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
	// b.txt must remain staged
	if len(st) != 1 || st[0].Path != "b.txt" || !st[0].Staged {
		t.Fatalf("b.txt should remain staged, got %+v", st)
	}
}
```

- [ ] **Step 2: Run, expect fail**

Run: `go test ./internal/git/ -run TestCommitOnlyPaths`
Expected: FAIL (undefined: Commit)

- [ ] **Step 3: Implement Commit + Amend**

Append to `internal/git/ops.go`:
```go
// Commit commits the given staged paths (or all staged if paths is empty).
func (r *Repo) Commit(ctx context.Context, message string, amend bool, paths ...string) error {
	args := []string{"commit", "-m", message}
	if amend {
		args = []string{"commit", "--amend", "-m", message}
	}
	if len(paths) > 0 {
		args = append(args, "--")
		args = append(args, paths...)
	}
	_, err := r.run(ctx, args...)
	return err
}

// UndoLastCommit soft-resets HEAD~1, keeping changes staged.
func (r *Repo) UndoLastCommit(ctx context.Context) error {
	_, err := r.run(ctx, "reset", "--soft", "HEAD~1")
	return err
}
```

- [ ] **Step 4: Run, expect pass**

Run: `go test ./internal/git/ -run TestCommitOnlyPaths`
Expected: PASS

- [ ] **Step 5: Implement commitBox UI (textarea)**

`internal/ui/commitbox.go`:
```go
package ui

import (
	"github.com/charmbracelet/bubbles/textarea"
)

type commitBox struct {
	ta    textarea.Model
	amend bool
}

func newCommitBox() *commitBox {
	ta := textarea.New()
	ta.Placeholder = "Commit message…"
	ta.ShowLineNumbers = false
	ta.SetHeight(3)
	return &commitBox{ta: ta}
}

func (c *commitBox) message() string { return c.ta.Value() }
func (c *commitBox) reset()          { c.ta.Reset() }
func (c *commitBox) view(w, h int) string {
	c.ta.SetWidth(w)
	return c.ta.View()
}
```

App: on `Commit` key, build cmd:
```go
func (a App) doCommit() tea.Cmd {
	paths := a.status.selectedPaths()
	msg := a.commit.message()
	amend := a.commit.amend
	return func() tea.Msg {
		if msg == "" && !amend {
			return errMsg{fmt.Errorf("empty commit message")}
		}
		if err := a.repo.Commit(context.Background(), msg, amend, paths...); err != nil {
			return errMsg{err}
		}
		return doneMsg{}
	}
}
```
After `doneMsg`, also `a.commit.reset()` (do it in Update on doneMsg).

- [ ] **Step 6: Build + manual smoke**

Run: `go build ./... && go test ./...`
Expected: pass. Manual: stage a file, type message, `c` commits.

- [ ] **Step 7: Commit**

```bash
git add -A && git commit -m "feat: commit checked staged files + amend"
```

---

## M6 — tree view + commit detail + commit diff

### Task 6.1: Tree view model + render

**Files:** Create `internal/ui/treeview.go`, `internal/ui/treeview_test.go`

- [ ] **Step 1: Failing test**

`internal/ui/treeview_test.go`:
```go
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
}
```

- [ ] **Step 2: Run, expect fail**

Run: `go test ./internal/ui/ -run TestTreeViewSelection`
Expected: FAIL (undefined: newTreeView)

- [ ] **Step 3: Implement treeView**

`internal/ui/treeview.go`:
```go
package ui

import (
	"fmt"
	"strings"

	"github.com/tahaamirhosseini/git-tui/internal/git"
	"github.com/tahaamirhosseini/git-tui/internal/ui/styles"
)

type treeView struct {
	rows   []git.GraphRow
	cursor int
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

func (t *treeView) view(w, h int) string {
	var b strings.Builder
	for i, row := range t.rows {
		if i >= h {
			break
		}
		c := row.Commit
		indent := strings.Repeat("  ", row.Lane)
		refs := ""
		if len(c.Refs) > 0 {
			refs = styles.Header.Render(" (" + strings.Join(c.Refs, ", ") + ")")
		}
		line := fmt.Sprintf("%s● %.7s%s %s", indent, c.Hash, refs, c.Subject)
		if i == t.cursor {
			line = styles.Selected.Render(line)
		}
		b.WriteString(line + "\n")
	}
	return b.String()
}
```

- [ ] **Step 4: Run, expect pass**

Run: `go test ./internal/ui/ -run TestTreeViewSelection`
Expected: PASS

- [ ] **Step 5:** Wire tree key delegation in app `delegateKey` for `focusTree`: Up/Down move cursor and issue `loadCommitDiff(selected().Hash)`; add:
```go
func (a App) loadCommitDiff(hash string) tea.Cmd {
	return func() tea.Msg {
		t, err := a.repo.CommitDiff(context.Background(), hash)
		if err != nil {
			return errMsg{err}
		}
		return diffMsg{t}
	}
}
```

- [ ] **Step 6: Commit**

```bash
git add -A && git commit -m "feat(ui): commit tree view with graph lanes"
```

---

## M7 — simple history ops: revert, undo, reset

### Task 7.1: Revert / Reset git ops

**Files:** Modify `internal/git/ops.go`, append tests to `ops_test.go`

- [ ] **Step 1: Failing tests**

```go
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
```
(Add `"strings"` import to ops_test.go.)

- [ ] **Step 2: Run, expect fail** — `go test ./internal/git/ -run 'TestRevert|TestReset'` → FAIL.

- [ ] **Step 3: Implement**

```go
// Revert creates a commit that undoes the given commit (no editor).
func (r *Repo) Revert(ctx context.Context, hash string) error {
	_, err := r.run(ctx, "revert", "--no-edit", hash)
	return err
}

// Reset moves the branch to hash. mode is soft|mixed|hard.
func (r *Repo) Reset(ctx context.Context, mode, hash string) error {
	_, err := r.run(ctx, "reset", "--"+mode, hash)
	return err
}
```

- [ ] **Step 4: Run, expect pass** — PASS.

- [ ] **Step 5:** Wire into a commit context menu (`internal/ui/menu.go`) opened with `enter` on the tree, listing: Reword, Squash, Fixup, Drop, Revert, Undo last, Reset soft/mixed/hard, Copy hash. Destructive entries route through `internal/ui/confirm.go` (a yes/no modal). Each selection issues the matching cmd returning `doneMsg`/`errMsg`.

`internal/ui/menu.go` (list of actions bound to the selected hash) and `internal/ui/confirm.go` (simple modal with Yes/No). Implement as small models the app renders as an overlay when active.

- [ ] **Step 6: Commit**

```bash
git add -A && git commit -m "feat: revert/reset/undo with context menu + confirm"
```

---

## M8 — interactive rebase (reword/squash/fixup/drop/reorder)

### Task 8.1: Self-as-editor helper

**Files:** Modify `cmd/git-tui/main.go` (`runEditorHelper`), create `internal/git/rebase.go`, `internal/git/rebase_test.go`

- [ ] **Step 1: Design the IPC.** The TUI writes the desired todo + messages to temp files whose paths it passes via env vars `GITTUI_TODO` and `GITTUI_MSG`. The helper, when git invokes it as editor with the rebase todo path (or a commit message path), copies our prepared content into the file git handed it.

- [ ] **Step 2: Failing test — build a rebase todo**

`internal/git/rebase_test.go`:
```go
package git

import (
	"strings"
	"testing"
)

func TestBuildTodo(t *testing.T) {
	// commits oldest->newest order as git presents them in the todo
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
```

- [ ] **Step 3: Run, expect fail** — FAIL (undefined: BuildTodo).

- [ ] **Step 4: Implement rebase todo + driver**

`internal/git/rebase.go`:
```go
package git

import (
	"context"
	"fmt"
	"os"
	"strings"
)

type RebaseAction struct {
	Hash    string
	Op      string // pick|reword|squash|fixup|drop|edit
	Subject string
	NewMsg  string // for reword/squash combined messages
}

// BuildTodo renders the rebase todo file (actions in oldest->newest order).
func BuildTodo(actions []RebaseAction) string {
	var b strings.Builder
	for _, a := range actions {
		b.WriteString(fmt.Sprintf("%s %s %s\n", a.Op, a.Hash, a.Subject))
	}
	return b.String()
}

// InteractiveRebase rebases starting from the parent of the oldest action.
// baseRef is typically "<oldestHash>^". The prepared todo is injected via the
// self-as-editor helper using env vars.
func (r *Repo) InteractiveRebase(ctx context.Context, baseRef string, actions []RebaseAction) error {
	todoFile, err := os.CreateTemp("", "gittui-todo-*")
	if err != nil {
		return err
	}
	defer os.Remove(todoFile.Name())
	if _, err := todoFile.WriteString(BuildTodo(actions)); err != nil {
		return err
	}
	todoFile.Close()

	// Prepare reworded messages keyed by hash for the commit-msg helper.
	msgFile, err := os.CreateTemp("", "gittui-msg-*")
	if err != nil {
		return err
	}
	defer os.Remove(msgFile.Name())
	var msgs strings.Builder
	for _, a := range actions {
		if a.NewMsg != "" {
			msgs.WriteString("\x01" + a.Hash + "\n" + a.NewMsg + "\n\x02\n")
		}
	}
	os.WriteFile(msgFile.Name(), []byte(msgs.String()), 0o600)

	self, _ := os.Executable()
	r.Env = append(os.Environ(),
		"GIT_SEQUENCE_EDITOR="+self+" __rebase-todo",
		"GIT_EDITOR="+self+" __commit-msg",
		"GITTUI_TODO="+todoFile.Name(),
		"GITTUI_MSG="+msgFile.Name(),
	)
	defer func() { r.Env = nil }()

	_, err = r.run(ctx, "rebase", "-i", "--autostash", baseRef)
	return err
}
```

`runEditorHelper` in `cmd/git-tui/main.go`:
```go
func runEditorHelper(kind, gitFile string) error {
	switch kind {
	case "__rebase-todo":
		src := os.Getenv("GITTUI_TODO")
		data, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		return os.WriteFile(gitFile, data, 0o600)
	case "__commit-msg":
		// For MVP reword: replace the message with prepared content if present.
		msgPath := os.Getenv("GITTUI_MSG")
		if msgPath == "" {
			return nil
		}
		prepared, err := os.ReadFile(msgPath)
		if err != nil || len(prepared) == 0 {
			return nil
		}
		// gitFile currently holds the default message (with the target subject);
		// match by reading the first non-comment line and finding its block.
		return applyPreparedMessage(gitFile, string(prepared))
	}
	return nil
}

func applyPreparedMessage(gitFile, prepared string) error {
	cur, err := os.ReadFile(gitFile)
	if err != nil {
		return err
	}
	firstLine := ""
	for _, l := range strings.Split(string(cur), "\n") {
		if l != "" && !strings.HasPrefix(l, "#") {
			firstLine = l
			break
		}
	}
	// blocks delimited by \x01<hash>\n ... \x02
	for _, block := range strings.Split(prepared, "\x02") {
		block = strings.TrimSpace(block)
		if !strings.HasPrefix(block, "\x01") {
			continue
		}
		nl := strings.IndexByte(block, '\n')
		if nl < 0 {
			continue
		}
		body := block[nl+1:]
		// If the default message subject is contained in the prepared subject's
		// commit, accept the first block we have (MVP: single reword at a time).
		_ = firstLine
		return os.WriteFile(gitFile, []byte(body+"\n"), 0o600)
	}
	return nil
}
```
(Add `"strings"` to main.go imports.)

> MVP simplification, documented: reword applies one prepared message per rebase invocation. For squash combined-message editing, the same single-block mechanism is used. Multi-reword-in-one-rebase is V2.

- [ ] **Step 5: Run unit test, expect pass** — `go test ./internal/git/ -run TestBuildTodo` → PASS.

- [ ] **Step 6: Integration test — squash two commits**

Append to `rebase_test.go`:
```go
import (
	"context"
	"os"
	"path/filepath"
)

func TestInteractiveRebaseSquash(t *testing.T) {
	r := tempRepo(t) // has 1 commit "init"
	ctx := context.Background()
	// create two more commits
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
	// squash "third" into "second": actions oldest->newest for the last two.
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
```
Run: `go test ./internal/git/ -run TestInteractiveRebaseSquash`
Expected: PASS. (If git opens the combined squash message, the `__commit-msg` helper with empty prepared msg returns nil → git keeps default combined message, which is fine.)

- [ ] **Step 7: Commit**

```bash
git add -A && git commit -m "feat(git): interactive rebase driver (squash/reword/drop/reorder)"
```

### Task 8.2: Rebase editor UI

**Files:** Create `internal/ui/rebaseview.go`

- [ ] **Step 1:** Build a modal model holding `[]git.RebaseAction` (seeded from the commits between selected and HEAD, newest at top but stored oldest→newest for the todo). Keys: Up/Down move cursor; `p/r/s/f/d` set the op; `J/K` reorder; `enter` applies (issues `InteractiveRebase` cmd → `doneMsg`); `esc` cancels. Reword/squash with message edit opens `msgeditview`.

- [ ] **Step 2:** App opens it from the tree context menu "Interactive rebase from here". On apply, run cmd, then `refresh`.

- [ ] **Step 3: Build + manual smoke** on a throwaway branch.

- [ ] **Step 4: Commit**

```bash
git add -A && git commit -m "feat(ui): interactive rebase editor modal"
```

---

## M9 — branch + remote ops

### Task 9.1: Branch git ops

**Files:** Modify `internal/git/refs.go`, append `refs_test.go`

- [ ] **Step 1: Failing tests**
```go
func TestCheckoutCreate(t *testing.T) {
	r := tempRepo(t)
	ctx := context.Background()
	if err := r.CreateBranch(ctx, "feat", true); err != nil {
		t.Fatal(err)
	}
	br, _ := r.CurrentBranch(ctx)
	if br != "feat" {
		t.Fatalf("expected feat, got %s", br)
	}
}
```

- [ ] **Step 2: Run, expect fail** — FAIL.

- [ ] **Step 3: Implement**
```go
func (r *Repo) Checkout(ctx context.Context, ref string) error {
	_, err := r.run(ctx, "checkout", ref)
	return err
}
func (r *Repo) CreateBranch(ctx context.Context, name string, checkout bool) error {
	if checkout {
		_, err := r.run(ctx, "checkout", "-b", name)
		return err
	}
	_, err := r.run(ctx, "branch", name)
	return err
}
func (r *Repo) DeleteBranch(ctx context.Context, name string, force bool) error {
	flag := "-d"
	if force {
		flag = "-D"
	}
	_, err := r.run(ctx, "branch", flag, name)
	return err
}
func (r *Repo) Fetch(ctx context.Context) error { _, err := r.run(ctx, "fetch", "--all", "--prune"); return err }
func (r *Repo) Pull(ctx context.Context) error  { _, err := r.run(ctx, "pull", "--ff-only"); return err }
func (r *Repo) Push(ctx context.Context, force bool) error {
	args := []string{"push"}
	if force {
		args = append(args, "--force-with-lease")
	}
	_, err := r.run(ctx, args...)
	return err
}
```

- [ ] **Step 4: Run, expect pass** — PASS.

- [ ] **Step 5:** UI: a branch list overlay (open with `b`) listing `Branches()`; enter checks out; `n` prompts new branch name (a small text-input modal); `d` deletes (confirm). Toolbar keys `F`/`P`/`U` → fetch/push/pull as cmds returning `doneMsg`.

- [ ] **Step 6: Commit**

```bash
git add -A && git commit -m "feat: branch ops + fetch/pull/push"
```

---

## M10 — help overlay, refresh wiring, error surfacing, polish

### Task 10.1: Help overlay + final wiring

**Files:** Modify `internal/ui/app.go`, add `internal/ui/help.go`

- [ ] **Step 1:** Implement `helpOverlay(keys.Map) string` rendering each binding's `key.Help()` in a bordered box. Toggle already wired via `?`.

- [ ] **Step 2:** Verify every mutating cmd returns `doneMsg` (triggers refresh) or `errMsg` (status bar). Audit: commit, stage/unstage, discard, hunk stage, revert, reset, undo, rebase, branch create/delete/checkout, fetch/pull/push.

- [ ] **Step 3:** Ensure `delegateKey` routes correctly per focus: status pane (Up/Down move cursor + loadDiff; Stage; ToggleSel; Collapse), commit box (textarea input + Commit/Amend), tree (Up/Down + loadCommitDiff; Enter menu; Rebase).

- [ ] **Step 4: Full test + manual smoke**

Run: `go test ./... && go vet ./... && go build ./...`
Expected: all pass. Manual end-to-end in a scratch repo: stage→commit checked file, reword via rebase, squash two, revert, create/switch branch, push.

- [ ] **Step 5:** Add `README.md` documenting build (`go build -o git-tui ./cmd/git-tui`), run, and keybindings.

- [ ] **Step 6: Commit**

```bash
git add -A && git commit -m "feat: help overlay, refresh/error wiring, README"
```

---

## Self-Review Notes (author)

- **Spec coverage:** status (collapsed/expanded + checkbox commit-scope) → M4/M5; diff preview → M5; commit/amend → M5; tree+graph+detail → M6; reword/squash/fixup/drop/reorder → M8; revert/undo/reset → M7; branch+remote → M9; help/async/refresh/errors → M4/M10; hunk staging → M3. Conflict resolver, cherry-pick, stash, blame, file history, log search are explicitly **V2** (not in this plan) per spec.
- **Type consistency:** `Repo`, `FileChange`, `Commit`, `GraphRow`, `RebaseAction` defined once and reused; UI method names (`setChanges`, `selectedPaths`, `setCommits`, `selected`, `setContent`) consistent across tasks.
- **Known MVP simplifications (documented, not placeholders):** graph lanes use a simple allocator (good for near-linear history); single prepared reword/squash message per rebase invocation; conflicts during rebase/merge surface as an error for the user to resolve in their editor.
