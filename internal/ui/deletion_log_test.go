// id: ADR-0021

package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rbe/gh-sweep/internal/project"
	"github.com/rbe/gh-sweep/internal/sweep"
)

// quietGH puts a gh stand-in on the PATH that accepts every call.
func quietGH(t *testing.T) {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "gh"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func readDeletionLog(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func TestTheChecklistDeleteWritesOneLogLineForEachDeletedEntry(t *testing.T) {
	quietGH(t)
	path := filepath.Join(t.TempDir(), "deletions.jsonl")
	m := newModel(Options{WantArt: true, WantCache: true, DeletionLog: project.NewDeletionLog(path)})
	m.projects = []project.Project{sampleProject()}
	m.open = 0
	m.confirm.scope = "projects"
	m.projects[0].On = true
	next, cmd := m.beginDelete()
	m = next
	for steps := 0; m.screen == scrWorking && steps < 20; steps++ {
		nm, c := m.Update(cmd())
		m, cmd = nm.(model), c
	}
	lines := readDeletionLog(t, path)
	if m.okArt+m.okCache != 7 || len(lines) != 7 {
		t.Fatalf("deleted %d, lines %d", m.okArt+m.okCache, len(lines))
	}
	joined := strings.Join(lines, "\n")
	for _, want := range []string{
		`"repository":"acme/widgets","kind":"artifact","name":"dist","id":"101","bytes":900000000,"source":"checklist"}`,
		`"kind":"cache","name":"pip-Linux","id":"9","bytes":50000000,"source":"checklist"}`,
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("no %s in\n%s", want, joined)
		}
	}
}

func TestTheChecklistDryRunWritesNoLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "deletions.jsonl")
	m := newModel(Options{WantArt: true, WantCache: true, DryRun: true, DeletionLog: project.NewDeletionLog(path)})
	m.projects = []project.Project{sampleProject()}
	m.open = 0
	m.confirm.scope = "projects"
	m.projects[0].On = true
	next, cmd := m.beginDelete()
	m = next
	for steps := 0; m.screen == scrWorking && steps < 20; steps++ {
		nm, c := m.Update(cmd())
		m, cmd = nm.(model), c
	}
	if lines := readDeletionLog(t, path); len(lines) != 0 {
		t.Fatalf("lines %q", lines)
	}
}

func TestTheActionMenuDeleteWritesALogLineOnlyForADeleteThatWorked(t *testing.T) {
	writes := fakeRuns(t, true)
	path := filepath.Join(t.TempDir(), "deletions.jsonl")
	old := listEntries
	listEntries = func(a sweep.Action, p project.Project, f project.Filter) ([]sweep.Entry, error) {
		entries, err := old(a, p, f)
		for i := range entries {
			id := []string{"1", "2"}[i]
			entries[i].Deletion = &project.Deletion{Repository: p.NWO, Kind: "run", Name: "ci", ID: id}
		}
		return entries, err
	}
	t.Cleanup(func() { listEntries = old })
	m := actionModel(Options{DeletionLog: project.NewDeletionLog(path)}, "acme/widgets")
	m = press(t, m, "m", "enter", "enter", "3", "0", "enter", "d", "y")
	lines := readDeletionLog(t, path)
	if len(*writes) != 1 || len(lines) != 1 || !strings.Contains(lines[0], `"kind":"run","name":"ci","id":"1","source":"checklist"}`) {
		t.Fatalf("writes %v, lines %q, status %q", *writes, lines, m.status)
	}
}
