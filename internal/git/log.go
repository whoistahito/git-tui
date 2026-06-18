package git

import (
	"context"
	"strconv"
	"strings"
	"time"
)

type Commit struct {
	Hash        string
	Parents     []string
	AuthorName  string
	AuthorEmail string
	When        time.Time
	Refs        []string
	Subject     string
}

const logFormat = "%H%x1f%P%x1f%an%x1f%ae%x1f%at%x1f%D%x1f%s%x1e"

func (r *Repo) Log(ctx context.Context, max int) ([]Commit, error) {
	out, err := r.run(ctx, "log", "--format="+logFormat, "-n", strconv.Itoa(max))
	if err != nil {
		return nil, err
	}
	return parseLog(out)
}

func parseLog(out string) ([]Commit, error) {
	var commits []Commit
	for _, rec := range strings.Split(out, "\x1e") {
		rec = strings.Trim(rec, "\n")
		if rec == "" {
			continue
		}
		f := strings.Split(rec, "\x1f")
		if len(f) < 7 {
			continue
		}
		var parents []string
		if strings.TrimSpace(f[1]) != "" {
			parents = strings.Fields(f[1])
		}
		var refs []string
		if strings.TrimSpace(f[5]) != "" {
			for _, ref := range strings.Split(f[5], ",") {
				refs = append(refs, strings.TrimSpace(ref))
			}
		}
		sec, _ := strconv.ParseInt(f[4], 10, 64)
		commits = append(commits, Commit{
			Hash:        f[0],
			Parents:     parents,
			AuthorName:  f[2],
			AuthorEmail: f[3],
			When:        time.Unix(sec, 0),
			Refs:        refs,
			Subject:     f[6],
		})
	}
	return commits, nil
}

func splitLines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		out = append(out, l)
	}
	return out
}
