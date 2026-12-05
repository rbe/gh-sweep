---
id: H-2026-12-05-simplify
title: The preferences, the advice report, and the forms of the checklist share their code
status: closed
adrs: [ADR-0018, ADR-0019]
skills: [r-develop, r-go, r-review]
roadmap: []
proposals: []
---

# The preferences, the advice report, and the forms of the checklist share their code

## Plan

The owner asked for /simplify. The target is the Go code of commits `2715fd9` (advice and filters) and `7cfd4d5` (preferences) on `main`. The change keeps the behaviour and every threshold configurable, as [ADR-0018](../adr/ADR-0018.md) and [ADR-0019](../adr/ADR-0019.md) state.

## Develop

`internal/project/preferences.go` names each preference once, in `preferenceSpecs`: key, label, range, and field. `Fields`, `WithField`, and `Check` read that list. `Preferences.NeedsTypedConfirm` replaces 3 copies of the typed-confirm rule in `internal/ui`. The filter form and the preferences screen share the type `form` for the focus and the keys. The preferences screen keeps the label in its field and no longer rebuilds the labels on each draw. `--min-size` drops the small artifacts before the tool reads their workflows, so the tool reads no workflow of a dropped artifact. `project.UnknownWorkflow` replaces the private constant in `internal/gh` and the bare `"-"` in `table.go`. The advice report takes its total from `usageOf`. `HasTag` uses `slices.Contains`. The wrapper `now` is gone.

## Review

`make gates TOOLS=host` passed with all six gates in the cloud session. Diff coverage is 98%: lines 896 and 939 of `internal/ui/app.go` have no test.

## Release

Not invoked: the owner merges the pull request.
