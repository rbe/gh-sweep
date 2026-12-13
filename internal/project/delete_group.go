package project

import (
	"fmt"
	"time"
)

// DeleteGroup is one part of a delete that the confirm screen shows on its
// own line: the person confirms or skips the whole part.
type DeleteGroup int

// The delete groups, in the order of the confirm screen.
const (
	// GroupExpired is an expired artifact. It cannot be downloaded and still
	// uses quota.
	GroupExpired DeleteGroup = iota
	// GroupOld is an active artifact older than the old days of the
	// preferences.
	GroupOld
	// GroupOther is every other entry: a newer active artifact or a cache.
	GroupOther
)

// DeleteGroups are the groups in the order of the confirm screen.
var DeleteGroups = []DeleteGroup{GroupExpired, GroupOld, GroupOther}

// DeleteGroupOf gives the group of an item at the time now.
func DeleteGroupOf(it Item, now time.Time) DeleteGroup {
	switch {
	case it.Kind == Artifact && it.Expired:
		return GroupExpired
	case it.Old(now):
		return GroupOld
	}
	return GroupOther
}

// Title is the text of the group on the confirm screen. The title of the
// old group names the old days of the preferences in force.
func (g DeleteGroup) Title() string {
	switch g {
	case GroupExpired:
		return "Expired artifacts"
	case GroupOld:
		return fmt.Sprintf("Active artifacts older than %d days", Prefs().OldArtifactDays)
	}
	return "Other checked entries"
}
