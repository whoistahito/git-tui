package git

// GraphRow pairs a commit with its rendering lane.
type GraphRow struct {
	Commit Commit
	Lane   int
}

// AssignLanes does a simple top-down lane assignment: each commit takes the
// lane reserved by its first child (or a fresh lane). Additional parents of a
// merge reserve new lanes. Good enough for the MVP's mostly-linear histories.
func AssignLanes(commits []Commit) []GraphRow {
	rows := make([]GraphRow, len(commits))
	reserved := map[string]int{} // hash -> lane reserved by an already-seen child
	used := map[int]bool{}

	freeLane := func() int {
		for l := 0; ; l++ {
			if !used[l] {
				return l
			}
		}
	}

	for i, c := range commits {
		lane, ok := reserved[c.Hash]
		if !ok {
			lane = freeLane()
		}
		used[lane] = true
		delete(reserved, c.Hash)
		rows[i] = GraphRow{Commit: c, Lane: lane}

		for j, p := range c.Parents {
			if _, seen := reserved[p]; seen {
				continue
			}
			if j == 0 {
				reserved[p] = lane
			} else {
				reserved[p] = freeLane()
				used[reserved[p]] = true
			}
		}
		if !laneStillReserved(reserved, lane) {
			used[lane] = false
		}
	}
	return rows
}

func laneStillReserved(reserved map[string]int, lane int) bool {
	for _, l := range reserved {
		if l == lane {
			return true
		}
	}
	return false
}
