package ui

import (
	"context"
	"errors"
	"fmt"

	"github.com/charmbracelet/bubbles/key"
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

type overlayKind int

const (
	overlayNone overlayKind = iota
	overlayHelp
	overlayMenu
	overlayConfirm
	overlayInput
	overlayBranches
	overlayRebase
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

	branch string
	ahead  int
	behind int
	errMsg string

	overlay    overlayKind
	menu       *menuModel
	menuCommit git.Commit
	confirm    *confirmModel
	input      *inputModel
	branches   *branchListModel
	rebase     *rebaseModel
	pendingCmd tea.Cmd // run when a confirm is accepted
}

// messages
type statusMsg struct{ changes []git.FileChange }
type logMsg struct{ commits []git.Commit }
type refsMsg struct {
	branch        string
	ahead, behind int
}
type diffMsg struct{ text string }
type branchesMsg struct {
	names   []string
	current string
}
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

// run wraps an error-returning git op into a command that refreshes on success.
func (a App) run(fn func(context.Context) error) tea.Cmd {
	repo := a.repo
	return func() tea.Msg {
		if err := fn(context.Background()); err != nil {
			return errMsg{err}
		}
		_ = repo
		return doneMsg{}
	}
}

func (a App) loadStatus() tea.Cmd {
	repo := a.repo
	return func() tea.Msg {
		c, err := repo.Status(context.Background())
		if err != nil {
			return errMsg{err}
		}
		return statusMsg{c}
	}
}

func (a App) loadLog() tea.Cmd {
	repo := a.repo
	return func() tea.Msg {
		c, err := repo.Log(context.Background(), 200)
		if err != nil {
			return errMsg{err}
		}
		return logMsg{c}
	}
}

func (a App) loadRefs() tea.Cmd {
	repo := a.repo
	return func() tea.Msg {
		br, _ := repo.CurrentBranch(context.Background())
		ah, be, _ := repo.AheadBehind(context.Background())
		return refsMsg{branch: br, ahead: ah, behind: be}
	}
}

func (a App) loadDiff(path string, staged bool) tea.Cmd {
	repo := a.repo
	return func() tea.Msg {
		t, err := repo.Diff(context.Background(), path, staged)
		if err != nil {
			return errMsg{err}
		}
		return diffMsg{t}
	}
}

func (a App) loadCommitDiff(hash string) tea.Cmd {
	repo := a.repo
	return func() tea.Msg {
		t, err := repo.CommitDiff(context.Background(), hash)
		if err != nil {
			return errMsg{err}
		}
		return diffMsg{t}
	}
}

func (a App) loadBranches() tea.Cmd {
	repo := a.repo
	return func() tea.Msg {
		names, err := repo.Branches(context.Background())
		if err != nil {
			return errMsg{err}
		}
		cur, _ := repo.CurrentBranch(context.Background())
		return branchesMsg{names: names, current: cur}
	}
}

// maybeLoadDiff loads the diff appropriate for the currently focused pane.
func (a App) maybeLoadDiff() tea.Cmd {
	switch a.focus {
	case focusStatus:
		if f, staged, ok := a.status.currentFile(); ok {
			return a.loadDiff(f.Path, staged)
		}
	case focusTree:
		if a.tree.hasSelection() {
			return a.loadCommitDiff(a.tree.selected().Hash)
		}
	}
	return nil
}

func (a App) doCommit() tea.Cmd {
	paths := a.status.selectedPaths()
	msg := a.commit.message()
	amend := a.commit.amend
	repo := a.repo
	return func() tea.Msg {
		if msg == "" && !amend {
			return errMsg{errors.New("empty commit message")}
		}
		if err := repo.Commit(context.Background(), msg, amend, paths...); err != nil {
			return errMsg{err}
		}
		return doneMsg{}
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
	case branchesMsg:
		a.branches = newBranchList(m.names, m.current)
		a.overlay = overlayBranches
		return a, nil
	case errMsg:
		a.errMsg = m.err.Error()
		return a, nil
	case doneMsg:
		a.errMsg = ""
		a.commit.reset()
		a.commit.amend = false
		return a, a.refresh()
	case tea.KeyMsg:
		if a.overlay != overlayNone {
			return a.handleOverlayKey(m)
		}
		return a.handleKey(m)
	}
	return a, nil
}

func (a App) handleKey(m tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case m.Type == tea.KeyCtrlC:
		return a, tea.Quit
	case key.Matches(m, a.keys.Commit):
		return a, a.doCommit()
	case key.Matches(m, a.keys.Amend):
		a.commit.amend = !a.commit.amend
		return a, nil
	case key.Matches(m, a.keys.Tab):
		a.commit.blur()
		a.focus = (a.focus + 1) % 3
		var fc tea.Cmd
		if a.focus == focusCommit {
			fc = a.commit.focus()
		}
		return a, tea.Batch(fc, a.maybeLoadDiff())
	case key.Matches(m, a.keys.ShiftTab):
		a.commit.blur()
		a.focus = (a.focus + 2) % 3
		var fc tea.Cmd
		if a.focus == focusCommit {
			fc = a.commit.focus()
		}
		return a, tea.Batch(fc, a.maybeLoadDiff())
	}

	// While typing a commit message, forward everything else to the textarea.
	if a.focus == focusCommit {
		return a, a.commit.update(m)
	}

	switch {
	case key.Matches(m, a.keys.Quit):
		return a, tea.Quit
	case key.Matches(m, a.keys.Help):
		a.overlay = overlayHelp
		return a, nil
	case key.Matches(m, a.keys.Refresh):
		return a, a.refresh()
	case key.Matches(m, a.keys.Branch):
		return a, a.loadBranches()
	case key.Matches(m, a.keys.Fetch):
		return a, a.run(a.repo.Fetch)
	case key.Matches(m, a.keys.Pull):
		return a, a.run(a.repo.Pull)
	case key.Matches(m, a.keys.Push):
		return a, a.run(func(c context.Context) error { return a.repo.Push(c, false) })
	}
	return a.delegateKey(m)
}

