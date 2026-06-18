package git

import (
	"context"
	"sort"
	"strings"
)

func (r *Repo) CurrentBranch(ctx context.Context) (string, error) {
	out, err := r.run(ctx, "rev-parse", "--abbrev-ref", "HEAD")
	return strings.TrimSpace(out), err
}

// Branches returns local branch names, sorted.
func (r *Repo) Branches(ctx context.Context) ([]string, error) {
	out, err := r.run(ctx, "for-each-ref", "--format=%(refname:short)", "refs/heads/")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			names = append(names, l)
		}
	}
	sort.Strings(names)
	return names, nil
}

// AheadBehind returns commits ahead/behind the upstream, or (0,0) if no upstream.
func (r *Repo) AheadBehind(ctx context.Context) (ahead, behind int, _ error) {
	out, err := r.run(ctx, "rev-list", "--left-right", "--count", "@{upstream}...HEAD")
	if err != nil {
		return 0, 0, nil // no upstream configured — not an error for the UI
	}
	f := strings.Fields(out)
	if len(f) == 2 {
		behind = atoi(f[0])
		ahead = atoi(f[1])
	}
	return ahead, behind, nil
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func (r *Repo) Checkout(ctx context.Context, ref string) error {
	_, err := r.run(ctx, "checkout", ref)
	return err
}

func (r *Repo) CreateBranch(ctx context.Context, name string, checkout bool) error {
	if checkout {
		_, err := r.run(ctx, "checkout", "-b", name)
		return err
	}
	_, err := r.run(ctx, "branch", name)
	return err
}

func (r *Repo) DeleteBranch(ctx context.Context, name string, force bool) error {
	flag := "-d"
	if force {
		flag = "-D"
	}
	_, err := r.run(ctx, "branch", flag, name)
	return err
}

func (r *Repo) Fetch(ctx context.Context) error {
	_, err := r.run(ctx, "fetch", "--all", "--prune")
	return err
}

func (r *Repo) Pull(ctx context.Context) error {
	_, err := r.run(ctx, "pull", "--ff-only")
	return err
}

func (r *Repo) Push(ctx context.Context, force bool) error {
	args := []string{"push"}
	if force {
		args = append(args, "--force-with-lease")
	}
	_, err := r.run(ctx, args...)
	return err
}
