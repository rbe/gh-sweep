// id: ADR-0004

package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/rbe/gh-sweep/internal/format"
	"github.com/rbe/gh-sweep/internal/gh"
	"github.com/rbe/gh-sweep/internal/project"
)

func TestDeleteOrder(t *testing.T) {
	p := sampleProject()
	m := newModel(Options{WantArt: true, WantCache: true})
	m.projects = []project.Project{p}
	m.open = 0
	m.confirm.scope = "projects"
	m.projects[0].On = true
	jobs := m.buildJobs()
	sortJobs(jobs)
	var ids []string
	for _, j := range jobs {
		ids = append(ids, string(j.kind)+":"+j.id)
	}
	want := []string{"cache:7", "artifact:101", "artifact:100", "cache:8", "cache:9", "artifact:90", "artifact:80"}
	if strings.Join(ids, ",") != strings.Join(want, ",") {
		t.Fatalf("order %v", ids)
	}
}

func TestUISelectsProjectAndGroup(t *testing.T) {
	p := sampleProject()
	p.On = false
	other, err := project.Parse("other/lib")
	if err != nil {
		t.Fatal(err)
	}
	m := newModel(Options{WantArt: true, WantCache: true})
	m.ready = true
	m.projects = []project.Project{p, other}
	m.rebuildProj()
	m.screen = scrProjects
	m.width, m.height = 100, 36
	next, _ := m.Update(teaKey(" "))
	m = next.(model)
	if !m.projects[0].On || m.projects[1].On {
		t.Fatal("space should mark only the current project")
	}
	if !strings.Contains(stripANSI(m.screenText()), "[x]") || !strings.Contains(stripANSI(m.screenText()), "acme/widgets") {
		t.Fatalf("view\n%s", stripANSI(m.screenText()))
	}
	m.enterItems(0)
	next, _ = m.Update(teaKey(" "))
	m = next.(model)
	if !itemOn(m.projects[0], "101") || !itemOn(m.projects[0], "100") || itemOn(m.projects[0], "90") {
		t.Fatal("space on the dist group should select both runs only")
	}
}

func sampleProject() project.Project {
	format.Now = func() time.Time { return time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC) }
	raw := strings.Join([]string{
		"T 4",
		strings.Join([]string{"101", "dist", "900000000", "2026-11-12T12:00:00Z", "0", "main", "500"}, "\x1f"),
		strings.Join([]string{"100", "dist", "600000000", "2026-11-10T12:00:00Z", "0", "release", "499"}, "\x1f"),
		strings.Join([]string{"90", "coverage", "12000000", "2026-10-01T12:00:00Z", "1", "", "0"}, "\x1f"),
		strings.Join([]string{"80", "Weird Name", "2048", "2026-11-14T11:00:00Z", "0", "feat/tabs", "1"}, "\x1f"),
	}, "\n")
	arts, total := gh.ParseArtifacts(raw)
	if total != 4 || len(arts) != 4 {
		panic("parse artifacts")
	}
	caches := gh.ParseCaches(strings.Join([]string{
		strings.Join([]string{"7", "node-Linux-abc", "2000000000", "2026-11-01T00:00:00Z", "refs/heads/main", "2026-11-13T12:00:00Z"}, "\x1f"),
		strings.Join([]string{"8", "node-Linux-abc", "100000000", "2026-10-01T00:00:00Z", "refs/pull/12/merge", "2026-10-02T00:00:00Z"}, "\x1f"),
		strings.Join([]string{"9", "pip-Linux", "50000000", "2026-09-01T00:00:00Z", "refs/heads/main", "2026-09-02T00:00:00Z"}, "\x1f"),
	}, "\n"))
	p := project.Project{Owner: "acme", Name: "widgets", NWO: "acme/widgets", On: true}
	p.Items = append(arts, caches...)
	p.RebuildGroups()
	return p
}

func itemOn(p project.Project, id string) bool {
	for _, it := range p.Items {
		if it.ID == id {
			return it.On
		}
	}
	return false
}

func teaKey(s string) tea.Msg {
	return keyFromString(s)
}

func TestTheSpaceBarOfTheTerminalMarksTheCurrentProject(t *testing.T) {
	m := newModel(Options{WantArt: true, WantCache: true})
	m.ready = true
	m.projects = []project.Project{sampleProject()}
	m.projects[0].On = false
	m.rebuildProj()
	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	if !next.(model).projects[0].On {
		t.Fatal("the space bar should mark the project")
	}
}

func TestAPasteIntoTheAddPromptPutsTheCleanTextInTheField(t *testing.T) {
	m := actionModel(Options{}, "acme/widgets")
	m = press(t, m, "+")
	next, _ := m.Update(tea.PasteMsg{Content: "other/lib\n"})
	m = next.(model)
	if m.screen != scrPrompt || strings.TrimSpace(m.input.Value()) != "other/lib" || len(m.projects) != 1 {
		t.Fatalf("screen %v, value %q, projects %d", m.screen, m.input.Value(), len(m.projects))
	}
	m = press(t, m, "enter")
	if len(m.projects) != 2 || m.projects[1].NWO != "other/lib" {
		t.Fatalf("projects %+v, status %q", m.projects, m.status)
	}
}

