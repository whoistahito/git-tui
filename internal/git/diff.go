package git

import "context"

// Diff returns the unified diff for a path. staged=true diffs the index vs HEAD,
// staged=false diffs the worktree vs index.
func (r *Repo) Diff(ctx context.Context, path string, staged bool) (string, error) {
	args := []string{"diff"}
	if staged {
		args = append(args, "--cached")
	}
	args = append(args, "--", path)
	return r.run(ctx, args...)
}

// CommitDiff returns the diff a commit introduced.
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
