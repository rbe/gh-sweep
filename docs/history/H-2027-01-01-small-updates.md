---
id: H-2027-01-01-small-updates
title: The small updates of the Go modules
adrs: []
skills: [r-plan, r-component-upgrade, r-go, r-review, r-record]
roadmap: []
proposals: []
---

# The small updates of the Go modules

## Plan

Each Go module moves to the newest version that stays on its present line and works with Go 1.22. Out of scope: Go itself, the base image, and the successors of the three Charm libraries. Each of these is a major update with its own pull request.

- size: normal, because a dependency changes and no code does.
- boundary: `internal/` uses the Charm libraries for the screen. Only `go.mod` and `go.sum` change, and no package gets a new import.

Points of the plan, each updated, or skipped with a reason:

1. `bubbletea` 1.2.4 to 1.3.4. Version 1.3.5 and later need Go 1.23 or newer.
2. `lipgloss` 1.0.0 to 1.1.1.
3. The indirect modules, as far as Go 1.22 allows.

Security: an update of a library that reads the keyboard and writes the terminal, no new input and no secret. Privacy, API, design, performance: not touched. Observability: no message changes.

## Develop

Not invoked yet.

## Review

Not invoked yet.