func stripANSI(s string) string {
	var b strings.Builder
	esc := false
	for _, r := range s {
		switch {
		case r == 0x1b:
			esc = true
		case esc && (r == 'm' || r == 'h' || r == 'l'):
			esc = false
		case esc:
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func TestDryRunDeleteWorksThroughEveryJobInBatches(t *testing.T) {
	p := sampleProject()
	m := newModel(Options{WantArt: true, WantCache: true, DryRun: true})
	m.projects = []project.Project{p}
	m.open = 0
	m.confirm.scope = "projects"
	m.projects[0].On = true
	m = runDeletes(m.beginDelete())
	if m.screen != scrResult || m.okArt+m.okCache != 7 || len(m.failLines) != 0 {
		t.Fatalf("screen %v ok %d+%d fails %v", m.screen, m.okArt, m.okCache, m.failLines)
	}
	if m.projects[0].ArtN+m.projects[0].CacheN != 0 {
		t.Fatalf("counters %+v", m.projects[0])
	}
}

// A terminal reports shift and ctrl beside space, enter, and the other
// editing keys. The screens treat them as the plain keys, and ctrl works on
// a keyboard layout that is not Latin.
func TestShiftAndCtrlDoNotChangeTheSpaceBarAndTheEditingKeys(t *testing.T) {
	plain := map[tea.KeyPressMsg]string{
		{Code: tea.KeySpace, Mod: tea.ModShift}:            " ",
		{Code: tea.KeySpace, Text: " ", Mod: tea.ModShift}: " ",
		{Code: tea.KeyEnter, Mod: tea.ModShift}:            "enter",
		{Code: tea.KeyBackspace, Mod: tea.ModShift}:        "backspace",
		{Code: tea.KeyEscape, Mod: tea.ModShift}:           "esc",
		{Code: tea.KeyTab, Mod: tea.ModShift}:              "shift+tab",
		{Code: 'g', Text: "G", Mod: tea.ModShift}:          "G",
		{Code: tea.KeyEnter, Mod: tea.ModCtrl}:             "enter",
		{Code: 'm', Mod: tea.ModCtrl}:                      "enter",
		{Code: '[', Mod: tea.ModCtrl}:                      "esc",
		{Code: 'i', Mod: tea.ModCtrl}:                      "tab",
		{Code: 'с', BaseCode: 'c', Mod: tea.ModCtrl}:       "ctrl+c",
		{Code: 'c', BaseCode: 'i', Mod: tea.ModCtrl}:       "ctrl+c",
	}
	for key, want := range plain {
		if got := keyName(key); got != want {
			t.Errorf("%+v is %q, want %q", key, got, want)
		}
	}
}

func TestATextFieldTypesCharactersAndNoNamesOfKeys(t *testing.T) {
	m := press(t, actionModel(Options{}, "acme/widgets"), "+")
	m = press(t, m, "a", "é", "日本", "f1", "ctrl+q", "shift+insert", "ctrl+с", "left", "b", "e\u0301", "home", "c", "end", "+")
	if got := m.input.Value(); got != "caé日be\u0301本+" {
		t.Fatalf("field %q", got)
	}
	if m = press(t, m, "ctrl+u"); m.input.Value() != "" {
		t.Fatalf("field %q after ctrl+u", m.input.Value())
	}
}

// A paste never answers a question, and a list and a filter ignore it.
func TestAPasteChangesNoListNoFilterAndNoQuestion(t *testing.T) {
	writes := fakeRuns(t, false)
	list := actionModel(Options{}, "acme/widgets", "acme/lib")
	strict := itemsModel(t, Options{WantArt: true, WantCache: true})
	strict.screen, strict.confirm.strict, strict.confirm.token = scrConfirm, true, "widgets"
	strict.input = newInput("widgets")
	action := press(t, choose(t, list, "--delete-runs"), "3", "0", "enter", "d")
	typed := list
	typed.projects = append([]project.Project{}, list.projects...)
	typed.projects[0].On, typed.projects[1].On = true, true
	typed = press(t, typed, "m", "enter", "3", "0", "enter", "d")
	if action.act.stage != stageConfirm || typed.act.token == "" {
		t.Fatalf("stage %d, token %q", action.act.stage, typed.act.token)
	}
	for name, m := range map[string]model{
		"list": list, "filter": press(t, list, "/"), "typed name": strict,
		"question of an action": action, "typed word of an action": typed,
	} {
		for _, text := range []string{" ", "y", "d", "widgets", typed.act.token} {
			next, cmd := m.Update(tea.PasteMsg{Content: text})
			if after := next.(model); cmd != nil || after.screenText() != m.screenText() {
				t.Errorf("%s: a paste of %q changes the screen to\n%s", name, text, stripANSI(after.screenText()))
			}
		}
	}
	if len(*writes) != 0 {
		t.Fatalf("writes %v", *writes)
	}
}

func TestTheTerminalReportsTheLatinLetterOfAKey(t *testing.T) {
	if !newModel(Options{}).View().KeyboardEnhancements.ReportAlternateKeys {
		t.Fatal("ctrl+c needs the Latin letter on a keyboard layout that is not Latin")
	}
}
