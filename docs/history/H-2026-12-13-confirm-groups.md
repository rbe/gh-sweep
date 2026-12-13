---
id: H-2026-12-13-confirm-groups
title: Split the confirm screen into delete groups
status: started
adrs: [ADR-0004, ADR-0019, ADR-0023]
skills: [r-develop, r-go, r-record, r-review, r-ux-ui-design]
roadmap: [W-2]
proposals: [P-1]
---

# Split the confirm screen into delete groups

## Plan

The slice starts from [P-1](../proposals/P-1.md). Its open question is answered by the coordinator of the owner: a skipped group is not deleted and is unchecked in the list. The owner confirms this in the pull request. [ADR-0023](../adr/ADR-0023.md) records the rule.

## Develop

`project.DeleteGroupOf` sorts an entry. The confirm screen shows the repository lines and the group lines, and up, down, and space skip a group. The total and the typed confirmation use the confirmed groups. A skipped group is unchecked and not deleted. Tests cover both scopes, dry and real runs, and the typed confirmation.

## Review

Gates ran with `TOOLS=host`, because the Podman containers here do not trust the proxy certificate. All six passed, none skipped. Diff coverage is about 95%. ux-ui: keyboard only, state in words, empty state is an error status, English text. Left alone: the confirm of the action menu.

## Release

Not invoked yet.
