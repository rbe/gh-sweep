package gh

import (
	"fmt"
	"strings"

	"github.com/rbe/gh-sweep/internal/format"
	"github.com/rbe/gh-sweep/internal/project"
)

// workflowListFrom is the number of different runs from which one list of
// the runs of the repository costs fewer calls than one call for each run.
const workflowListFrom = 10

// AddWorkflows sets the workflow of each artifact of the repository. With
// many different runs, it reads the names from one paginated list of the
// runs of the repository, and it reads each run that the list lacks alone.
// A run that GitHub answers with 404, or with no name, gives the workflow
// "-". Any other error stops the read and is returned.
func AddWorkflows(p *project.Project) error {
	var runs []string
	wanted := map[string]bool{}
	for i, it := range p.Items {
		if it.Kind != project.Artifact {
			continue
		}
		if it.Run == "" || it.Run == "0" {
			p.Items[i].Workflow = project.UnknownWorkflow
			continue
		}
		if !wanted[it.Run] {
			wanted[it.Run] = true
			runs = append(runs, it.Run)
		}
	}
	names := map[string]string{}
	if len(runs) >= workflowListFrom {
		listed, err := listWorkflowNames(*p)
		if err != nil {
			return err
		}
		names = listed
	}
	for _, run := range runs {
		if _, ok := names[run]; ok {
			continue
		}
		name, err := workflowName(*p, run)
		if err != nil {
			return err
		}
		names[run] = name
	}
	for i, it := range p.Items {
		if it.Kind == project.Artifact && wanted[it.Run] {
			p.Items[i].Workflow = names[it.Run]
		}
	}
	return nil
}

// listWorkflowNames reads the id and the name of each run of the repository.
func listWorkflowNames(p project.Project) (map[string]string, error) {
	out, err := runGHFunc(append(apiArgs(p), "--paginate",
		fmt.Sprintf("repos/%s/%s/actions/runs?per_page=100", p.Owner, p.Name),
		"--jq", `.workflow_runs[]? | [(.id | tostring), (.name // "")] | join("\u001f")`)...)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, f := range fieldLines(out, 2) {
		name := strings.TrimSpace(format.StripControls(f[1]))
		if name == "" {
			name = project.UnknownWorkflow
		}
		names[f[0]] = name
	}
	return names, nil
}

// workflowName reads the name of one workflow run.
func workflowName(p project.Project, run string) (string, error) {
	args := append(apiArgs(p), fmt.Sprintf("repos/%s/%s/actions/runs/%s", p.Owner, p.Name, run), "--jq", ".name // \"\"")
	out, err := runGHFunc(args...)
	if err != nil {
		if strings.HasPrefix(err.Error(), "HTTP 404") {
			return project.UnknownWorkflow, nil
		}
		return "", err
	}
	name := strings.TrimSpace(format.StripControls(out))
	if name == "" {
		return project.UnknownWorkflow, nil
	}
	return name, nil
}
