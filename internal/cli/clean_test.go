// id: ADR-0020
// id: ADR-0021

package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/rbe/gh-sweep/internal/gh"
	"github.com/rbe/gh-sweep/internal/project"
)

// mockClean puts the clock at 2026-11-28 and links the container package
// app of the logged-in user to acme/widgets. Version 903 is latest, 902 is
// a platform version of the same build, 901 is an old untagged version, and
// 900 an old tagged version.
func mockClean(t *testing.T) string {
	t.Helper()
	gh.ResetPackageCache()
	t.Cleanup(gh.ResetPackageCache)
	log := mockInventory(t)
	mockAPI(t, "user/packages", fields("app", "acme/widgets")+fields("tool", "acme/other"))
	mockAPI(t, "user/packages/container/app/versions",
		fields("903", "sha256:d", "latest,1.2", "2026-11-20T00:00:00Z")+
			fields("902", "sha256:c", "", "2026-11-19T23:56:00Z")+
			fields("901", "sha256:b", "", "2026-10-01T00:00:00Z")+
			fields("900", "sha256:a", "1.0", "2026-09-01T00:00:00Z"))
	day := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	now = func() time.Time { return day }
	t.Cleanup(func() { now = time.Now })
	return log
}

func TestCleanAllDeletesTheArtifactsTheCachesAndTheOldImagesOfTheRepository(t *testing.T) {
	log := mockClean(t)

	var stdout, stderr bytes.Buffer
	status := Run([]string{"-clean-all", "acme/widgets"}, &stdout, &stderr)
	want := "acme/widgets: artifact 101 \"dist\", size 1.0 MB, created 2026-11-12, deleted\n" +
		"acme/widgets: artifact 100 \"dist\", size 512 KB, created 2026-11-10, deleted\n" +
		"acme/widgets: cache 7 \"node-Linux-abc\", ref main, size 2.0 MB, last used 2026-11-13, deleted\n" +
		"acme/widgets: container app version 901 sha256:b, tags -, created 2026-10-01, deleted\n" +
		"acme/widgets: container app version 900 sha256:a, tags 1.0, created 2026-09-01, deleted\n" +
		"total: deleted 5 entries, size 3.5 MB\n"
	if status != 0 || stdout.String() != want || stderr.Len() != 0 {
		t.Fatalf("status %d\nstdout\n%sstderr\n%s", status, stdout.String(), stderr.String())
	}
	calls := readLog(t, log)
	for _, call := range []string{"DELETE_ARTIFACT acme/widgets 101", "DELETE_ARTIFACT acme/widgets 100",
		"DELETE_CACHE acme/widgets 7", "DELETE user/packages/container/app/versions/901",
		"DELETE user/packages/container/app/versions/900"} {
		if !strings.Contains(calls, call) {
			t.Fatalf("no %q in the gh calls\n%s", call, calls)
		}
	}
	if strings.Contains(calls, "versions/903") || strings.Contains(calls, "versions/902") || strings.Contains(calls, "packages/container/tool") {
		t.Fatalf("gh calls\n%s", calls)
	}
}

func TestCleanImagesKeepsLatestAndThePlatformVersionsOfItsBuild(t *testing.T) {
	log := mockClean(t)

	var stdout, stderr bytes.Buffer
	status := Run([]string{"-clean-images", "acme/widgets"}, &stdout, &stderr)
	if status != 0 || strings.Contains(stdout.String(), "version 903") || strings.Contains(stdout.String(), "version 902") ||
		!strings.HasSuffix(stdout.String(), "total: deleted 2 container image versions\n") {
		t.Fatalf("status %d\nstdout\n%sstderr\n%s", status, stdout.String(), stderr.String())
	}
	if calls := readLog(t, log); strings.Contains(calls, "DELETE_ARTIFACT") || strings.Contains(calls, "DELETE_CACHE") {
		t.Fatalf("gh calls\n%s", calls)
	}
}

func TestCleanImagesReadsThePackagesOfAnOrganization(t *testing.T) {
	log := mockClean(t)
	mockAPI(t, "users/acme", "Organization\n")
	mockAPI(t, "orgs/acme/packages", fields("app", "acme/widgets"))
	mockAPI(t, "orgs/acme/packages/container/app/versions", fields("801", "sha256:x", "", "2026-01-01T00:00:00Z")+
		fields("802", "sha256:y", "latest", "2026-11-01T00:00:00Z"))

	var stdout, stderr bytes.Buffer
	status := Run([]string{"-clean-images", "acme/widgets"}, &stdout, &stderr)
	if status != 0 || stdout.String() != "acme/widgets: container app version 801 sha256:x, tags -, created 2026-01-01, deleted\n"+
		"total: deleted 1 container image versions\n" {
		t.Fatalf("status %d\nstdout\n%sstderr\n%s", status, stdout.String(), stderr.String())
	}
	if calls := readLog(t, log); !strings.Contains(calls, "DELETE orgs/acme/packages/container/app/versions/801") {
		t.Fatalf("gh calls\n%s", calls)
	}
}

func TestCleanArtifactsWithKeepKeepsTheNewestOfEachName(t *testing.T) {
	log := mockClean(t)

	var stdout, stderr bytes.Buffer
	status := Run([]string{"-clean-artifacts", "-keep", "1", "acme/widgets"}, &stdout, &stderr)
	want := "acme/widgets: artifact 100 \"dist\", size 512 KB, created 2026-11-10, deleted\n" +
		"total: deleted 1 artifacts, size 512 KB\n"
	if status != 0 || stdout.String() != want {
		t.Fatalf("status %d\nstdout\n%sstderr\n%s", status, stdout.String(), stderr.String())
	}
	calls := readLog(t, log)
	if strings.Contains(calls, "DELETE_ARTIFACT acme/widgets 101") || strings.Contains(calls, "DELETE_CACHE") ||
		strings.Contains(calls, "user/packages") {
		t.Fatalf("gh calls\n%s", calls)
	}
}

