// id: ADR-0020

package project

import (
	"testing"
	"time"
)

func TestSelectPackageVersionsKeepsTheUntaggedVersionsOfTheBuildOfAStayingVersion(t *testing.T) {
	day := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	at := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	versions := []PackageVersion{
		{ID: "5", Tags: []string{"latest"}, Created: at("2026-11-20T10:00:00Z")},
		{ID: "4", Created: at("2026-11-20T09:52:00Z")},
		{ID: "3", Created: at("2026-11-20T09:40:00Z")},
		{ID: "2", Tags: []string{"1.0"}, Created: at("2026-10-01T00:00:00Z")},
		{ID: "1", Created: at("2026-10-01T00:01:00Z")},
	}
	ids := func(vs []PackageVersion) string {
		s := ""
		for _, v := range vs {
			s += v.ID
		}
		return s
	}
	if got := ids(SelectPackageVersions(versions, Filter{}, day)); got != "312" {
		t.Fatalf("keep 0 selects %q", got)
	}
	if got := ids(SelectPackageVersions(versions, Filter{Untagged: true}, day)); got != "3" {
		t.Fatalf("untagged selects %q", got)
	}
	current = DefaultPreferences()
	current.ImageBuildMinutes = 30
	t.Cleanup(func() { current = DefaultPreferences() })
	if got := ids(SelectPackageVersions(versions, Filter{}, day)); got != "12" {
		t.Fatalf("a window of 30 minutes selects %q", got)
	}
}

func TestSelectArtifactsKeepsTheNewestOfEachNameAndSkipsCaches(t *testing.T) {
	day := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	items := []Item{
		{Kind: "artifact", ID: "1", Name: "dist", When: day.AddDate(0, 0, -10)},
		{Kind: "artifact", ID: "2", Name: "dist", When: day.AddDate(0, 0, -2)},
		{Kind: "artifact", ID: "3", Name: "logs", When: day.AddDate(0, 0, -20)},
		{Kind: "cache", ID: "4", Name: "dist", When: day.AddDate(0, 0, -30)},
	}
	got := ""
	for _, it := range SelectArtifacts(items, Filter{Keep: 1}, day) {
		got += it.ID
	}
	if got != "1" {
		t.Fatalf("keep 1 selects %q", got)
	}
	got = ""
	for _, it := range SelectArtifacts(items, Filter{OlderThan: 5}, day) {
		got += it.ID
	}
	if got != "13" {
		t.Fatalf("older than 5 days selects %q", got)
	}
}