func (a App) delegateKey(m tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch a.focus {
	case focusStatus:
		return a.statusKey(m)
	case focusTree:
		return a.treeKey(m)
	}
	return a, nil
}

func (a App) statusKey(m tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(m, a.keys.Up):
		a.status.moveUp()
		return a, a.maybeLoadDiff()
	case key.Matches(m, a.keys.Down):
		a.status.moveDown()
		return a, a.maybeLoadDiff()
	case key.Matches(m, a.keys.Collapse), key.Matches(m, a.keys.Enter):
		a.status.toggleCollapse()
		return a, nil
	case key.Matches(m, a.keys.ToggleSel):
		a.status.toggleSelect()
		return a, nil
	case key.Matches(m, a.keys.Stage):
		if f, staged, ok := a.status.currentFile(); ok {
			path := f.Path
			if staged {
				return a, a.run(func(c context.Context) error { return a.repo.Unstage(c, path) })
			}
			return a, a.run(func(c context.Context) error { return a.repo.Stage(c, path) })
		}
		return a, nil
	case key.Matches(m, a.keys.Discard):
		if f, staged, ok := a.status.currentFile(); ok && !staged {
			path := f.Path
			a.confirm = &confirmModel{prompt: "Discard changes to " + path + "?"}
			a.pendingCmd = a.run(func(c context.Context) error { return a.repo.Discard(c, path) })
			a.overlay = overlayConfirm
		}
		return a, nil
	}
	return a, nil
}

func (a App) treeKey(m tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(m, a.keys.Up):
		a.tree.moveUp()
		return a, a.maybeLoadDiff()
	case key.Matches(m, a.keys.Down):
		a.tree.moveDown()
		return a, a.maybeLoadDiff()
	case key.Matches(m, a.keys.Enter):
		if a.tree.hasSelection() {
			a.menuCommit = a.tree.selected()
			a.menu = newCommitMenu(a.menuCommit.Subject)
			a.overlay = overlayMenu
		}
		return a, nil
	case key.Matches(m, a.keys.Rebase):
		if a.tree.hasSelection() {
			a.rebase = newRebaseModel(a.tree.commits(), a.tree.cursor)
			a.overlay = overlayRebase
		}
		return a, nil
	}
	return a, nil
}

func (a App) handleOverlayKey(m tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch a.overlay {
	case overlayHelp:
		if key.Matches(m, a.keys.Help) || key.Matches(m, a.keys.Cancel) {
			a.overlay = overlayNone
		}
		return a, nil
	case overlayMenu:
		return a.menuKey(m)
	case overlayConfirm:
		switch {
		case key.Matches(m, a.keys.Confirm):
			cmd := a.pendingCmd
			a.pendingCmd = nil
			a.overlay = overlayNone
			return a, cmd
		case key.Matches(m, a.keys.Cancel):
			a.pendingCmd = nil
			a.overlay = overlayNone
		}
		return a, nil
	case overlayInput:
		return a.inputKey(m)
	case overlayBranches:
		return a.branchKey(m)
	case overlayRebase:
		return a.rebaseKey(m)
	}
	return a, nil
}

