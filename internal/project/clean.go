package project

import (
	"fmt"
	"sort"
	"time"

	"github.com/rbe/gh-sweep/internal/format"
)

// SelectArtifacts gives the artifacts that a clean shortcut deletes: every
// artifact that passes OlderThan, except the newest Keep of each artifact
// name. A cache is never selected.
func SelectArtifacts(items []Item, f Filter, now time.Time) []Item {
	var artifacts []Item
	for _, it := range items {
		if it.Kind == "artifact" {
			artifacts = append(artifacts, it)
		}
	}
	sort.SliceStable(artifacts, func(i, j int) bool { return artifacts[i].When.After(artifacts[j].When) })
	seen := map[string]int{}
	var out []Item
	for _, it := range artifacts {
		seen[it.Name]++
		if seen[it.Name] <= f.Keep || !f.OlderThanCutoff(it.When, now) {
			continue
		}
		out = append(out, it)
	}
	return out
}

// ArtifactDeleteLine is the line of one artifact after a clean shortcut.
func ArtifactDeleteLine(nwo string, it Item, dryRun bool) string {
	return fmt.Sprintf("%s: artifact %s %q, size %s, created %s, %s",
		nwo, it.ID, it.Name, format.HumanSize(it.Size), format.Date(it.When), ActionText("delete", dryRun))
}

// LargestNames gives the names of the top repositories with the most
// storage in artifacts and caches, largest first. A repository with no
// artifact and no cache is left out.
func LargestNames(inventories []Project, top int) []string {
	used, _ := usageOf(inventories, top)
	names := make([]string, 0, len(used))
	for _, u := range used {
		names = append(names, u.name)
	}
	return names
}

// CleanTotalLine is the last line of a clean shortcut.
func CleanTotalLine(t Total, dryRun bool) string {
	return fmt.Sprintf("total: %s %d entries, size %s", ActionText("delete", dryRun), t.Count, format.HumanSize(t.Bytes))
}
