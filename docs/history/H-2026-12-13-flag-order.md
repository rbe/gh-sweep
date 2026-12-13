---
id: H-2026-12-13-flag-order
title: Read a flag after a repository name
status: closed
adrs: [ADR-0003, ADR-0008]
skills: [r-develop, r-go, r-record, r-review]
roadmap: [W-1]
proposals: []
---

# Read a flag after a repository name

## Plan

`r-plan` was not invoked. The defect row W-1 names the file and the test.

## Develop

`parseInterspersed` in `internal/cli/cli.go` parses flags, takes arguments without a dash as repositories, and parses again. `--` ends the flags. `flag_order_test.go` has four tests. Two failed on the old code. The README states the rule.

## Review

Gates ran with `TOOLS=host`, because the Podman containers here do not trust the proxy certificate. All six passed, none skipped. Diff coverage is 100%. The six check skills found no listener, secret, personal data, or screen change. Left alone: a flag value of `--`.

## Release

The merge of the branch `claude/project-thread-7otgov-flag-order` into `main` ships this slice.
