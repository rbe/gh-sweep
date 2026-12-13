---
id: H-2026-12-13-simplify-report
title: Simplify the code after the code-quality report
status: started
adrs: [ADR-0001, ADR-0004, ADR-0015, ADR-0016, ADR-0020]
skills: [r-develop, r-go, r-record, r-shell]
roadmap: []
proposals: []
---

# Simplify the code after the code-quality report

## Plan

`r-plan` was not invoked. The owner asked to implement all simplifications of the last code-quality report, and to keep gh-sweep reliable as a regular job. Declined: one `go test -coverpkg=./... -coverprofile` for all packages in `COVERAGE_CMD`, because `go_cover_map.py` needs one profile for each test package to map tests to files.

## Develop

The commits of the branch changed these parts, and the Go skill and the shell skill applied. The user-visible behaviour stays the same.

- `DetectCheckout` and three copies of `contains` are gone. `slices.Contains` replaces the copies.
- `gh.RepositoryNames` and `project.ParseAll` are the one place that resolves the repository list. `sweep` now drops a repeated repository too.
- Every `gh api` call starts with `apiArgs` or `accountAPI`. `runGH` retries on a rate limit or a 5xx status, so reads retry as well as writes. `callGH` replaces `retryGH`.
- `project.Kind` with `Artifact` and `Cache` replaces the kind strings. An unknown kind is no longer counted as a cache, and the delete step reports it.
- `internal/ui/app.go` has `refreshRows`, `navigate`, and `sort.SliceStable`. `delJob` holds the project index and the item index. `fails` is `len(failLines)`.
- `sweep.Filters` is the one table of the filters. The flags, the help text, the form labels, and the form defaults read it.
- A pool of 8 scans repositories, `gh.Load` reads artifacts and caches at the same time, and the owner package list is read once for each owner. `AddWorkflows` reads one run list when a repository has 10 or more different runs. Deletes run three at a time, and the results keep job order.
- The item search text is built once, `Rows` counts each group once, and `Project.MarkDead` updates the counters.
- `Makefile` no longer restates `IMAGE`, `PACKAGE`, and `KEEP_VERSIONS`. The `Containerfile` sets `XDG_CONFIG_HOME=/config`, and `make run` and the launcher share `CONFIG_PREPARE` and `CONFIG_MOUNT`. `make run` now mounts the preferences folder too.

`make launcher-check` needs Podman and did not run here. I ran the written launcher with a stand-in `podman` under `sh`, and it created the host folder and mounted it at `/config/gh-sweep`.

## Review

Not invoked yet.

## Release

Not invoked yet.
