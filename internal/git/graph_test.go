package git

import "testing"

func TestGraphLinear(t *testing.T) {
	commits := []Commit{
		{Hash: "c", Parents: []string{"b"}},
		{Hash: "b", Parents: []string{"a"}},
		{Hash: "a", Parents: nil},
	}
	rows := AssignLanes(commits)
	for i, row := range rows {
		if row.Lane != 0 {
			t.Errorf("row %d expected lane 0, got %d", i, row.Lane)
		}
	}
}

func TestGraphMerge(t *testing.T) {
	commits := []Commit{
		{Hash: "m", Parents: []string{"a", "b"}}, // merge
		{Hash: "b", Parents: []string{"a"}},      // feature commit
		{Hash: "a", Parents: nil},
	}
	rows := AssignLanes(commits)
	if rows[0].Lane != 0 {
		t.Errorf("merge should be lane 0, got %d", rows[0].Lane)
	}
	if rows[1].Lane == 0 {
		t.Errorf("feature commit expected non-zero lane, got %d", rows[1].Lane)
	}
}
