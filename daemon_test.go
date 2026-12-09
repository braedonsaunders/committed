package main

import (
	"testing"

	"most-active-github-users-counter/github"
)

func TestCohortSizeScalesWithPopulation(t *testing.T) {
	for total, want := range map[int]int{2953: 1000, 274859: 1000, 351339: 1250, 582508: 2000, 1250118: 4500, 1984261: 7250, 9e6: 10000} {
		if got := cohortSizeFor(total); got != want {
			t.Errorf("cohortSizeFor(%d) = %d, want %d", total, got, want)
		}
	}
	if !undersized(&cohort{TotalUserCount: 1984261, Users: make([]github.Profile, 1000)}) || undersized(&cohort{TotalUserCount: 355, Users: make([]github.Profile, 340)}) {
		t.Error("undersized")
	}
}
