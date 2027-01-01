// id: ADR-0023
// id: ADR-0019

package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/rbe/gh-sweep/internal/format"
	"github.com/rbe/gh-sweep/internal/project"
)

// groupProject is acme/widgets at 2026-11-14 with one expired artifact of
// 1000 bytes, one active artifact of 2000 bytes from 2026-10-01 (older than
// 5 days), one active artifact of 300 bytes from 2026-11-13, and one cache
// of 40 bytes. Every item is checked.
func groupProject(name string) project.Project {
	format.Now = func() time.Time { return time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC) }
	day := func(s string) time.Time {
		t, err := time.Parse("2006-01-02", s)
		if err != nil {
			panic(err)
		}
		return t
	}
	p := project.Project{Owner: "acme", Name: name, NWO: "acme/" + name, On: true, Scanned: true}
	p.Items = []project.Item{
		{Kind: project.Artifact, ID: "1", Name: "coverage", Size: 1000, When: day("2026-09-01"), Expired: true, On: true},
		{Kind: project.Artifact, ID: "2", Name: "dist", Size: 2000, When: day("2026-10-01"), On: true},
		{Kind: project.Artifact, ID: "3", Name: "dist", Size: 300, When: day("2026-11-13"), On: true},
		{Kind: project.Cache, ID: "4", Name: "node", Size: 40, When: day("2026-11-01"), On: true},
	}
	p.RebuildGroups()
	p.Recompute()
	return p
}

// readyModel is a model that has finished loading, on a wide screen.
func readyModel(o Options) model {
	m := newModel(o)
	m.ready = true
	m.width, m.height = 160, 40
	return m
}

func itemsModel(t *testing.T, o Options) model {
	t.Helper()
	restorePreferences(t)
	m := readyModel(o)
	m.projects = []project.Project{groupProject("widgets")}
	m.open = 0
	next, _ := m.startItemDelete()
	return next
}

// confirmAndRun presses the key and runs the delete commands until the
// working screen is gone.
func confirmAndRun(t *testing.T, m model, key string) model {
	t.Helper()
	next, cmd := m.Update(teaKey(key))
	return runDeletes(next.(model), cmd)
}

// runDeletes runs the delete commands until the working screen is gone.
func runDeletes(m model, cmd tea.Cmd) model {
	for steps := 0; m.screen == scrWorking && steps < 20; steps++ {
		nm, c := m.Update(cmd())
		m, cmd = nm.(model), c
	}
	return m
}

// remains gives the item and true when the project still lists it and it is
// not deleted. A deleted item is dead or gone after the list is rebuilt.
func remains(p project.Project, id string) (project.Item, bool) {
	for _, it := range p.Items {
		if it.ID == id {
			return it, !it.Dead
		}
	}
	return project.Item{}, false
}

func TestConfirmScreenShowsTheRepositoryAndOneLineForEachGroupInRealAndDryRuns(t *testing.T) {
	for _, dry := range []bool{false, true} {
		m := itemsModel(t, Options{WantArt: true, WantCache: true, DryRun: dry})
		view := stripANSI(m.screenText())
		for _, want := range []string{
			"acme/widgets    3 artifacts    1 caches    3.3 KB",
			"[x] Expired artifacts",
			"[x] Active artifacts older than 5 days",
			"[x] Other checked entries",
			"Total  4   3.3 KB",
		} {
			if !strings.Contains(view, want) {
				t.Fatalf("dry %v: no %q in\n%s", dry, want, view)
			}
		}
		if got := strings.Contains(view, "Dry run: nothing will be deleted."); got != dry {
			t.Fatalf("dry %v: dry run text %v", dry, got)
		}
		counts := []int{m.confirm.groups[0].count, m.confirm.groups[1].count, m.confirm.groups[2].count}
		bytes := []int64{m.confirm.groups[0].bytes, m.confirm.groups[1].bytes, m.confirm.groups[2].bytes}
		if counts[0] != 1 || counts[1] != 1 || counts[2] != 2 || bytes[0] != 1000 || bytes[1] != 2000 || bytes[2] != 340 {
			t.Fatalf("counts %v, bytes %v", counts, bytes)
		}
	}
}