func TestCleanAllWithDryRunSendsNoDeleteRequest(t *testing.T) {
	log := mockClean(t)

	var stdout, stderr bytes.Buffer
	status := Run([]string{"-dry-run", "-clean-all", "-user", "acme"}, &stdout, &stderr)
	if status != 0 || !strings.HasSuffix(stdout.String(), "total: would delete 5 entries, size 3.5 MB\n") {
		t.Fatalf("status %d\nstdout\n%sstderr\n%s", status, stdout.String(), stderr.String())
	}
	if calls := readLog(t, log); strings.Contains(calls, "DELETE") || !strings.Contains(calls, "CALL\trepo\tlist\tacme") {
		t.Fatalf("gh calls\n%s", calls)
	}
}

func TestCleanAllWithTopCleansOnlyTheLargestRepositories(t *testing.T) {
	log := mockClean(t)
	t.Setenv("GH_MOCK_REPOS", "other/lib\nacme/widgets")

	var stdout, stderr bytes.Buffer
	status := Run([]string{"-clean-artifacts", "-mine", "-top", "1"}, &stdout, &stderr)
	if status != 0 || !strings.HasSuffix(stdout.String(), "total: deleted 2 artifacts, size 1.5 MB\n") {
		t.Fatalf("status %d\nstdout\n%sstderr\n%s", status, stdout.String(), stderr.String())
	}
	calls := readLog(t, log)
	if !strings.Contains(calls, "DELETE_ARTIFACT acme/widgets 101") || strings.Count(calls, "LIST_ARTIFACTS other/lib") != 1 {
		t.Fatalf("gh calls\n%s", calls)
	}
}

func TestCleanRefusesABadTopAndTopWithAnotherWriteFlag(t *testing.T) {
	mockClean(t)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"-clean-all", "-top", "0", "-mine"}, "gh-sweep: --top takes a whole number of 1 or more, not 0\n"},
		{[]string{"-delete-runs", "-older-than", "3", "-top", "2", "-mine"}, "gh-sweep: --top works only with --usage or a --clean flag\n"},
		{[]string{"-clean-all"}, "gh-sweep: to use --clean-all, name the repositories, or pass --mine, --org, or --user\n"},
		{[]string{"-clean-all", "-branch", "main", "acme/widgets"}, "gh-sweep: --clean-all does not read --branch\n"},
	} {
		var stdout, stderr bytes.Buffer
		if status := Run(c.args, &stdout, &stderr); status != 2 || stdout.Len() != 0 || stderr.String() != c.want {
			t.Fatalf("%v: status %d\nstdout\n%sstderr\n%s", c.args, status, stdout.String(), stderr.String())
		}
	}
}

// deletionLines reads the lines of the deletion log in the config folder
// that mockInventory made.
func deletionLines(t *testing.T) []string {
	t.Helper()
	prefs, err := project.PreferencesPath()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(project.DeletionLogPath(prefs))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func TestARealDeleteWritesOneLogLineForEachEntryWithTheFlagAsSource(t *testing.T) {
	mockClean(t)
	var stdout, stderr bytes.Buffer
	if status := Run([]string{"--clean-all", "acme/widgets"}, &stdout, &stderr); status != 0 || stderr.Len() != 0 {
		t.Fatalf("status %d\n%s", status, stderr.String())
	}
	lines := deletionLines(t)
	if len(lines) != 5 {
		t.Fatalf("%d lines\n%q", len(lines), lines)
	}
	for _, want := range []string{
		`"repository":"acme/widgets","kind":"artifact","name":"dist","id":"101","bytes":1048576,"source":"--clean-all"}`,
		`"kind":"cache","name":"node-Linux-abc","id":"7","bytes":2097152,"source":"--clean-all"}`,
		`"kind":"package version","name":"app sha256:b","id":"901","source":"--clean-all"}`,
	} {
		if !strings.Contains(strings.Join(lines, "\n"), want) {
			t.Fatalf("no %s in\n%s", want, strings.Join(lines, "\n"))
		}
	}
	if strings.Contains(strings.Join(lines, "\n"), "GH_TOKEN") {
		t.Fatal("the log holds a token")
	}
}

func TestADryRunWritesNoLog(t *testing.T) {
	mockClean(t)
	var stdout, stderr bytes.Buffer
	if status := Run([]string{"--clean-all", "--dry-run", "acme/widgets"}, &stdout, &stderr); status != 0 {
		t.Fatalf("status %d\n%s", status, stderr.String())
	}
	if lines := deletionLines(t); len(lines) != 0 {
		t.Fatalf("lines %q", lines)
	}
}

func TestAFailedLogWritePrintsOneWarningAndTheDeletesGoOn(t *testing.T) {
	log := mockClean(t)
	prefs, _ := project.PreferencesPath()
	// A directory in the place of the log file makes each write fail.
	if err := os.MkdirAll(project.DeletionLogPath(prefs), 0o700); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	status := Run([]string{"--clean-artifacts", "acme/widgets"}, &stdout, &stderr)
	if status != 0 || strings.Count(stderr.String(), "warning: could not write the deletion log") != 1 {
		t.Fatalf("status %d\nstderr\n%s", status, stderr.String())
	}
	if calls := readLog(t, log); !strings.Contains(calls, "DELETE_ARTIFACT acme/widgets 101") || !strings.Contains(calls, "DELETE_ARTIFACT acme/widgets 100") {
		t.Fatalf("gh calls\n%s", calls)
	}
}
