---
id: H-2027-01-01-screen-library-2
title: Version 2 of the screen library
adrs: [ADR-0004, ADR-0015, ADR-0019, ADR-0023]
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
5. Pasted text reaches the text fields of the prompt, the preferences, and the filter form. It reaches no list, no filter, and no question, also not the field for the typed word of a deletion.

Security: a pasted text must never answer a question or start a deletion. Privacy, API, and performance: not touched. Design: the same screens. Observability: no message changes.

## Develop

Skill used: r-go. `View` names the full screen now, and `screenText` draws the text as before. The new file `input.go` holds what turns a key or a paste of the library into the names that the screens know.

| Component | Before | Now | Result |
| --- | --- | --- | --- |
| Bubble Tea | 1.3.4 | 2.4.2 | updated |
| Bubbles | 0.20.0 | 2.2.2 | updated |
| Lip Gloss | 1.1.1 | 2.1.2 | updated |
| indirect modules | see `go.mod` | newest for Go 1.27 | updated |

`clipboard` 0.1.4 and `cancelreader` 0.2.2 are already the newest versions. `golang.org/x/text` is gone, because no library needs it any more.

- Decided: a paste does not fill the field for the typed word of a deletion, so the owner types the word. Version 1 put brackets around a paste, so the word never matched either. Ctrl+v fills the field of the checklist as before where a clipboard tool exists, and the image has none. If wrong: the paste does nothing.
- Decided: pasted text has no brackets any more in the prompt, the preferences, and the filter form, because version 1 made a pasted repository name invalid. If wrong: nothing is lost.
- Decided: a name of a key that a field does not know, such as `f1`, types nothing. Version 1 typed the letters "f1". If wrong: nothing is lost.
- Decided: text that a terminal sends without the marks of a paste counts as typed keys, one by one, because version 2 cannot tell them apart. Version 1 took a burst of letters as one key. If wrong: a pasted "y" in such an old terminal answers a question.

## Review

- security: no secret, no new command. A paste answers no question and starts no deletion, as `TestAPasteChangesNoListNoFilterAndNoQuestion` shows. The new modules come from the projects that their names say.
- privacy: not touched.
- ux-ui-design: 89 screens of 7 rows of keys have the same text and colours in the old and the new program, in a terminal of 100 by 30 with test data.
- api-design: not touched, no name that another program uses changes.
- observability: not touched, no message changes.
- performance: no claim.
- finding, fixed: shift with the space bar typed the words "shift+space" into a field.
- finding, fixed: shift or ctrl with enter did not work as enter.
- finding, fixed: a paste filled the field for the typed word of a deletion.
- finding, fixed: ctrl+c did not stop the program on a keyboard layout that is not Latin, in a terminal with the new key protocol.
- finding, fixed: three ways of a paste had no test.
- finding, fixed: a character of two parts, such as a letter with its own accent mark, was not typed.
- gates: all six passed before and after. Skipped tests: unknown, because the test command prints no list.
- not run here: the build of the image and its smoke check, because this machine cannot reach the package servers of Debian and GitHub. CI runs both.
- plan: proven: the three libraries, by `make gates` and `make build`.
- plan: proven: the indirect modules, by `make gates` and `make build`.
- plan: proven: every test keeps what it checks, by the diff of the tests, which changes only keys, imports, and the call that reads the screen.
- plan: proven: the same screens and keys, by the comparison in a terminal and `TestShiftAndCtrlDoNotChangeTheSpaceBarAndTheEditingKeys`.
- plan: proven: the paste, by the five tests with `APaste` in the name.
- regression: none, this change fixes no fault of the project.
- left alone: the mouse and the other new functions of version 2.
