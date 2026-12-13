// id: ADR-0021

package project

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// logAt gives a deletion log whose clock stands at the given time.
func logAt(path string, now time.Time) *DeletionLog {
	l := NewDeletionLog(path)
	l.now = func() time.Time { return now }
	return l
}

func TestDeletionLogAppendsOneJSONLineWithTheFieldsOfTheDeletion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gh-sweep", "deletions.jsonl")
	l := logAt(path, time.Date(2026, 12, 13, 3, 0, 0, 0, time.FixedZone("x", 3600)))
	l.Record("--clean-artifacts", Deletion{Repository: "acme/widgets", Kind: "artifact", Name: "dist", ID: "101", Bytes: 1048576})
	l.Record("checklist", Deletion{Repository: "acme/widgets", Kind: "run", Name: "ci", ID: "9"})
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"time":"2026-12-13T02:00:00Z","repository":"acme/widgets","kind":"artifact","name":"dist","id":"101","bytes":1048576,"source":"--clean-artifacts"}` + "\n" +
		`{"time":"2026-12-13T02:00:00Z","repository":"acme/widgets","kind":"run","name":"ci","id":"9","source":"checklist"}` + "\n"
	if string(data) != want {
		t.Fatalf("got\n%swant\n%s", data, want)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0o600 || l.Err() != nil {
		t.Fatalf("mode %v, err %v", info.Mode(), l.Err())
	}
}

func TestDeletionLogDropsTheLinesOlderThanTheDaysWhenItIsWritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "deletions.jsonl")
	old := `{"time":"2026-01-01T00:00:00Z","repository":"a/b","kind":"cache","name":"k","id":"1","source":"--delete-caches"}`
	fresh := `{"time":"2026-12-01T00:00:00Z","repository":"a/b","kind":"cache","name":"k","id":"2","source":"--delete-caches"}`
	odd := "not json"
	if err := os.WriteFile(path, []byte(old+"\n"+fresh+"\n"+odd+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	prefs := DefaultPreferences()
	prefs.DeletionLogDays = 30
	usePreferences(t, prefs)
	logAt(path, time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)).Record("checklist", Deletion{Repository: "a/b", Kind: "cache", Name: "n", ID: "3"})
	data, _ := os.ReadFile(path)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 3 || lines[0] != fresh || lines[1] != odd || !strings.Contains(lines[2], `"id":"3"`) {
		t.Fatalf("lines %q", lines)
	}
}

func TestDeletionLogWithZeroDaysWritesNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gh-sweep", "deletions.jsonl")
	prefs := DefaultPreferences()
	prefs.DeletionLogDays = 0
	usePreferences(t, prefs)
	l := logAt(path, time.Now())
	l.Record("checklist", Deletion{Repository: "a/b", Kind: "cache", ID: "1"})
	if _, err := os.Stat(filepath.Dir(path)); err == nil || l.Err() != nil {
		t.Fatalf("the log made %s: %v", filepath.Dir(path), l.Err())
	}
}

func TestDeletionLogKeepsTheFirstErrorAndStopsWriting(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	l := logAt(filepath.Join(file, "deletions.jsonl"), time.Now())
	l.Record("checklist", Deletion{Repository: "a/b", Kind: "cache", ID: "1"})
	first := l.Err()
	l.Record("checklist", Deletion{Repository: "a/b", Kind: "cache", ID: "2"})
	if first == nil || l.Err() != first {
		t.Fatalf("first %v, now %v", first, l.Err())
	}
	var none *DeletionLog
	none.Record("checklist", Deletion{})
	if NewDeletionLog("") != nil || none.Err() != nil || DeletionLogPath("") != "" {
		t.Fatal("an empty path gives a log")
	}
}

func TestDeletionLogKeepsEachLineWholeWhenWorkersWriteAtOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "deletions.jsonl")
	l := logAt(path, time.Now())
	var wg sync.WaitGroup
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			l.Record("checklist", Deletion{Repository: "a/b", Kind: "artifact", Name: "x", ID: "1"})
		}()
	}
	wg.Wait()
	data, _ := os.ReadFile(path)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 30 {
		t.Fatalf("%d lines", len(lines))
	}
	for _, line := range lines {
		if !strings.HasPrefix(line, `{"time":`) || !strings.HasSuffix(line, `"source":"checklist"}`) {
			t.Fatalf("line %q", line)
		}
	}
	if got := DeletionLogPath("/c/gh-sweep/preferences.json"); got != "/c/gh-sweep/deletions.jsonl" {
		t.Fatalf("path %q", got)
	}
}

func TestDeletionLogNamesItsFile(t *testing.T) {
	var none *DeletionLog
	if NewDeletionLog("/c/deletions.jsonl").Path() != "/c/deletions.jsonl" || none.Path() != "" {
		t.Fatal("wrong path")
	}
}
