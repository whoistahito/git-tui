package keys

import "github.com/charmbracelet/bubbles/key"

// Map is the full keymap. Bindings are interpreted per-focus by the app, so a
// few keys (e.g. d, r) intentionally mean different things in different panes.
type Map struct {
	Up, Down            key.Binding
	Tab, ShiftTab       key.Binding
	Stage, ToggleSel    key.Binding
	Collapse, Discard   key.Binding
	Commit, Amend       key.Binding
	Enter, Rebase       key.Binding
	Branch, NewBranch   key.Binding
	Fetch, Pull, Push   key.Binding
	Refresh, Help, Quit key.Binding
	Confirm, Cancel     key.Binding
}

func Default() Map {
	return Map{
		Up:        key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:      key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Tab:       key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next pane")),
		ShiftTab:  key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "prev pane")),
		Stage:     key.NewBinding(key.WithKeys(" "), key.WithHelp("space", "stage/unstage")),
		ToggleSel: key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "toggle commit-select")),
		Collapse:  key.NewBinding(key.WithKeys("z"), key.WithHelp("z", "collapse/expand")),
		Discard:   key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "discard changes")),
		Commit:    key.NewBinding(key.WithKeys("ctrl+s"), key.WithHelp("ctrl+s", "commit")),
		Amend:     key.NewBinding(key.WithKeys("ctrl+a"), key.WithHelp("ctrl+a", "toggle amend")),
		Enter:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "menu / select")),
		Rebase:    key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "interactive rebase")),
		Branch:    key.NewBinding(key.WithKeys("b"), key.WithHelp("b", "branches")),
		NewBranch: key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new branch")),
		Fetch:     key.NewBinding(key.WithKeys("F"), key.WithHelp("F", "fetch")),
		Pull:      key.NewBinding(key.WithKeys("P"), key.WithHelp("P", "pull --ff-only")),
		Push:      key.NewBinding(key.WithKeys("U"), key.WithHelp("U", "push")),
		Refresh:   key.NewBinding(key.WithKeys("ctrl+r"), key.WithHelp("ctrl+r", "refresh")),
		Help:      key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit:      key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),
		Confirm:   key.NewBinding(key.WithKeys("y", "enter"), key.WithHelp("y", "confirm")),
		Cancel:    key.NewBinding(key.WithKeys("esc", "n"), key.WithHelp("esc", "cancel")),
	}
}

// HelpEntries returns the bindings to show in the help overlay, in order.
func (m Map) HelpEntries() []key.Binding {
	return []key.Binding{
		m.Up, m.Down, m.Tab, m.ShiftTab,
		m.Stage, m.ToggleSel, m.Collapse, m.Discard,
		m.Commit, m.Amend,
		m.Enter, m.Rebase,
		m.Branch, m.NewBranch, m.Fetch, m.Pull, m.Push,
		m.Refresh, m.Help, m.Quit,
	}
}
