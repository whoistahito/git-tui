package git

import (
	"context"
	"strings"
)

// SplitHunks separates a unified diff into its file header (everything up to
// the first @@) and the individual @@ hunk blocks.
func SplitHunks(diff string) (header string, hunks []string) {
	lines := strings.SplitAfter(diff, "\n")
	var hdr, cur strings.Builder
	inHunk := false
	flush := func() {
		if cur.Len() > 0 {
			hunks = append(hunks, cur.String())
			cur.Reset()
		}
	}
	for _, l := range lines {
		if strings.HasPrefix(l, "@@") {
			flush()
			inHunk = true
		}
		if inHunk {
			cur.WriteString(l)
		} else {
			hdr.WriteString(l)
		}
	}
	flush()
	return hdr.String(), hunks
}

// StageHunk applies a single hunk to the index. reverse=true unstages it.
func (r *Repo) StageHunk(ctx context.Context, header, hunk string, reverse bool) error {
	patch := header + hunk
	if !strings.HasSuffix(patch, "\n") {
		patch += "\n"
	}
	args := []string{"apply", "--cached"}
	if reverse {
		args = append(args, "--reverse")
	}
	args = append(args, "-")
	return r.runStdin(ctx, patch, args...)
}