func TestASkippedGroupIsNotDeletedAndItsEntriesAreUnchecked(t *testing.T) {
	m := itemsModel(t, Options{WantArt: true, WantCache: true, DryRun: true})
	m = press(t, m, "down", " ")
	view := stripANSI(m.screenText())
	if !strings.Contains(view, "[ ] Active artifacts older than 5 days") || !strings.Contains(view, "skip") ||
		!strings.Contains(view, "Total  3   1.3 KB") || !strings.Contains(view, "1 of 4 entries are skipped") {
		t.Fatalf("view\n%s", view)
	}
	m = confirmAndRun(t, m, "y")
	p := m.projects[0]
	old, kept := remains(p, "2")
	if m.screen != scrResult || !kept || old.On {
		t.Fatalf("screen %v, old artifact kept %v, checked %v", m.screen, kept, old.On)
	}
	for _, id := range []string{"1", "3", "4"} {
		if _, kept := remains(p, id); kept {
			t.Fatalf("item %s was not deleted", id)
		}
	}
	if m.okArt != 2 || m.okCache != 1 {
		t.Fatalf("deleted %d artifacts and %d caches", m.okArt, m.okCache)
	}
}

func TestEscAfterSkippingAGroupLeavesTheSelectionAsItWas(t *testing.T) {
	m := itemsModel(t, Options{WantArt: true, WantCache: true, DryRun: true})
	m = press(t, m, "down", " ", "esc")
	if m.screen != scrItems {
		t.Fatalf("screen %v", m.screen)
	}
	for _, it := range m.projects[0].Items {
		if !it.On || it.Dead {
			t.Fatalf("item %s changed: checked %v, dead %v", it.ID, it.On, it.Dead)
		}
	}
}

func TestADeleteWithEveryGroupSkippedDeletesNothing(t *testing.T) {
	m := itemsModel(t, Options{WantArt: true, WantCache: true})
	m = press(t, m, " ", "down", " ", "down", " ")
	next, cmd := m.Update(teaKey("y"))
	m = next.(model)
	if cmd != nil || m.screen != scrConfirm || !strings.Contains(m.status, "Every group is skipped") {
		t.Fatalf("screen %v, status %q", m.screen, m.status)
	}
	if !strings.Contains(stripANSI(m.screenText()), "Total  0   0 B") {
		t.Fatalf("view\n%s", stripANSI(m.screenText()))
	}
}

func TestTheTypedConfirmationFollowsTheGroupsThatAreConfirmed(t *testing.T) {
	restorePreferences(t)
	prefs := project.DefaultPreferences()
	prefs.ConfirmEntries = 2
	if err := project.UsePreferences(prefs); err != nil {
		t.Fatal(err)
	}
	m := readyModel(Options{WantArt: true, WantCache: true, DryRun: true})
	m.projects = []project.Project{groupProject("widgets")}
	m.open = 0
	m, _ = m.startItemDelete()
	if !m.confirm.strict || !strings.Contains(stripANSI(m.screenText()), "Type widgets to confirm") {
		t.Fatalf("4 entries need the name: strict %v", m.confirm.strict)
	}
	// Skip the other group (2 entries): 2 entries stay, which is not more than 2.
	m = press(t, m, "down", "down", " ")
	if m.confirm.strict || !strings.Contains(stripANSI(m.screenText()), "y   finish the dry run") {
		t.Fatalf("2 confirmed entries need no name: strict %v\n%s", m.confirm.strict, stripANSI(m.screenText()))
	}
	m = press(t, m, " ")
	if !m.confirm.strict {
		t.Fatal("confirming the group again must ask for the name again")
	}
	next, cmd := m.Update(teaKey("enter"))
	m = next.(model)
	if cmd != nil || m.screen != scrConfirm || !strings.Contains(m.status, "Type widgets to confirm") {
		t.Fatalf("screen %v, status %q", m.screen, m.status)
	}
	m = press(t, m, "w", "i", "d", "g", "e", "t", "s")
	m = confirmAndRun(t, m, "enter")
	if m.screen != scrResult || m.okArt+m.okCache != 4 {
		t.Fatalf("screen %v, deleted %d", m.screen, m.okArt+m.okCache)
	}
}

