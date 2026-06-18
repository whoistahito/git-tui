package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/tahaamirhosseini/git-tui/internal/git"
	"github.com/tahaamirhosseini/git-tui/internal/ui"
)

func main() {
	// Hidden helper subcommands used as git's editor during rebase.
	if len(os.Args) > 2 {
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
	repo := git.New(".")
	if _, err := repo.CurrentBranch(context.Background()); err != nil {
		return fmt.Errorf("not a git repository (or git not found): %w", err)
	}
	p := tea.NewProgram(ui.NewApp(repo), tea.WithAltScreen())
	_, err := p.Run()
	return err
}

// runEditorHelper is invoked when git calls us as GIT_SEQUENCE_EDITOR or
// GIT_EDITOR during an interactive rebase. gitFile is the file git wants edited.
func runEditorHelper(kind, gitFile string) error {
	switch kind {
	case "__rebase-todo":
		data, err := os.ReadFile(os.Getenv("GITTUI_TODO"))
		if err != nil {
			return err
		}
		return os.WriteFile(gitFile, data, 0o600)
	case "__commit-msg":
		msgPath := os.Getenv("GITTUI_MSG")
		if msgPath == "" {
			return nil // keep git's default message
		}
		prepared, err := os.ReadFile(msgPath)
		if err != nil || len(prepared) == 0 {
			return nil
		}
		return applyPreparedMessage(gitFile, string(prepared))
	}
	return nil
}

// applyPreparedMessage replaces git's commit-message file with the first
// prepared message block (MVP: one reword/squash message per rebase invocation).
func applyPreparedMessage(gitFile, prepared string) error {
	for _, block := range strings.Split(prepared, "\x02") {
		block = strings.TrimSpace(block)
		if !strings.HasPrefix(block, "\x01") {
			continue
		}
		nl := strings.IndexByte(block, '\n')
		if nl < 0 {
			continue
		}
		body := strings.TrimSpace(block[nl+1:])
		return os.WriteFile(gitFile, []byte(body+"\n"), 0o600)
	}
	return nil
}
