---
id: H-2026-12-13-run-preferences
title: Make the workers and the retry of a run preferences
status: closed
adrs: [ADR-0016, ADR-0019]
skills: [r-develop, r-go, r-record, r-review]
roadmap: [W-18]
proposals: []
---

# Make the workers and the retry of a run preferences

## Plan

`r-plan` was not invoked. `internal/gh` may import `internal/project` ([ADR-0016](../adr/ADR-0016.md)), so `gh` reads `project.Prefs()`.

## Develop

`scan_workers` (8), `delete_workers` (3), `retry_attempts` (6), and `retry_max_wait_seconds` (16) replace the constants of `pool.go` and `runGH`. They have ranges, labels, and README rows. `Prefs` now holds a read lock. [ADR-0019](../adr/ADR-0019.md) lists twelve values. Tests cover the ranges, the tries, the wait, and the screen.

## Review

Gates ran with `TOOLS=host`, because the Podman containers here do not trust the proxy certificate. All six passed, none skipped. Diff coverage is 96%: the changed scan line in `app.go` has no test, as before. The six check skills found no risk. The wait before the first retry stays 2 seconds, or the longest wait if that is shorter.

## Release

The merge of the branch `claude/project-thread-7otgov-run-preferences` into `main` ships this slice.
