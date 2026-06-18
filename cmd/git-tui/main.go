package main

import (
	"fmt"
	"os"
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
	fmt.Println("git-tui: scaffold ok")
	return nil
}

// runEditorHelper is implemented in M8; stub for now.
func runEditorHelper(kind, path string) error { return nil }
