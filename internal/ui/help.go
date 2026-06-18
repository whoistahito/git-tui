package ui

import (
	"fmt"
	"strings"

	"github.com/tahaamirhosseini/git-tui/internal/ui/keys"
	"github.com/tahaamirhosseini/git-tui/internal/ui/styles"
)

func helpOverlay(km keys.Map) string {
	var b strings.Builder
	b.WriteString(styles.Header.Render("git-tui — keys") + "\n\n")
	for _, bind := range km.HelpEntries() {
		h := bind.Help()
		b.WriteString(fmt.Sprintf("  %-12s %s\n", h.Key, h.Desc))
	}
	b.WriteString("\n" + styles.Dim.Render("? or esc to close"))
	return styles.Overlay.Render(b.String())
}
