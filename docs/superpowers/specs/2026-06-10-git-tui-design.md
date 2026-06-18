# git-tui — Design

A terminal UI for Git, inspired by the native Git tool windows in JetBrains
IntelliJ IDEA / PyCharm. Keyboard-driven, single self-contained binary.

- **Status:** Approved (2026-06-10)
- **Stack:** Go + Bubble Tea / Lipgloss / Bubbles
- **Git backend:** shell out to the real `git` binary

---

## 1. Goals & Non-Goals

### Goals
- A full-screen TUI showing **status** (staged/unstaged changes) and a **commit
  tree** for the current branch, side by side with a live **diff preview**.
- Commit checked files from a message editor that lives under the status panes.
- Rich commit-level history editing: reword, squash, fixup, drop, reorder
  (interactive rebase), revert, undo, reset, cherry-pick.
- Branch and remote operations: switch/create/delete, fetch/pull/push.
- Behave identically to the user's real `git` (we drive the real binary).

### Non-Goals (for now)
- Not a git reimplementation — no `go-git`; we shell out.
- No multi-repo workspace in MVP.
- No GUI; terminal only.

---

## 2. Architecture

### Language & Libraries
- **Go** with [Bubble Tea](https://github.com/charmbracelet/bubbletea) (Elm
  architecture: `Model` / `Update` / `View`).
- **Lipgloss** for layout & styling, **Bubbles** for `list`, `viewport`,
  `textarea`, `help`, `key` widgets.

### Git backend
- Thin command runner executes the real `git` binary; output parsed into typed
  Go structs.
- Status parsed from `git status --porcelain=v2 -z`.
- Log/graph parsed from `git log --format=<custom> --parents` (+ a graph lane
  computation from parent hashes).
- **Interactive rebase without a terminal editor:** `git-tui` re-invokes itself
  as the editor by setting `GIT_SEQUENCE_EDITOR` and `GIT_EDITOR` to
  `git-tui __rebase-todo` / `git-tui __commit-msg`. The TUI computes the desired
  todo list (pick/reword/squash/fixup/drop/reorder) and message in-process, then
  the helper subcommand writes the file git hands it. This keeps rebase fully
  controlled by the UI.

### Module layout
```
cmd/git-tui/main.go            entrypoint; dispatches hidden __rebase-todo / __commit-msg helpers
internal/git/
  runner.go                    exec wrapper (context, cwd, env, stdout/stderr/err)
  status.go                    parse porcelain=v2 -> []FileChange
  log.go                       parse log -> []Commit, with parent links
  graph.go                     compute graph lanes from parent hashes
  refs.go                      branches, tags, HEAD, ahead/behind
  diff.go                      file/hunk diffs; stage/unstage by path & by hunk
  ops.go                       commit, amend, reset, revert, cherry-pick, rebase driver
  rebase.go                    build + apply interactive-rebase todo
internal/ui/
  app.go                       root model: layout, focus, global keymap, refresh orchestration
  statusview.go                Unstaged (collapsed) / Staged (expanded) sections + checkboxes
  commitbox.go                 message textarea + commit/amend actions
  treeview.go                  commit graph list + selection
  detailview.go                selected commit details + changed files
  diffview.go                  viewport rendering a diff (status hunk OR commit diff)
  rebaseview.go                modal: per-commit action editor (pick/reword/squash/fixup/drop/reorder)
  msgeditview.go               modal: edit/reword a commit message
  menu.go                      commit context menu (squash/revert/reset/...)
  confirm.go                   confirm modal for destructive ops
  keys/keys.go                 central keymap
internal/ui/styles/styles.go   Lipgloss styles/theme
```

### Data flow
- UI never blocks: every git call is a Bubble Tea `tea.Cmd` (goroutine) that
  returns a result `tea.Msg`; views update on receipt.
- After any **mutating** op, the app issues a `refresh` that reloads status +
  log + refs and re-renders.
- Errors from git surface as a non-fatal status-bar message (stderr captured),
  never silently swallowed.

---

## 3. Layout & Interaction