func (a App) menuKey(m tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(m, a.keys.Up):
		a.menu.up()
	case key.Matches(m, a.keys.Down):
		a.menu.down()
	case key.Matches(m, a.keys.Cancel):
		a.overlay = overlayNone
	case key.Matches(m, a.keys.Enter):
		return a.dispatchMenu(a.menu.selected())
	}
	return a, nil
}

func (a App) dispatchMenu(it menuItem) (tea.Model, tea.Cmd) {
	c := a.menuCommit
	hash := c.Hash
	switch it.id {
	case "reword":
		inp := newInput("Reword commit "+short(hash), "reword", "new message")
		inp.ti.SetValue(c.Subject)
		inp.ti.CursorEnd()
		a.input = inp
		a.overlay = overlayInput
		return a, nil
	case "rebase":
		a.rebase = newRebaseModel(a.tree.commits(), a.tree.cursor)
		a.overlay = overlayRebase
		return a, nil
	case "revert":
		a.confirm = &confirmModel{prompt: "Revert " + short(hash) + " (" + truncate(c.Subject, 30) + ")?"}
		a.pendingCmd = a.run(func(ctx context.Context) error { return a.repo.Revert(ctx, hash) })
		a.overlay = overlayConfirm
		return a, nil
	case "undo":
		a.confirm = &confirmModel{prompt: "Undo last commit (soft reset HEAD~1)?"}
		a.pendingCmd = a.run(a.repo.UndoLastCommit)
		a.overlay = overlayConfirm
		return a, nil
	case "reset-mixed":
		a.confirm = &confirmModel{prompt: "Reset --mixed to " + short(hash) + "?"}
		a.pendingCmd = a.run(func(ctx context.Context) error { return a.repo.Reset(ctx, "mixed", hash) })
		a.overlay = overlayConfirm
		return a, nil
	case "reset-hard":
		a.confirm = &confirmModel{prompt: "Reset --hard to " + short(hash) + "? This discards working changes."}
		a.pendingCmd = a.run(func(ctx context.Context) error { return a.repo.Reset(ctx, "hard", hash) })
		a.overlay = overlayConfirm
		return a, nil
	}
	a.overlay = overlayNone
	return a, nil
}

func (a App) inputKey(m tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(m, a.keys.Cancel):
		a.overlay = overlayNone
		return a, nil
	case m.Type == tea.KeyEnter:
		val := a.input.value()
		kind := a.input.kind
		a.overlay = overlayNone
		if val == "" {
			return a, nil
		}
		switch kind {
		case "new-branch":
			return a, a.run(func(ctx context.Context) error { return a.repo.CreateBranch(ctx, val, true) })
		case "reword":
			hash := a.menuCommit.Hash
			actions := []git.RebaseAction{{Hash: short(hash), Op: "reword", Subject: a.menuCommit.Subject, NewMsg: val}}
			return a, a.run(func(ctx context.Context) error {
				return a.repo.InteractiveRebase(ctx, hash+"^", actions)
			})
		}
		return a, nil
	}
	return a, a.input.update(m)
}

func (a App) branchKey(m tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(m, a.keys.Up):
		a.branches.up()
	case key.Matches(m, a.keys.Down):
		a.branches.down()
	case key.Matches(m, a.keys.Cancel):
		a.overlay = overlayNone
	case key.Matches(m, a.keys.NewBranch):
		a.input = newInput("New branch", "new-branch", "branch name")
		a.overlay = overlayInput
	case key.Matches(m, a.keys.Discard): // 'd' deletes the highlighted branch
		name := a.branches.selected()
		if name != "" && name != a.branches.current {
			a.confirm = &confirmModel{prompt: "Delete branch " + name + "?"}
			a.pendingCmd = a.run(func(ctx context.Context) error { return a.repo.DeleteBranch(ctx, name, false) })
			a.overlay = overlayConfirm
		}
	case key.Matches(m, a.keys.Enter):
		name := a.branches.selected()
		a.overlay = overlayNone
		if name != "" && name != a.branches.current {
			return a, a.run(func(ctx context.Context) error { return a.repo.Checkout(ctx, name) })
		}
	}
	return a, nil
}

