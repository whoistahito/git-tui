package git

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiffUnstaged(t *testing.T) {
	r := tempRepo(t)
	ctx := context.Background()
	os.WriteFile(filepath.Join(r.Dir, "a.txt"), []byte("one\ntwo\n"), 0o644)
	d, err := r.Diff(ctx, "a.txt", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(d, "+two") {
		t.Fatalf("diff missing addition: %q", d)
	}
}
