// Package gh lists and deletes Actions artifacts and caches through the gh CLI.
package gh

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rbe/gh-sweep/internal/format"
	"github.com/rbe/gh-sweep/internal/project"
)

const artifactJQ = `def clean:
  if type == "string" then
    gsub("\t"; " ") | gsub("\r"; " ") | gsub("\n"; " ") | gsub("\u001f"; " ")
  else
    .
  end;
"T \(.total_count | tostring)",
(
  .artifacts[]?
  | [
      (.id | tostring),
      ((.name // "") | clean),
      ((.size_in_bytes // 0) | tostring),
      (.created_at // ""),
      (if .expired then "1" else "0" end),
      (((.workflow_run // {}) | .head_branch // "") | clean),
      (((.workflow_run // {}) | .id // 0) | tostring),
      (.expires_at // "")
    ]
  | join("\u001f")
)`

const cacheJQ = `def clean:
  if type == "string" then
    gsub("\t"; " ") | gsub("\r"; " ") | gsub("\n"; " ") | gsub("\u001f"; " ")
  else
    .
  end;
.[]?
| [
    (.id | tostring),
    ((.key // "") | clean),
    ((.sizeInBytes // 0) | tostring),
    (.createdAt // ""),
    ((.ref // "") | clean),
    (.lastAccessedAt // "")
  ]
| join("\u001f")`

const ListCap = 200
const cacheListCap = 10000

var runGHFunc = runGH

// sleep waits between two tries. A test replaces it.
var sleep = time.Sleep

// firstRetryWait is the wait before the second try. It doubles for each
// try until the preference retry_max_wait_seconds.
const firstRetryWait = 2 * time.Second

// runGH runs gh and waits and tries again while GitHub limits the rate or
// answers with a 5xx status. It tries at most retry_attempts times, and
// the wait doubles up to retry_max_wait_seconds. Every read and every write
// goes through it.
func runGH(args ...string) (string, error) {
	prefs := project.Prefs()
	longest := time.Duration(prefs.RetryMaxWaitSeconds) * time.Second
	wait := min(firstRetryWait, longest)
	for attempt := 1; ; attempt++ {
		out, err := execGH(args...)
		if err == nil || !rateLimited(err.Error()) || attempt >= prefs.RetryAttempts {
			return out, err
		}
		sleep(wait)
		wait = min(wait*2, longest)
	}
}

func execGH(args ...string) (string, error) {
	cmd := exec.Command("gh", args...)
	cmd.Stdin = bytes.NewReader(nil)
	cmd.Env = replaceEnv(os.Environ(),
		"GH_PROMPT_DISABLED=1",
		"GH_NO_UPDATE_NOTIFIER=1",
		"GH_PAGER=cat",
		"PAGER=cat",
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		msg = strings.TrimPrefix(msg, "gh: ")
		if msg == "" {
			msg = err.Error()
		}
		return stdout.String(), fmt.Errorf("%s", firstLine(msg))
	}
	return stdout.String(), nil
}

func replaceEnv(base []string, kv ...string) []string {
	skip := map[string]bool{}
	for _, p := range kv {
		k, _, _ := strings.Cut(p, "=")
		skip[k] = true
	}
	out := make([]string, 0, len(base)+len(kv))
	for _, e := range base {
		k, _, _ := strings.Cut(e, "=")
		if skip[k] {
			continue
		}
		out = append(out, e)
	}
	return append(out, kv...)
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return strings.TrimSpace(s)
}

func Auth() error {
	_, err := runGHFunc("auth", "status")
	if err != nil {
		return fmt.Errorf("gh is not logged in. Run: gh auth login")
	}
	return nil
}

func ListRepos(who string) ([]string, error) {
	args := []string{"repo", "list"}
	if who != "" {
		args = append(args, who)
	}
	args = append(args, "--limit", fmt.Sprint(ListCap), "--json", "nameWithOwner", "--jq", ".[].nameWithOwner")
	out, err := runGHFunc(args...)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			names = append(names, line)
		}
	}
	return names, nil
}

// RepositoryNames names the repositories of a run: the repository arguments,
// or the list gh gives for the organisation, the user, or the logged-in user.
// Truncated is true when gh gave only the first ListCap repositories.
func RepositoryNames(repos []string, org, user string) (names []string, truncated bool, err error) {
	if len(repos) > 0 {
		return repos, false, nil
	}
	who := org
	if who == "" {
		who = user
	}
	names, err = ListRepos(who)
	if err != nil {
		return nil, false, err
	}
	return names, len(names) >= ListCap, nil
}

func fetchArtifacts(p project.Project) (string, error) {
	return runGHFunc(append(apiArgs(p), "--paginate",
		fmt.Sprintf("repos/%s/%s/actions/artifacts?per_page=100", p.Owner, p.Name),
		"--jq", artifactJQ)...)
}

