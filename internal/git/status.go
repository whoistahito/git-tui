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
			changes = append(changes, mkChange(f[1], strings.Join(f[8:], " "), ""))
		case '2': // rename/copy: an extra <score> field precedes the path at f[9]
			f := strings.Fields(rec)
			if len(f) < 10 {
				return nil, fmt.Errorf("bad rename record: %q", rec)
			}
			path := strings.Join(f[9:], " ")
			orig := ""
			if i+1 < len(tokens) {
				orig = tokens[i+1]
				i++
			}
			changes = append(changes, mkChange(f[1], path, orig))
		case 'u': // unmerged (conflict)
			f := strings.Fields(rec)
			if len(f) < 11 {
				return nil, fmt.Errorf("bad unmerged record: %q", rec)
			}
			c := mkChange(f[1], strings.Join(f[10:], " "), "")
			c.Conflict = true
			changes = append(changes, c)
		case '?': // untracked
			changes = append(changes, FileChange{
				Path: strings.TrimSpace(rec[1:]), Untracked: true, Unstaged: true, Index: '.', Worktree: '?',
			})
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
