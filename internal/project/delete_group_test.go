// id: ADR-0023

package project

import (
	"testing"
	"time"
)

func TestDeleteGroupOfSortsExpiredThenOldThenTheRest(t *testing.T) {
	now := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	old := now.AddDate(0, 0, -6)
	fresh := now.AddDate(0, 0, -4)
	for name, tc := range map[string]struct {
		it   Item
		want DeleteGroup
	}{
		"an expired artifact, also when old": {Item{Kind: Artifact, Expired: true, When: old}, GroupExpired},
		"an active old artifact":             {Item{Kind: Artifact, When: old}, GroupOld},
		"an active new artifact":             {Item{Kind: Artifact, When: fresh}, GroupOther},
		"a cache, also when old":             {Item{Kind: Cache, When: old}, GroupOther},
		"an artifact with no time":           {Item{Kind: Artifact}, GroupOther},
	} {
		if got := DeleteGroupOf(tc.it, now); got != tc.want {
			t.Errorf("%s: group %d, want %d", name, got, tc.want)
		}
	}
}

func TestTheOldGroupTitleNamesTheOldDaysOfThePreferences(t *testing.T) {
	prefs := DefaultPreferences()
	prefs.OldArtifactDays = 12
	usePreferences(t, prefs)
	if got := GroupOld.Title(); got != "Active artifacts older than 12 days" {
		t.Fatalf("title %q", got)
	}
	if GroupExpired.Title() != "Expired artifacts" || GroupOther.Title() != "Other checked entries" {
		t.Fatal("wrong titles")
	}
}