func fetchCaches(p project.Project) (string, error) {
	return runGHFunc(
		"cache", "list",
		"-R", p.NWO,
		"--limit", fmt.Sprint(cacheListCap),
		"--sort", "size_in_bytes",
		"--order", "desc",
		"--json", "id,key,ref,sizeInBytes,createdAt,lastAccessedAt",
		"--jq", cacheJQ,
	)
}

func ParseArtifacts(raw string) (items []project.Item, total int) {
	seen := map[string]bool{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "T ") {
			total = int(atoi64(strings.TrimPrefix(line, "T ")))
			continue
		}
		f := strings.Split(line, "\x1f")
		if len(f) < 7 {
			continue
		}
		id := format.StripControls(f[0])
		if id == "" || seen["a:"+id] {
			continue
		}
		seen["a:"+id] = true
		name := format.StripControls(f[1])
		if name == "" {
			name = "(unnamed)"
		}
		if len([]rune(name)) > 300 {
			name = string([]rune(name)[:300])
		}
		var expires time.Time
		if len(f) > 7 {
			expires = format.ParseGitHubTime(f[7])
		}
		items = append(items, project.Item{
			Kind:    project.Artifact,
			ID:      id,
			Name:    name,
			Size:    atoi64(f[2]),
			When:    format.ParseGitHubTime(f[3]),
			Expired: strings.TrimSpace(f[4]) == "1",
			Meta:    format.ShortenRef(format.StripControls(f[5])),
			Run:     format.StripControls(f[6]),
			Expires: expires,
			Group:   -1,
		})
	}
	return items, total
}

func ParseCaches(raw string) []project.Item {
	seen := map[string]bool{}
	var items []project.Item
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		f := strings.Split(line, "\x1f")
		if len(f) < 6 {
			continue
		}
		id := format.StripControls(f[0])
		if id == "" || seen["c:"+id] {
			continue
		}
		seen["c:"+id] = true
		key := format.StripControls(f[1])
		if key == "" {
			key = "(unnamed)"
		}
		when := format.ParseGitHubTime(f[5])
		if when.IsZero() {
			when = format.ParseGitHubTime(f[3])
		}
		ref := format.StripControls(f[4])
		items = append(items, project.Item{
			Kind:  project.Cache,
			ID:    id,
			Name:  key,
			Size:  atoi64(f[2]),
			When:  when,
			Meta:  format.ShortenRef(ref),
			Run:   ref,
			Group: -1,
		})
	}
	return items
}

func Load(base project.Project, wantArt, wantCache bool) (project.Project, error) {
	on := base.On
	var items []project.Item
	var artErr, cacheErr error
	var total int
	var arts, caches []project.Item
	var wg sync.WaitGroup
	if wantArt {
		wg.Add(1)
		go func() {
			defer wg.Done()
			raw, err := fetchArtifacts(base)
			if err != nil {
				artErr = err
				return
			}
			arts, total = ParseArtifacts(raw)
		}()
	}
	if wantCache {
		raw, err := fetchCaches(base)
		if err != nil {
			cacheErr = err
		} else {
			caches = ParseCaches(raw)
		}
	}
	wg.Wait()
	items = append(append(items, arts...), caches...)
	if wantArt && artErr != nil && (!wantCache || cacheErr != nil) {
		return base, artErr
	}
	if wantCache && !wantArt && cacheErr != nil {
		return base, cacheErr
	}
	base.Items = items
	base.On = on
	base.Err = ""
	if artErr != nil {
		base.Err = artErr.Error()
	} else if cacheErr != nil {
		base.Err = cacheErr.Error()
	}
	base.RebuildGroups()
	if wantArt && total > base.ArtN {
		note := fmt.Sprintf("GitHub reports %d artifacts; the API returned %d.", total, base.ArtN)
		if base.Err != "" {
			base.Err = note + " " + base.Err
		} else {
			base.Err = note
		}
	}
	return base, nil
}

func rateLimited(msg string) bool {
	l := strings.ToLower(msg)
	return strings.Contains(l, "rate limit") ||
		strings.Contains(l, "http 429") ||
		strings.Contains(l, "http 502") ||
		strings.Contains(l, "http 503") ||
		strings.Contains(l, "http 504")
}

func DeleteArtifact(p project.Project, id string) error {
	return callGH(append(apiArgs(p), "-X", "DELETE", fmt.Sprintf("repos/%s/%s/actions/artifacts/%s", p.Owner, p.Name, id))...)
}

func DeleteCache(p project.Project, id string) error {
	return callGH("cache", "delete", "-R", p.NWO, id)
}

// callGH runs gh for its effect and drops the output.
func callGH(args ...string) error {
	_, err := runGHFunc(args...)
	return err
}

func atoi64(s string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	return n
}
