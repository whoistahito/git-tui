package git

import "testing"

func TestParseLog(t *testing.T) {
	const US = "\x1f"
	const RS = "\x1e"
	fixture := "a1b2c3" + US + "d4e5f6" + US + "Taha" + US + "t@t.t" + US + "1700000000" + US + "HEAD -> main, origin/main" + US + "Fix focus" + RS +
		"d4e5f6" + US + "" + US + "Taha" + US + "t@t.t" + US + "1699990000" + US + "" + US + "Initial commit" + RS
	got, err := parseLog(fixture)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 commits, got %d", len(got))
	}
	if got[0].Hash != "a1b2c3" || got[0].Subject != "Fix focus" || got[0].AuthorName != "Taha" {
		t.Errorf("c0 wrong: %+v", got[0])
	}
	if len(got[0].Parents) != 1 || got[0].Parents[0] != "d4e5f6" {
		t.Errorf("c0 parents wrong: %+v", got[0].Parents)
	}
	if len(got[0].Refs) != 2 || got[0].Refs[0] != "HEAD -> main" {
		t.Errorf("c0 refs wrong: %+v", got[0].Refs)
	}
	if len(got[1].Parents) != 0 {
		t.Errorf("c1 should be root: %+v", got[1].Parents)
	}
}
