package styles

import "github.com/charmbracelet/lipgloss"

var (
	Border      = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("240"))
	FocusBorder = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("205"))
	Header      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	Staged      = lipgloss.NewStyle().Foreground(lipgloss.Color("78"))
	Unstaged    = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	Conflict    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	Dim         = lipgloss.NewStyle().Foreground(lipgloss.Color("242"))
	Selected    = lipgloss.NewStyle().Background(lipgloss.Color("236")).Bold(true)
	ErrBar      = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	Overlay     = lipgloss.NewStyle().Border(lipgloss.DoubleBorder()).BorderForeground(lipgloss.Color("205")).Padding(0, 1)

	// Diff line colorers.
	DiffAdd = lipgloss.NewStyle().Foreground(lipgloss.Color("78"))
	DiffDel = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	DiffHunk = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
)
