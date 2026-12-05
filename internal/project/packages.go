package project

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/rbe/gh-sweep/internal/format"
)

// PackageTypes are the package types of the GitHub Packages API.
var PackageTypes = []string{"container", "npm", "maven", "rubygems", "docker", "nuget"}

// PackageVersion is one version of a package. Name is the version, or the
// digest of a container image.
type PackageVersion struct {
	ID      string
	Name    string
	Tags    []string
	Created time.Time
}

// SelectPackageVersions gives the versions that a delete takes. The newest
// version always stays, and so do the newest Keep. A version with the tag
// latest always stays, because it is the last image published from the
// default branch until another build replaces it. With Untagged only
// versions without a tag are taken. An untagged version created within the
// image build minutes of a staying tagged version, or of the newest
// version, stays too: it is a platform part of a multi-platform image.
func SelectPackageVersions(versions []PackageVersion, f Filter, now time.Time) []PackageVersion {
	sorted := append([]PackageVersion{}, versions...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Created.After(sorted[j].Created) })
	keep := f.Keep
	if keep < 1 {
		keep = 1
	}
	var candidates, anchors []PackageVersion
	for i, v := range sorted {
		if i < keep || v.HasTag(LatestTag) || (f.Untagged && len(v.Tags) > 0) || !f.OlderThanCutoff(v.Created, now) {
			if i == 0 || len(v.Tags) > 0 {
				anchors = append(anchors, v)
			}
			continue
		}
		candidates = append(candidates, v)
	}
	window := time.Duration(Prefs().ImageBuildMinutes) * time.Minute
	var out []PackageVersion
	for _, v := range candidates {
		if len(v.Tags) == 0 && sameBuild(v, anchors, window) {
			continue
		}
		out = append(out, v)
	}
	return out
}

// sameBuild tells whether v was created within window of one of the
// anchors. A version with an unknown time is never in a build.
func sameBuild(v PackageVersion, anchors []PackageVersion, window time.Duration) bool {
	if v.Created.IsZero() {
		return false
	}
	for _, a := range anchors {
		d := v.Created.Sub(a.Created)
		if !a.Created.IsZero() && d <= window && d >= -window {
			return true
		}
	}
	return false
}

// LatestTag is the tag that the default-branch publish moves to its image.
const LatestTag = "latest"

// HasTag tells whether the version wears the tag.
func (v PackageVersion) HasTag(tag string) bool {
	for _, t := range v.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

// PackageVersionLine is the line of one version after
// --delete-package-versions.
func PackageVersionLine(owner string, f Filter, v PackageVersion, dryRun bool) string {
	tags := "-"
	if len(v.Tags) > 0 {
		tags = strings.Join(v.Tags, ",")
	}
	return fmt.Sprintf("%s: %s %s version %s %s, tags %s, created %s, %s",
		owner, f.PackageType, f.Package, v.ID, v.Name, tags, format.Date(v.Created), ActionText("delete", dryRun))
}

// CheckPackage refuses a package flag with no name and an unknown type.
func CheckPackage(f Filter) error {
	if f.Package == "" {
		return fmt.Errorf("--delete-package-versions needs --package NAME")
	}
	for _, t := range PackageTypes {
		if t == f.PackageType {
			return nil
		}
	}
	return fmt.Errorf("--package-type %s is not one of %s", f.PackageType, strings.Join(PackageTypes, ", "))
}
