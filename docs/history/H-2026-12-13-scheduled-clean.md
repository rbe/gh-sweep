---
id: H-2026-12-13-scheduled-clean
title: Schedule an unattended clean with launchd
status: closed
adrs: [ADR-0022]
skills: [r-develop, r-go, r-record, r-review, r-security, r-shell]
roadmap: [W-20]
proposals: []
---

# Schedule an unattended clean with launchd

## Plan

`r-plan` was not invoked. The owner asked for a launchd schedule like the one of cloudsync. [ADR-0022](../adr/ADR-0022.md) records the rule.

## Develop

`scripts/schedule.sh` checks `ARGS` and `TIME`, writes the plist, and calls `launchctl`. `make schedule` and `make unschedule` call it. Tests in `internal/gh/schedule_script_test.go` stub `uname`, `launchctl`, and `podman`. The README says what I read about the keyring token and what I assume.

## Review

Gates ran with `TOOLS=host`, because the Podman containers here do not trust the proxy certificate. All six passed, none skipped. shfmt and shellcheck are not wired in this repository, so the script is not linted. security: the script reads no token and runs no `ARGS` text as shell. Not run: launchd on a real Mac.

## Release

The merge of the branch `claude/project-thread-7otgov-scheduled-clean` into `main` ships this slice.
