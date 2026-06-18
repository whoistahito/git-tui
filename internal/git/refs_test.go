package git

import (
	"context"
	"testing"
)

func TestCurrentBranch(t *testing.T) {
	r := tempRepo(t)
	br, err := r.CurrentBranch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if br != "main" && br != "master" {
		t.Fatalf("unexpected branch %q", br)
	}
}

func TestBranches(t *testing.T) {
	r := tempRepo(t)
	ctx := context.Background()
	r.run(ctx, "branch", "feature")
	got, err := r.Branches(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 branches, got %v", got)
	}
}

func TestCheckoutCreate(t *testing.T) {
	r := tempRepo(t)
	ctx := context.Background()
	if err := r.CreateBranch(ctx, "feat", true); err != nil {
		t.Fatal(err)
	}
	br, _ := r.CurrentBranch(ctx)
	if br != "feat" {
		t.Fatalf("expected feat, got %s", br)
	}
}
