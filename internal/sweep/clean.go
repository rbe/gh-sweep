package sweep

import (
	"fmt"
	"time"

	"github.com/rbe/gh-sweep/internal/gh"
	"github.com/rbe/gh-sweep/internal/project"
)

// cleanFilters are the filters of the clean shortcuts. A shortcut needs no
// filter: with none it deletes everything, as if --keep were 0.
var cleanFilters = []string{"older-than", "keep"}

// cleanActions are the shortcuts that delete everything of one kind in
// each repository, or everything in it.
var cleanActions = []Action{
	{Flag: "--clean-all", Title: "Delete all artifacts, caches, and container images", Verb: "delete",
		Noun: "artifacts, caches, and container image versions", Filters: cleanFilters, TakesTop: true, TotalLine: project.CleanTotalLine,
		List: cleanAllEntries},
	{Flag: "--clean-artifacts", Title: "Delete all artifacts", Verb: "delete", Noun: "artifacts",
		Filters: cleanFilters, TakesTop: true, TotalLine: project.SizeTotalLine("artifacts"), List: artifactEntries},
	{Flag: "--clean-images", Title: "Delete all container images except latest", Verb: "delete",
		Noun: "container image versions", Filters: cleanFilters, TakesTop: true, List: imageEntries},
}

// cleanAllEntries gives the entries of the artifacts, the caches, and the
// container images of one repository. It reads all three, and the first
// error is the error of the repository.
func cleanAllEntries(p project.Project, f project.Filter, now time.Time) ([]Entry, error) {
	var all []Entry
	var first error
	for _, list := range []func(project.Project, project.Filter, time.Time) ([]Entry, error){
		artifactEntries, allCacheEntries, imageEntries,
	} {
		entries, err := list(p, f, now)
		all = append(all, entries...)
		if first == nil {
			first = err
		}
	}
	return all, first
}

// artifactEntries gives one entry for each artifact that SelectArtifacts
// takes. The write deletes the artifact.
func artifactEntries(p project.Project, f project.Filter, now time.Time) ([]Entry, error) {
	loaded, err := gh.Load(p, true, false)
	if err != nil {
		return nil, err
	}
	var entries []Entry
	for _, it := range project.SelectArtifacts(loaded.Items, f, now) {
		it := it
		entries = append(entries, deleting(p.NWO, string(project.Artifact), it.Name, it.ID, it.Size,
			func(dry bool) string { return project.ArtifactDeleteLine(p.NWO, it, dry) },
			func() error { return gh.DeleteArtifact(p, it.ID) }))
	}
	return entries, nil
}

// allCacheEntries gives the caches that --older-than selects. --keep does
// not apply to caches.
func allCacheEntries(p project.Project, f project.Filter, now time.Time) ([]Entry, error) {
	return cacheEntries(p, project.Filter{OlderThan: f.OlderThan}, now)
}

// imageEntries gives one entry for each container image version of the
// packages of the repository that SelectPackageVersions takes. The version
// tagged latest, the newest version, and the platform versions of their
// build stay.
func imageEntries(p project.Project, f project.Filter, now time.Time) ([]Entry, error) {
	org, names, err := gh.RepositoryPackages(p)
	if err != nil {
		return nil, fmt.Errorf("container images: %w", err)
	}
	var entries []Entry
	for _, name := range names {
		pf := project.Filter{OlderThan: f.OlderThan, Keep: f.Keep, Package: name, PackageType: "container"}
		versions, err := gh.ListPackageVersions(org, pf)
		if err != nil {
			return entries, fmt.Errorf("container image %s: %w", name, err)
		}
		for _, v := range project.SelectPackageVersions(versions, pf, now) {
			v := v
			entries = append(entries, deleting(p.NWO, "package version", name+" "+v.Name, v.ID, 0,
				func(dry bool) string { return project.PackageVersionLine(p.NWO, pf, v, dry) },
				func() error { return gh.DeletePackageVersion(org, pf, v.ID) }))
		}
	}
	return entries, nil
}
