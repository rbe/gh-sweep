// id: ADR-0020

package gh

import (
	"strings"
	"testing"

	"github.com/rbe/gh-sweep/internal/project"
)

func TestRepositoryPackagesReadsTheOwnerOnce(t *testing.T) {
	ResetPackageCache()
	t.Cleanup(ResetPackageCache)
	calls := 0
	saved := runGHFunc
	runGHFunc = func(args ...string) (string, error) {
		calls++
		if strings.Contains(strings.Join(args, " "), "users/acme") {
			return "Organization\n", nil
		}
		return "app\x1facme/widgets\ntool\x1facme/other\n", nil
	}
	t.Cleanup(func() { runGHFunc = saved })
	for _, repo := range []struct{ name, want string }{{"widgets", "app"}, {"other", "tool"}} {
		org, names, err := RepositoryPackages(project.Project{Owner: "acme", Name: repo.name})
		if err != nil || org != "acme" || len(names) != 1 || names[0] != repo.want {
			t.Fatalf("%s: org %q names %v err %v", repo.name, org, names, err)
		}
	}
	if calls != 2 {
		t.Fatalf("gh ran %d times, want 2", calls)
	}
}
