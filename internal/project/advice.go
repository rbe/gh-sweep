package project

import (
	"fmt"
	"strings"

	"github.com/rbe/gh-sweep/internal/format"
)

// advice is one finding of the advice report: its kind, the count and the
// bytes it is about, and its text.
type advice struct {
	kind  string
	count int
	bytes int64
	text  string
}

// AdviceLines is the text of the advice report: one numbered line for each
// finding, or one line when there is none, then the total line.
func AdviceLines(inventories []Project) []string {
	found := adviceOf(inventories)
	lines := make([]string, 0, len(found)+1)
	for i, a := range found {
		if a.kind == "none" {
			lines = append(lines, a.text)
			continue
		}
		lines = append(lines, fmt.Sprintf("%d. %s", i+1, a.text))
	}
	_, all := usageOf(inventories, 0)
	return append(lines, fmt.Sprintf("total: repositories %d, size %s", len(inventories), format.HumanSize(all.total())))
}

// AdviceTable is the advice report as data, with the rows of AdviceLines.
func AdviceTable(inventories []Project) Table {
	t := Table{Report: "advice", Columns: []string{"advice", "count", "bytes", "text"},
		TotalColumns: []string{"repositories", "bytes"}, Rows: [][]any{}}
	for _, a := range adviceOf(inventories) {
		t.Rows = append(t.Rows, []any{a.kind, a.count, a.bytes, a.text})
	}
	_, all := usageOf(inventories, 0)
	t.Total = []any{len(inventories), all.total()}
	return t
}

// adviceOf gives the findings in their fixed order, without a finding of
// count 0. With no finding it gives the one finding of the kind none.
func adviceOf(inventories []Project) []advice {
	var found []advice
	if a, ok := largestRepositories(inventories); ok {
		found = append(found, a)
	}
	expired, old, large := artifactFindings(inventories)
	for _, a := range []advice{expired, old, large} {
		if a.count > 0 {
			found = append(found, a)
		}
	}
	if len(found) == 0 {
		return []advice{{kind: "none", text: "no advice: no expired, old, or large artifact, and no storage"}}
	}
	return found
}

// largestRepositories names the largest repositories with their sizes.
func largestRepositories(inventories []Project) (advice, bool) {
	used, _ := usageOf(inventories, Prefs().AdviceTopRepositories)
	if len(used) == 0 {
		return advice{}, false
	}
	names := make([]string, 0, len(used))
	var size int64
	for _, u := range used {
		names = append(names, fmt.Sprintf("%s (%s)", u.name, format.HumanSize(u.total())))
		size += u.total()
	}
	text := "Largest repositories: " + strings.Join(names, ", ") + "."
	return advice{kind: "largest-repositories", count: len(used), bytes: size, text: text}, true
}

// add counts one artifact of the size in the finding.
func (a *advice) add(size int64) {
	a.count++
	a.bytes += size
}

// artifactFindings counts the expired, the old, and the large artifacts.
func artifactFindings(inventories []Project) (expired, old, large advice) {
	at := format.Now()
	for _, p := range inventories {
		for _, it := range p.Items {
			if it.Kind != "artifact" || it.Dead {
				continue
			}
			if it.Expired {
				expired.add(it.Size)
			}
			if it.Old(at) {
				old.add(it.Size)
			}
			if it.Large() {
				large.add(it.Size)
			}
		}
	}
	expired.kind, old.kind, large.kind = "expired", "old", "large"
	expired.text = fmt.Sprintf("Expired artifacts: %d, size %s. They still count against the quota. In a repository of the checklist, x selects them.",
		expired.count, format.HumanSize(expired.bytes))
	old.text = fmt.Sprintf("Active artifacts older than %d days: %d, size %s. In a repository of the checklist, o selects them.",
		Prefs().OldArtifactDays, old.count, format.HumanSize(old.bytes))
	large.text = fmt.Sprintf("Artifacts of %s or more: %d, size %s. Upload fewer files, or set a shorter retention with --retention-days.",
		format.HumanSize(Prefs().LargeArtifactBytes), large.count, format.HumanSize(large.bytes))
	return expired, old, large
}