func TestSeveralRepositoriesNeedWipeAndASkippedGroupSpansThem(t *testing.T) {
	restorePreferences(t)
	m := readyModel(Options{WantArt: true, WantCache: true, DryRun: true})
	m.projects = []project.Project{groupProject("widgets"), groupProject("tools")}
	m.rebuildProj()
	m, _ = m.beginWipe()
	view := stripANSI(m.screenText())
	if !m.confirm.strict || m.confirm.token != "wipe" || !strings.Contains(view, "acme/widgets") ||
		!strings.Contains(view, "acme/tools") || m.confirm.groups[2].count != 4 {
		t.Fatalf("strict %v, token %q, groups %+v\n%s", m.confirm.strict, m.confirm.token, m.confirm.groups, view)
	}
	m = press(t, m, "down", "down", " ")
	m = press(t, m, "w", "i", "p", "e")
	m = confirmAndRun(t, m, "enter")
	for _, p := range m.projects {
		_, one := remains(p, "1")
		_, two := remains(p, "2")
		_, three := remains(p, "3")
		_, four := remains(p, "4")
		if one || two || !three || !four {
			t.Fatalf("%s: items %v", p.NWO, p.Items)
		}
	}
}

func TestUpDownAndJKMoveTheGroupCursorAndWrapAround(t *testing.T) {
	m := itemsModel(t, Options{WantArt: true, WantCache: true, DryRun: true})
	prefs := project.DefaultPreferences()
	prefs.ConfirmEntries = 100
	if err := project.UsePreferences(prefs); err != nil {
		t.Fatal(err)
	}
	m.confirm.strict = false
	m = press(t, m, "up")
	if m.confirm.cursor != 2 {
		t.Fatalf("up from the first group gives %d", m.confirm.cursor)
	}
	m = press(t, m, "j", "k", "k")
	if m.confirm.cursor != 1 {
		t.Fatalf("cursor %d", m.confirm.cursor)
	}
	m = press(t, m, "down", "down")
	if m.confirm.cursor != 0 {
		t.Fatalf("down wraps to %d", m.confirm.cursor)
	}
}

func TestAPasteOfYOnTheYesNoQuestionDeletesNothing(t *testing.T) {
	m := itemsModel(t, Options{WantArt: true, WantCache: true, DryRun: true})
	if m.confirm.strict {
		t.Fatal("this delete should ask y/n")
	}
	next, cmd := m.Update(tea.PasteMsg{Content: "y"})
	m = next.(model)
	if cmd != nil || m.screen != scrConfirm || len(m.jobs) != 0 {
		t.Fatalf("screen %v, jobs %d", m.screen, len(m.jobs))
	}
}

func TestGroupKeysDoNothingWhenThereIsNoGroup(t *testing.T) {
	m := readyModel(Options{DryRun: true})
	m.screen = scrConfirm
	m = press(t, m, "up", "down", " ")
	if len(m.confirm.groups) != 0 || m.confirm.cursor != 0 {
		t.Fatalf("groups %v, cursor %d", m.confirm.groups, m.confirm.cursor)
	}
}

func TestASkipClearsOnlyTheProjectsTheDeleteReaches(t *testing.T) {
	m := readyModel(Options{WantArt: true, WantCache: true, DryRun: true})
	other := groupProject("tools")
	other.On = false
	m.projects = []project.Project{groupProject("widgets"), other}
	m.open = 0
	m, _ = m.startItemDelete()
	m = press(t, m, "down", " ")
	m = confirmAndRun(t, m, "y")
	if old, kept := remains(m.projects[1], "2"); !kept || !old.On {
		t.Fatalf("the other project changed: kept %v, checked %v", kept, old.On)
	}
}
