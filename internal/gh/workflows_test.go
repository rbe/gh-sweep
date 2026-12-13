// id: ADR-0018

package gh

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rbe/gh-sweep/internal/project"
)

func TestAddWorkflowsGivesDashToAnArtifactWithNoRunAndLeavesACache(t *testing.T) {
	calls := 0
	saved := runGHFunc
	runGHFunc = func(args ...string) (string, error) { calls++; return "", nil }
	t.Cleanup(func() { runGHFunc = saved })
	p := project.Project{Owner: "acme", Name: "widgets", NWO: "acme/widgets", Items: []project.Item{
		{Kind: "artifact", ID: "1", Run: "0"},
		{Kind: "cache", ID: "7"},
	}}
	if err := AddWorkflows(&p); err != nil {
		t.Fatal(err)
	}
	if p.Items[0].Workflow != "-" || p.Items[1].Workflow != "" || calls != 0 {
		t.Fatalf("items %+v, calls %d", p.Items, calls)
	}
}

func TestAddWorkflowsReadsOneRunListForManyRunsAndTheMissingRunAlone(t *testing.T) {
	var calls []string
	saved := runGHFunc
	runGHFunc = func(args ...string) (string, error) {
		joined := strings.Join(args, " ")
		calls = append(calls, joined)
		switch {
		case strings.Contains(joined, "actions/runs?per_page=100"):
			var b strings.Builder
			for i := 1; i <= 11; i++ {
				fmt.Fprintf(&b, "%d\x1fCI\n", i)
			}
			return b.String(), nil
		case strings.Contains(joined, "actions/runs/99"):
			return "", fmt.Errorf("HTTP 404: Not Found")
		}
		return "", fmt.Errorf("unexpected call %s", joined)
	}
	t.Cleanup(func() { runGHFunc = saved })
	p := project.Project{Owner: "acme", Name: "widgets", NWO: "acme/widgets"}
	for i := 1; i <= 11; i++ {
		p.Items = append(p.Items, project.Item{Kind: project.Artifact, ID: fmt.Sprint(i), Run: fmt.Sprint(i)})
	}
	p.Items = append(p.Items, project.Item{Kind: project.Artifact, ID: "99", Run: "99"})
	if err := AddWorkflows(&p); err != nil {
		t.Fatal(err)
	}
	if p.Items[0].Workflow != "CI" || p.Items[10].Workflow != "CI" || p.Items[11].Workflow != "-" || len(calls) != 2 {
		t.Fatalf("items %+v\ncalls %v", p.Items, calls)
	}
}
