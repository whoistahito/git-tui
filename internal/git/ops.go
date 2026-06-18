package git

import "context"

func (r *Repo) Stage(ctx context.Context, paths ...string) error {
	args := append([]string{"add", "--"}, paths...)
	_, err := r.run(ctx, args...)
	return err
}

func (r *Repo) Unstage(ctx context.Context, paths ...string) error {
	args := append([]string{"reset", "-q", "HEAD", "--"}, paths...)
	_, err := r.run(ctx, args...)
	return err
}

// Discard reverts worktree changes for tracked files (does not delete untracked).
func (r *Repo) Discard(ctx context.Context, paths ...string) error {
	args := append([]string{"checkout", "--"}, paths...)
	_, err := r.run(ctx, args...)
	return err
}

// Commit commits the given staged paths (or all staged if paths is empty).
func (r *Repo) Commit(ctx context.Context, message string, amend bool, paths ...string) error {
	args := []string{"commit", "-m", message}
	if amend {
		args = []string{"commit", "--amend", "-m", message}
	}
	if len(paths) > 0 {
		args = append(args, "--")
		args = append(args, paths...)
	}
	_, err := r.run(ctx, args...)
	return err
}

// UndoLastCommit soft-resets HEAD~1, keeping changes staged.
func (r *Repo) UndoLastCommit(ctx context.Context) error {
	_, err := r.run(ctx, "reset", "--soft", "HEAD~1")
	return err
}

// Revert creates a commit that undoes the given commit (no editor).
func (r *Repo) Revert(ctx context.Context, hash string) error {
	_, err := r.run(ctx, "revert", "--no-edit", hash)
	return err
}

// Reset moves the branch to hash. mode is soft|mixed|hard.
func (r *Repo) Reset(ctx context.Context, mode, hash string) error {
	_, err := r.run(ctx, "reset", "--"+mode, hash)
	return err
}
