---
id: H-2026-12-22-shared-settings
title: The Makefile uses the settings of RalfSkills v0.44.0
status: closed
adrs: []
skills: [r-develop, r-github-pipeline, r-review, r-record]
roadmap: []
proposals: []
---

# The Makefile uses the settings of RalfSkills v0.44.0

## Plan

`r-plan` was not invoked: the owner chose the settings in the discussion of the divergences on 2026-12-22.

## Develop

The Makefile uses `IMAGE_FROM_DIST`, `GO_COVERAGE`, and `HOST_TARGETS` (`schedule`, `unschedule`) in place of its own copies. Lines without effect are gone. `.editorconfig` follows the template. `.gitignore` names `.idea/`.

## Review

`make gates` passed. The cloud session could not build the image, because its network blocks the package host. The `build` job of CI builds it

## Release

One pull request on `claude/project-thread-4ocdh8`.