func (a App) rebaseKey(m tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(m, a.keys.Up):
		a.rebase.up()
	case key.Matches(m, a.keys.Cancel):
		a.overlay = overlayNone
	case key.Matches(m, a.keys.Enter):
		base := a.rebase.baseRef
		actions := a.rebase.actions
		a.overlay = overlayNone
		return a, a.run(func(ctx context.Context) error { return a.repo.InteractiveRebase(ctx, base, actions) })
	}
	// op + reorder keys (single runes)
	if m.Type == tea.KeyRunes && len(m.Runes) == 1 {
		switch m.Runes[0] {
		case 'p':
			a.rebase.setOp("pick")
		case 's':
			a.rebase.setOp("squash")
		case 'f':
			a.rebase.setOp("fixup")
		case 'r':
			a.rebase.setOp("reword")
		case 'd':
			a.rebase.setOp("drop")
		case 'J':
			a.rebase.reorderDown()
		case 'K':
			a.rebase.reorderUp()
		case 'k':
			a.rebase.up()
		case 'j':
			a.rebase.down()
		}
	}
	if m.Type == tea.KeyDown {
		a.rebase.down()
	}
	return a, nil
}

func (a App) headerLine() string {
	br := a.branch
	if br == "" {
		br = "(detached)"
	}
	amend := ""
	if a.commit.amend {
		amend = styles.Conflict.Render("  [amend]")
	}
	return styles.Header.Render(fmt.Sprintf(" %s ↑%d ↓%d", br, a.ahead, a.behind)) + amend
}

func (a App) statusBar() string {
	if a.errMsg != "" {
		return styles.ErrBar.Render(" " + truncate(a.errMsg, a.width-2) + " ")
	}
	return styles.Dim.Render(" tab:pane  space:stage  x:select  ^s:commit  enter:menu  r:rebase  b:branches  ?:help  q:quit ")
}

func paneBox(content string, w, h int, focused bool) string {
	if w < 3 {
		w = 3
	}
	if h < 3 {
		h = 3
	}
	st := styles.Border
	if focused {
		st = styles.FocusBorder
	}
	// ponytail: MaxWidth/MaxHeight hard-clamp so over-long content (e.g. a long
	// commit tree) can't grow the box and scroll sibling panes off-screen.
	return st.Width(w - 2).Height(h - 2).MaxWidth(w).MaxHeight(h).Render(content)
}

func (a App) View() string {
	if a.width == 0 || a.height == 0 {
		return "loading…"
	}
	header := a.headerLine()
	bar := a.statusBar()

	bodyH := a.height - 2
	if bodyH < 8 {
		bodyH = 8
	}
	topH := bodyH / 2
	bottomH := bodyH - topH
	leftW := a.width / 2
	rightW := a.width - leftW

	commitH := 6
	statusH := topH - commitH
	if statusH < 3 {
		statusH = 3
	}

	statusPane := paneBox(a.status.view(leftW-2, statusH-2, a.focus == focusStatus), leftW, statusH, a.focus == focusStatus)
	commitPane := paneBox(a.commit.view(leftW-4, commitH-2), leftW, commitH, a.focus == focusCommit)
	leftCol := lipgloss.JoinVertical(lipgloss.Left, statusPane, commitPane)
	diffPane := paneBox(a.diff.view(rightW-2, topH-2), rightW, topH, false)
	top := lipgloss.JoinHorizontal(lipgloss.Top, leftCol, diffPane)
	treePane := paneBox(a.tree.view(a.width-2, bottomH-2, a.focus == focusTree), a.width, bottomH, a.focus == focusTree)

	body := lipgloss.JoinVertical(lipgloss.Left, header, top, treePane, bar)

	if a.overlay != overlayNone {
		return lipgloss.Place(a.width, a.height, lipgloss.Center, lipgloss.Center, a.overlayView())
	}
	return body
}

func (a App) overlayView() string {
	switch a.overlay {
	case overlayHelp:
		return helpOverlay(a.keys)
	case overlayMenu:
		return a.menu.view()
	case overlayConfirm:
		return a.confirm.view()
	case overlayInput:
		return a.input.view()
	case overlayBranches:
		return a.branches.view()
	case overlayRebase:
		return a.rebase.view()
	}
	return ""
}

func short(h string) string {
	if len(h) > 7 {
		return h[:7]
	}
	return h
}
