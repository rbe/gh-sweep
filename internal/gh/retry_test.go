// id: ADR-0001
// id: ADR-0019

package gh

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/rbe/gh-sweep/internal/project"
)

func TestReadRetriesAfterServerError(t *testing.T) {
	root := t.TempDir()
	script := "#!/bin/sh\n" +
		"if [ ! -e \"" + filepath.Join(root, "seen") + "\" ]; then : > \"" + filepath.Join(root, "seen") + "\"; echo 'HTTP 502' >&2; exit 1; fi\n" +
		"echo ok\n"
	if err := os.WriteFile(filepath.Join(root, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := runGH("api", "user")
	if err != nil || out != "ok\n" {
		t.Fatalf("out=%q err=%v", out, err)
	}
}

// failingGH puts a gh stand-in on the PATH that answers HTTP 502 and counts
// its calls in the file it returns.
func failingGH(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	count := filepath.Join(root, "calls")
	script := "#!/bin/sh\necho x >> \"" + count + "\"\necho 'HTTP 502' >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(root, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	return count
}

func usePrefs(t *testing.T, change func(*project.Preferences)) {
	t.Helper()
	p := project.DefaultPreferences()
	change(&p)
	if err := project.UsePreferences(p); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = project.UsePreferences(project.DefaultPreferences()) })
}

func TestRetryTriesAsOftenAsThePreferenceSaysAndWaitsDoubling(t *testing.T) {
	count := failingGH(t)
	usePrefs(t, func(p *project.Preferences) { p.RetryAttempts = 5; p.RetryMaxWaitSeconds = 6 })
	var waits []time.Duration
	old := sleep
	sleep = func(d time.Duration) { waits = append(waits, d) }
	t.Cleanup(func() { sleep = old })
	if _, err := runGH("api", "user"); err == nil {
		t.Fatal("a failing call gave no error")
	}
	data, _ := os.ReadFile(count)
	if n := strings.Count(string(data), "x"); n != 5 {
		t.Fatalf("%d calls, want 5", n)
	}
	want := []time.Duration{2 * time.Second, 4 * time.Second, 6 * time.Second, 6 * time.Second}
	if !reflect.DeepEqual(waits, want) {
		t.Fatalf("waits %v, want %v", waits, want)
	}
}

func TestRetryWithOneTryDoesNotWait(t *testing.T) {
	count := failingGH(t)
	usePrefs(t, func(p *project.Preferences) { p.RetryAttempts = 1 })
	old := sleep
	sleep = func(time.Duration) { t.Error("waited with one try") }
	t.Cleanup(func() { sleep = old })
	_, _ = runGH("api", "user")
	data, _ := os.ReadFile(count)
	if n := strings.Count(string(data), "x"); n != 1 {
		t.Fatalf("%d calls, want 1", n)
	}
}

func TestWorkerCountsFollowThePreferences(t *testing.T) {
	if ScanWorkers() != 8 || DeleteWorkers() != 3 {
		t.Fatalf("defaults %d, %d", ScanWorkers(), DeleteWorkers())
	}
	usePrefs(t, func(p *project.Preferences) { p.ScanWorkers = 2; p.DeleteWorkers = 1 })
	if ScanWorkers() != 2 || DeleteWorkers() != 1 {
		t.Fatalf("preferences %d, %d", ScanWorkers(), DeleteWorkers())
	}
}
