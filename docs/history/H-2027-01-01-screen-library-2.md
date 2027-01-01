---
id: H-2027-01-01-screen-library-2
title: Version 2 of the screen library
adrs: []
skills: [r-plan, r-component-upgrade, r-go, r-develop, r-review, r-record, r-security, r-privacy, r-ux-ui-design, r-api-design, r-observability, r-performance]
roadmap: []
proposals: []
---

# Version 2 of the screen library

## Plan

The screen uses version 2 of Bubble Tea, Bubbles, and Lip Gloss, and it looks and reacts as before. Out of scope: new functions of version 2, such as the mouse, and a change of any screen or key.

- size: normal, because 8 files of one package change for a new library interface.
- boundary: only `internal/ui` imports the three libraries. The functions of the screens get the name of a key as text, and `Update` is the one place that turns a message of the library into that text.

The three libraries moved to `charm.land`, and version 1 is deprecated. They depend on each other, so they move in one change. The indirect modules then move to the newest versions that work with Go 1.27.

Breaking changes that the project uses:

- `View` returns a `tea.View` and no text. The full screen is a field of it and no option of the program.
- A key press is `tea.KeyPressMsg`, with new fields. The space bar has the name `space`.
- Pasted text has its own message `tea.PasteMsg`.
- The width of a text field is set with `SetWidth`.

Points of the plan:

1. The three libraries: updated, or skipped with a reason.
2. The indirect modules: updated, or skipped with a reason.
3. Every test keeps what it checks. Only the code that makes a key or reads the view follows the new interface.
4. The screens and the keys are the same as before, compared in a terminal.
5. Pasted text reaches every text field that takes it today, and it reaches no list and no question.

Security: a pasted text must never answer a question or start a deletion. Privacy, API, and performance: not touched. Design: the same screens. Observability: no message changes.

## Develop

Not invoked yet.

## Review

Not invoked yet.
