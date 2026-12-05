---
id: H-2026-12-05-clean-shortcuts
title: The clean shortcuts --clean-all, --clean-artifacts, and --clean-images
status: closed
adrs: [ADR-0020, ADR-0019, ADR-0010]
skills: [r-plan, r-security, r-privacy, r-ux-ui-design, r-api-design, r-observability, r-performance, r-develop, r-go, r-review, r-release]
roadmap: [W-17]
proposals: []
---

# The clean shortcuts --clean-all, --clean-artifacts, and --clean-images

## Plan

The owner asked for direct command lines for "clean all of repo X", "clean all of all repos", "clean images of repos", and "clean reports of repos", such as `gh-sweep -clean-all -user ...`, which implies `-keep 0`. The owner added that the checklist path (start, select the top repositories, scan, delete, type the verb) takes too long. "Reports" are workflow artifacts, because "report" is the output of `--summary` in the glossary. The owner chose, on 2026-12-05, to keep the untagged versions created within 10 minutes of a kept image version, editable in the preferences. [ADR-0020](../adr/ADR-0020.md) records the flags and the guard. Boundary: `internal/sweep/clean.go` holds the three actions; `internal/gh/packages.go` reads the packages of a repository; `internal/project/clean.go` selects artifacts and writes the lines; `internal/cli` reads `--top`. Checks: security: no listener, no secret, named targets and `--dry-run` guard each delete. privacy: no personal data. ux-ui-design: the action menu lists the three actions with the existing filter form. api-design: three new flags and `--top` for them, recorded as an ADR. observability: each error names the repository, and the exit status is 1. performance: `--top` reads each repository inventory once more before the clean.

## Develop

`internal/cli/clean_test.go` and `internal/project/clean_test.go` prove [ADR-0020](../adr/ADR-0020.md) with `test/mock-gh`. The preferences field `image_build_minutes` sits after `retention_days` on the screen. r-go applied.

## Review

`make gates` passed in host mode (`TOOLS=host`): `make editorconfig`, `make format`, `make lint`, `make test`, `make integration`, and `make coverage`. Diff coverage is 91%: 145 of 159 changed lines. The uncovered lines are error returns of gh calls. The checks of r-security, r-privacy, r-ux-ui-design, r-api-design, r-observability, and r-performance gave the lines of the Plan section. No call went to a real repository.

## Release

Not invoked: the owner merges the pull request.
