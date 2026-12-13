// id: ADR-0021

package sweep

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rbe/gh-sweep/internal/project"
)

func TestApplyRecordsOnlyTheEntriesThatDeletedSomething(t *testing.T) {
	path := filepath.Join(t.TempDir(), "deletions.jsonl")
	log := project.NewDeletionLog(path)
	ok := deleting("a/b", "run", "ci", "1", 0, func(bool) string { return "one" }, func() error { return nil })
	failing := deleting("a/b", "run", "ci", "2", 0, func(bool) string { return "two" }, func() error { return os.ErrPermission })
	plain := counted(func(bool) string { return "three" }, 0, func() error { return nil })
	_, _, err := Apply([]Entry{ok, plain, failing}, false, log, "--delete-runs")
	if err == nil {
		t.Fatal("the failed write gave no error")
	}
	data, _ := os.ReadFile(path)
	if n := strings.Count(string(data), "\n"); n != 1 || !strings.Contains(string(data), `"id":"1","source":"--delete-runs"}`) {
		t.Fatalf("log\n%s", data)
	}
	if _, _, err := Apply([]Entry{ok}, true, log, "--delete-runs"); err != nil {
		t.Fatal(err)
	}
	if data2, _ := os.ReadFile(path); string(data2) != string(data) {
		t.Fatalf("a dry run wrote\n%s", data2)
	}
}

func TestAReleaseWithNoNameIsLoggedByItsTag(t *testing.T) {
	if releaseName(project.Release{Tag: "v1"}) != "v1" || releaseName(project.Release{Name: "One", Tag: "v1"}) != "One" {
		t.Fatal("wrong release name")
	}
}
