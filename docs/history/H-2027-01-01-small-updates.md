---
id: H-2027-01-01-small-updates
title: The small updates of the Go modules
adrs: []
skills: [r-plan, r-component-upgrade, r-go, r-review, r-record, r-security, r-privacy, r-ux-ui-design, r-api-design, r-observability, r-performance]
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
4. `bubbles` 0.20.0: skipped in this change. Version 0.21.0 and later need Go 1.23 or newer. It follows after the update of Go.

Security: an update of a library that reads the keyboard and writes the terminal, no new input and no secret. Privacy, API, design, performance: not touched. Observability: no message changes.

## Develop

Skill used: r-go. No Go file changed. Each commit passed all six gates and the build of both programs before the next one.

| Component | Before | Now | Result |
| --- | --- | --- | --- |
| bubbletea | 1.2.4 | 1.3.4 | updated |
| lipgloss | 1.0.0 | 1.1.1 | updated |
| go-colorful | 1.2.0 | 1.5.0 | updated |
| go-isatty | 0.0.20 | 0.0.24 | updated |
| go-runewidth | 0.0.16 | 0.0.25 | updated |
| termenv | 0.15.2 | 0.16.0 | updated |
| golang.org/x/sync | 0.9.0 | 0.11.0 | updated |
| golang.org/x/sys | 0.27.0 | 0.30.0 | updated |
| golang.org/x/text | 0.3.8 | 0.22.0 | updated |
| charmbracelet/x/ansi | 0.4.5 | 0.8.0 | updated |
| bubbles | 0.20.0 | 0.20.0 | waits for Go |

New indirect modules, which the updated libraries need: colorprofile, x/cellbuf, uax29, and terminfo.

- Decided: `uax29` stays at 2.2.0, the version that `go-runewidth` 0.0.25 names, because a newer one is not tested with it. If wrong: one indirect module is older than possible.
- The release notes name no breaking change that the code uses.

## Review

- security: no secret and no new input. `golang.org/x/text` moves away from 0.3.8. Pull request 96 wants 0.39.0, which needs Go 1.25.
- privacy: not touched, no stored or shown data changes.
- ux-ui-design: the old and the new program drew the same 16 screens, in text and colour, in a terminal of 100 by 30 with test data.
- api-design: not touched, no exported name changes.
- observability: not touched, no message changes.
- performance: no claim, no data path changes.
- finding, fixed: the plan did not name `bubbles`. Point 4 names it now.
- finding, fixed: the reason for `uax29` was missing. The Develop section has it now.
- gates: all six passed. Skipped tests: unknown, because the test command prints no list.
- not run here: the build of the image and its smoke check, because this machine cannot reach the package servers of Debian and GitHub. CI runs both.
- plan: proven: `bubbletea` 1.3.4, by `make gates`, `make build`, and the comparison of the screens.
- plan: proven: `lipgloss` 1.1.1, by `make gates`, `make build`, and the comparison of the screens.
- plan: proven: the indirect modules, by `make gates`, `make build`, and the comparison of the screens.
- plan: proven: `bubbles` stays at 0.20.0, by `go.mod`.
- regression: none, this change fixes no fault.
- left alone: Go, the base image, and the successors of the three Charm libraries.
