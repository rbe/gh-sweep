// id: ADR-0022

package gh

import (
	"encoding/xml"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// These tests run scripts/schedule.sh. They sit in this package because
// only internal/gh may import os/exec (ADR-0001).

// scheduleEnv is a home folder with the installed launcher and stand-ins
// for uname, launchctl, and podman on the PATH. launchctl writes its calls
// to the file calls.
type scheduleEnv struct {
	home, calls string
	env         []string
}

func newScheduleEnv(t *testing.T, system string) scheduleEnv {
	t.Helper()
	root := t.TempDir()
	home := filepath.Join(root, "home")
	bin := filepath.Join(root, "bin")
	calls := filepath.Join(root, "calls")
	for _, dir := range []string{bin, filepath.Join(home, ".local", "bin")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	stubs := map[string]string{
		"uname":     "#!/bin/sh\necho " + system + "\n",
		"launchctl": "#!/bin/sh\necho \"launchctl $*\" >> \"" + calls + "\"\n",
		"podman":    "#!/bin/sh\nexit 0\n",
	}
	for name, text := range stubs {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	launcher := filepath.Join(home, ".local", "bin", "gh-sweep")
	if err := os.WriteFile(launcher, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return scheduleEnv{home: home, calls: calls, env: []string{
		"HOME=" + home, "PATH=" + bin + ":/usr/bin:/bin", "PREFIX=",
	}}
}

// schedule runs scripts/schedule.sh with the extra variables.
func (e scheduleEnv) schedule(t *testing.T, command string, vars ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("sh", "../../scripts/schedule.sh", command)
	cmd.Env = append(append([]string{}, e.env...), vars...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (e scheduleEnv) plistPath() string {
	return filepath.Join(e.home, "Library", "LaunchAgents", "com.user.gh-sweep.plist")
}

func (e scheduleEnv) launchctlCalls() string {
	data, _ := os.ReadFile(e.calls)
	return string(data)
}

func TestScheduleWritesAPlistThatCallsTheLauncherAtTheTime(t *testing.T) {
	e := newScheduleEnv(t, "Darwin")
	out, err := e.schedule(t, "install", "SCHEDULE_ARGS=--clean-artifacts --mine --older-than 5", "SCHEDULE_TIME=04:07")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	data, err := os.ReadFile(e.plistPath())
	if err != nil {
		t.Fatal(err)
	}
	plist := string(data)
	strs := regexp.MustCompile(`<string>([^<]*)</string>`).FindAllStringSubmatch(plist, -1)
	var got []string
	for _, m := range strs {
		got = append(got, m[1])
	}
	logs := filepath.Join(e.home, "Library", "Logs", "gh-sweep")
	wantStart := []string{"com.user.gh-sweep", filepath.Join(e.home, ".local", "bin", "gh-sweep"),
		"--clean-artifacts", "--mine", "--older-than", "5", logs + "/launchd.out.log", logs + "/launchd.err.log"}
	if !slices.Equal(got[:len(wantStart)], wantStart) {
		t.Fatalf("strings %q\nwant start %q", got, wantStart)
	}
	if !strings.Contains(plist, "<key>Hour</key><integer>4</integer><key>Minute</key><integer>7</integer>") ||
		!strings.Contains(plist, "<key>RunAtLoad</key><false/>") {
		t.Fatalf("plist\n%s", plist)
	}
	dec := xml.NewDecoder(strings.NewReader(plist))
	for {
		if _, err := dec.Token(); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("the plist is not well formed: %v\n%s", err, plist)
		}
	}
	uid := strings.TrimSpace(runOut(t, "id", "-u"))
	want := "launchctl bootout gui/" + uid + "/com.user.gh-sweep\nlaunchctl bootstrap gui/" + uid + " " + e.plistPath() + "\n"
	if e.launchctlCalls() != want {
		t.Fatalf("launchctl calls\n%swant\n%s", e.launchctlCalls(), want)
	}
	if info, err := os.Stat(logs); err != nil || !info.IsDir() {
		t.Fatalf("no log folder: %v", err)
	}
}

func runOut(t *testing.T, name string, args ...string) string {
	t.Helper()
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestScheduleEscapesTheArgumentsAndUsesTheDefaultTime(t *testing.T) {
	e := newScheduleEnv(t, "Darwin")
	if out, err := e.schedule(t, "install", "SCHEDULE_ARGS=--delete-caches --key-prefix a&b<c acme/widgets"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	data, _ := os.ReadFile(e.plistPath())
	if !strings.Contains(string(data), "<string>a&amp;b&lt;c</string>") ||
		!strings.Contains(string(data), "<key>Hour</key><integer>3</integer><key>Minute</key><integer>0</integer>") {
		t.Fatalf("plist\n%s", data)
	}
}

func TestScheduleRefusesAnArgumentListThatCannotRunUnattended(t *testing.T) {
	for name, tc := range map[string]struct{ args, time, want string }{
		"the checklist":     {"acme/widgets", "", "no write flag"},
		"no argument":       {"", "", "set ARGS"},
		"a report":          {"--summary --mine", "", "no write flag"},
		"a dry checklist":   {"--dry-run acme/widgets", "", "no write flag"},
		"no repository":     {"--clean-all --older-than 5", "", "names no repository"},
		"a bad time":        {"--clean-all --mine", "25:00", "TIME must be HH:MM"},
		"a time with words": {"--clean-all --mine", "night", "TIME must be HH:MM"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newScheduleEnv(t, "Darwin")
			vars := []string{"SCHEDULE_ARGS=" + tc.args}
			if tc.time != "" {
				vars = append(vars, "SCHEDULE_TIME="+tc.time)
			}
			out, err := e.schedule(t, "install", vars...)
			if err == nil || !strings.Contains(out, tc.want) {
				t.Fatalf("err %v\n%s", err, out)
			}
			if _, statErr := os.Stat(e.plistPath()); statErr == nil || e.launchctlCalls() != "" {
				t.Fatalf("a refused schedule wrote %s or called launchctl", e.plistPath())
			}
		})
	}
}

func TestScheduleStopsOnAHostThatIsNotMacOS(t *testing.T) {
	e := newScheduleEnv(t, "Linux")
	for _, command := range []string{"install", "remove"} {
		out, err := e.schedule(t, command, "SCHEDULE_ARGS=--clean-all --mine")
		if err == nil || !strings.Contains(out, "launchd exists only on macOS, and this host is Linux") {
			t.Fatalf("%s: %v\n%s", command, err, out)
		}
	}
	if _, err := os.Stat(e.plistPath()); err == nil || e.launchctlCalls() != "" {
		t.Fatal("a Linux host wrote a plist or called launchctl")
	}
}

func TestScheduleNeedsTheInstalledLauncher(t *testing.T) {
	e := newScheduleEnv(t, "Darwin")
	if err := os.Remove(filepath.Join(e.home, ".local", "bin", "gh-sweep")); err != nil {
		t.Fatal(err)
	}
	out, err := e.schedule(t, "install", "SCHEDULE_ARGS=--clean-all --mine")
	if err == nil || !strings.Contains(out, "Run make install first") {
		t.Fatalf("%v\n%s", err, out)
	}
}

func TestUnscheduleRemovesTheAgentAndItsPlist(t *testing.T) {
	e := newScheduleEnv(t, "Darwin")
	if out, err := e.schedule(t, "install", "SCHEDULE_ARGS=--clean-all --mine"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	out, err := e.schedule(t, "remove")
	if err != nil || !strings.Contains(out, "removed com.user.gh-sweep") {
		t.Fatalf("%v\n%s", err, out)
	}
	if _, err := os.Stat(e.plistPath()); err == nil {
		t.Fatal("the plist stays")
	}
	if !strings.Contains(e.launchctlCalls(), "bootout gui/") {
		t.Fatalf("calls\n%s", e.launchctlCalls())
	}
	out, err = e.schedule(t, "remove")
	if err != nil || !strings.Contains(out, "no agent com.user.gh-sweep was installed") {
		t.Fatalf("%v\n%s", err, out)
	}
}
