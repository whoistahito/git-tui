package ui

import "github.com/tahaamirhosseini/git-tui/internal/ui/styles"

type confirmModel struct {
	prompt string
}

func (c *confirmModel) view() string {
	body := styles.Header.Render("Confirm") + "\n\n" +
		c.prompt + "\n\n" +
		styles.Dim.Render("y/enter confirm · esc/n cancel")
	return styles.Overlay.Render(body)
}
