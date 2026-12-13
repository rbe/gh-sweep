---
id: H-2026-12-13-deletion-log
title: Write a deletion log
status: closed
adrs: [ADR-0019, ADR-0021]
skills: [r-develop, r-go, r-privacy, r-record, r-review]
roadmap: [W-19]
proposals: []
---

# Write a deletion log

## Plan

`r-plan` was not invoked. The owner asked for a log of each real delete. [ADR-0021](../adr/ADR-0021.md) records the rule.

## Develop

`project.DeletionLog` appends one JSON line after each successful delete. `sweep.Entry.Deletion` marks the entries that delete, and `sweep.Apply`, the checklist delete, and the action menu write the line. `deletion_log_days` (90, 0 turns it off) drops old lines. A failed write gives one warning. Tests cover the format, the pruning, the failure, and the three sources.

## Review

Gates ran with `TOOLS=host`, because the Podman containers here do not trust the proxy certificate. All six passed, none skipped. Diff coverage is about 90%: the uncovered lines are error branches of file reads. privacy: no token, no personal data. Not run: the launcher mount, which needs Podman.

## Release

The merge of the branch `claude/project-thread-7otgov-deletion-log` into `main` ships this slice.
