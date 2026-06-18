package git

import (
	"context"
	"strings"
	"testing"
)

func TestRunCapturesStdout(t *testing.T) {
	r := New(".")
	out, err := r.run(context.Background(), "version")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(out, "git version") {
		t.Fatalf("expected git version output, got %q", out)
	}
}
