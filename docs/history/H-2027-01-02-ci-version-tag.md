---
id: H-2027-01-02-ci-version-tag
title: Let CI tag each new version
adrs: []
skills: [r-plan, r-develop, r-review, r-release, r-github-pipeline, r-project-setup]
roadmap: [W-2027-01-02-4fw]
proposals: []
---

# Let CI tag each new version

## Plan

The CI job `release-tag` tags each new version of gh-sweep. `TAG_VERSION_FILE` names `apm.yml`, whose version 0.1.0 equals the newest tag v0.1.0. Out of scope: a new version, and a publish.

- Question: may CI set the tag here? Answer of the owner on 2027-01-02 about the open items of the adoption report: "Yes fix the seven small items."

- size: normal, because it changes what the pipeline does after a merge.
- boundary: the setting stands in the `Makefile`, and `tag.mk` of `r-github-pipeline` reads it. The version has one owner, `apm.yml`.

## Develop

The `Makefile` sets `TAG_VERSION_FILE = apm.yml`, and `docs/pipeline-rules.md` says so.

- Decided: the version stands in `apm.yml`, because the project has no other file with a version and the contract of `TAG_VERSION_FILE` names that file as an example. If wrong: one line names another file.

## Review

- `make gates` passed on this machine: editorconfig, format, lint, test, integration, and coverage. `make integration` has no tests here.
- `make links-check` and `make ids` passed.
- security: no secret, no new input, and no new command in the diff.
- privacy: no personal data in the diff.
- ux-ui-design: does not apply, no screen changed.
- api-design: does not apply, no route and no export changed.
- observability: does not apply, no program text changed.
- performance: does not apply, no data is read.
- finding: none. The agent `r-reviewer` read the branch.
- left alone: nothing.
- plan: proven: CI tags each new version of the project, `make -n release-tag` prints the recipe that pushes the tag.
- plan: proven: the version equals the newest tag, `git ls-remote --tags origin` shows v0.1.0 and `apm.yml` has 0.1.0.
- regression: none, this change fixes no fault.
