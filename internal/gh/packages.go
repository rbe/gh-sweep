package gh

import (
	"fmt"
	"strings"
	"sync"

	"github.com/rbe/gh-sweep/internal/project"
)

const packageJQ = `.[]?
| [
    (.name // ""),
    ((.repository // {}) | .full_name // "")
  ]
| join("\u001f")`

// ownerPackages is the container package list of one owner, as packageJQ
// wrote it, and the organization that owns the packages.
type ownerPackages struct {
	org string
	raw string
}

var (
	ownerPackageMu    sync.Mutex
	ownerPackageCache = map[string]ownerPackages{}
)

// ResetPackageCache forgets the package lists that RepositoryPackages kept.
func ResetPackageCache() {
	ownerPackageMu.Lock()
	defer ownerPackageMu.Unlock()
	ownerPackageCache = map[string]ownerPackages{}
}

// RepositoryPackages gives the container packages that GitHub links to the
// repository, and the organization that owns them. The organization is
// empty when the packages belong to the logged-in user. A repository of
// another user has no package that the logged-in user can delete, so it
// gives none. The type and the package list of an owner are read once for
// all repositories of that owner.
func RepositoryPackages(p project.Project) (string, []string, error) {
	listed, err := packagesOfOwner(p.Owner)
	if err != nil {
		return "", nil, err
	}
	return listed.org, ParseRepositoryPackages(listed.raw, p.Owner+"/"+p.Name), nil
}

func packagesOfOwner(owner string) (ownerPackages, error) {
	ownerPackageMu.Lock()
	defer ownerPackageMu.Unlock()
	if listed, ok := ownerPackageCache[owner]; ok {
		return listed, nil
	}
	kind, err := runGHFunc(append(accountAPI(), "users/"+owner, "--jq", ".type")...)
	if err != nil {
		return ownerPackages{}, err
	}
	org, path := "", "user/packages?package_type=container&per_page=100"
	if strings.TrimSpace(kind) == "Organization" {
		org, path = owner, fmt.Sprintf("orgs/%s/packages?package_type=container&per_page=100", owner)
	}
	out, err := runGHFunc(append(accountAPI(), "--paginate", path, "--jq", packageJQ)...)
	if err != nil {
		return ownerPackages{}, err
	}
	listed := ownerPackages{org: org, raw: out}
	ownerPackageCache[owner] = listed
	return listed, nil
}

// ParseRepositoryPackages reads the lines that packageJQ writes and keeps
// the names of the packages of the repository nwo.
func ParseRepositoryPackages(raw, nwo string) []string {
	var names []string
	for _, f := range fieldLines(raw, 2) {
		if strings.EqualFold(f[1], nwo) {
			names = append(names, f[0])
		}
	}
	return names
}
