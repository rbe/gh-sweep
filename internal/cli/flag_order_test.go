// id: ADR-0003
// id: ADR-0008

package cli

import (
	"reflect"
	"testing"
)

func TestFlagAfterRepositoryIsReadAsFlag(t *testing.T) {
	cmd, err := parseCLI([]string{"acme/widgets", "--dry-run"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cmd.options.Repos, []string{"acme/widgets"}) || !cmd.options.DryRun {
		t.Fatalf("repos %v, dry run %v", cmd.options.Repos, cmd.options.DryRun)
	}
}

func TestWriteFlagBeforeRepositoryAndDryRunAfterIsADryRun(t *testing.T) {
	cmd, err := parseCLI([]string{"--clean-artifacts", "owner/repo", "--dry-run"})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.job == nil || !cmd.options.DryRun || !reflect.DeepEqual(cmd.options.Repos, []string{"owner/repo"}) {
		t.Fatalf("job %v, repos %v, dry run %v", cmd.job, cmd.options.Repos, cmd.options.DryRun)
	}
}

func TestFlagsBetweenRepositoriesKeepTheRepositoryOrder(t *testing.T) {
	cmd, err := parseCLI([]string{"a/one", "--dry-run", "b/two", "--filter", "x", "c/three"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a/one", "b/two", "c/three"}
	if !reflect.DeepEqual(cmd.options.Repos, want) || cmd.options.Filter != "x" {
		t.Fatalf("repos %v, filter %q", cmd.options.Repos, cmd.options.Filter)
	}
}

func TestDoubleDashEndsTheFlags(t *testing.T) {
	cmd, err := parseCLI([]string{"a/one", "--", "--dry-run"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a/one", "--dry-run"}
	if !reflect.DeepEqual(cmd.options.Repos, want) || cmd.options.DryRun {
		t.Fatalf("repos %v, dry run %v", cmd.options.Repos, cmd.options.DryRun)
	}
}
