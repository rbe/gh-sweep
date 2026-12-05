package gh

import (
	"fmt"
	"strings"

	"github.com/rbe/gh-sweep/internal/project"
)

const packageJQ = `.[]?
| [
    (.name // ""),
    ((.repository // {}) | .full_name // "")
  ]
| join("\u001f")`

// RepositoryPackages gives the container packages that GitHub links to the
// repository, and the organization that owns them. The organization is
// empty when the packages belong to the logged-in user. A repository of
// another user has no package that the logged-in user can delete, so it
// gives none.
func RepositoryPackages(p project.Project) (string, []string, error) {
	kind, err := runGHFunc("api", "-H", "Accept: application/vnd.github+json", "users/"+p.Owner, "--jq", ".type")
	if err != nil {
		return "", nil, err
	}
	org, path := "", "user/packages?package_type=container&per_page=100"
	if strings.TrimSpace(kind) == "Organization" {
		org, path = p.Owner, fmt.Sprintf("orgs/%s/packages?package_type=container&per_page=100", p.Owner)
	}
	out, err := runGHFunc("api", "-H", "Accept: application/vnd.github+json", "--paginate", path, "--jq", packageJQ)
	if err != nil {
		return "", nil, err
	}
	return org, ParseRepositoryPackages(out, p.Owner+"/"+p.Name), nil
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