```
┌ Branch: main ↑2 ↓0 ──────────────────────────────────────────────┐
│ STATUS                          │ DIFF PREVIEW                     │
│  ▸ Unstaged (3)                 │  @@ -1,4 +1,6 @@                  │   collapsed
│  ▾ Staged (2)                   │  + added line ...                │   expanded
│     [x] M README.md             │                                  │
│     [x] M internal/ui/app.go    │                                  │
│  ┌ Commit ──────────────────┐   │                                  │
│  │ Fix focus handling        │   │                                  │
│  └───────────────────────────┘   │                                  │
│   [ Commit 2 files ]  [amend]    │                                  │
├─────────────────────────────────┴──────────────────────────────────┤
│ COMMIT TREE                                                          │
│  ● a1b2c3 (HEAD -> main) Fix focus handling      taha   2h          │
│  ● d4e5f6 Add diff viewport                      taha   5h          │
└──────────────────────────────────────────────────────────────────┘
[tab] switch  [space] stage  [x] toggle commit-select  [c] commit  [?] help
```

### Status / Commit area behavior
- **Unstaged** section starts **collapsed**; **Staged** starts **expanded**.
- Highlighting a file shows its diff in the DIFF PREVIEW pane.
- `space` stages/unstages the highlighted file; hunk-level staging available in
  the diff pane.
- Each **staged** file has a **checkbox** (`x` toggles). Checked files are
  included in the commit.
- **Commit scope:** committing with a subset checked commits **only the checked
  files** (`git commit -- <paths>`); unchecked-but-staged files **remain
  staged** for a later commit.
- Commit message editor sits directly beneath the staged list; `c` (or the
  button) commits the checked files. `amend` appends to the last commit.

### Commit tree / context menu
- Graph with refs/tags, short hash, subject, author, relative date.
- Selecting a commit fills the detail view (message, full hash, author, date,
  changed files) and lets the diff pane show that commit's diff.
- Context menu (`enter` on a commit) exposes: reword, squash, fixup, drop,
  interactive rebase from here, revert, undo last commit, reset (soft/mixed/
  hard), cherry-pick, checkout, new branch from commit, copy hash, compare.

### Focus & keys
- `tab` cycles focus: Status → Commit box → Tree.
- Central remappable keymap (`internal/ui/keys`); `?` shows a help overlay
  listing the active bindings.

---

## 4. Feature Roadmap

### MVP (first shippable; single repo, keyboard-driven)
- Status pane: Unstaged (collapsed) / Staged (expanded); stage/unstage by
  **file** and by **hunk**; discard unstaged file; live diff preview.
- Commit: message editor under status; commit **checked** staged files; amend.
- Tree: commit graph with refs; commit details + per-commit diff.
- Commit history editing via interactive-rebase modal: **reword, squash, fixup,
  drop, reorder**; plus **revert**, **undo last commit**, **reset
  soft/mixed/hard**.
- Branch: list/switch/create/delete; fetch / pull / push.
- Help overlay; fully async git; auto-refresh after ops; error surfacing.

### V2
- Cherry-pick (incl. selective files), compare two commits, stash/shelve UI,
  three-pane conflict resolver, blame/annotate, file history, log search/filter
  by author/path/date, branch compare & merge UI, pre-commit hook toggle
  (`--no-verify`) / "commit & push", multi-repo, config & remappable keybindings.

---

## 5. Testing Strategy

- **TDD throughout.**
- `internal/git` parsers (`status`, `log`, `graph`, `refs`, `diff`) are tested
  against **captured fixture output** — deterministic, no real repo required.
- A small set of **integration tests** run the real `git` binary in a temp repo
  (init, commit, branch, stage, rebase) to validate `ops.go` / `rebase.go`
  end-to-end.
- UI models tested at the `Update` level: feed messages, assert resulting model
  state (selection, checkbox set, focus), avoiding brittle rendered-string
  assertions.

---

## 6. Risks / Open Notes
- **Graph lane computation** is the trickiest parser; start with a simple
  single-branch linear renderer and add lane crossing incrementally.
- **Interactive rebase driver** depends on the self-as-editor trick; covered by
  an integration test early to de-risk.
- Hunk-level staging requires generating a valid patch for `git apply --cached`;
  isolate in `diff.go` with fixture tests.
