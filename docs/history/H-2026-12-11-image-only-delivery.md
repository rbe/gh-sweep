---
id: H-2026-12-11-image-only-delivery
title: gh-sweep delivers only the container image, built from the tested binaries
status: started
adrs: [ADR-0002]
skills: [r-develop, r-github-pipeline, r-go, r-record]
roadmap: []
proposals: []
---

# gh-sweep delivers only the container image, built from the tested binaries

## Plan

`r-plan` was not invoked. On 11 December 2026 the owner decided that gh-sweep delivers only the container image, as requirement R-202 of RalfSkills says. The native install and the divergence "no `publish-github` job" go.

## Develop

`make build` cross-compiles static Linux binaries for amd64 and arm64 into `build/dist/linux-<arch>/gh-sweep`, then runs `make image-ci`. The `Containerfile` has no Go stage and copies the binary with `ARG TARGETARCH`. `IMAGE_PREPARE` builds the context `build/image-context`. `make install` writes the image launcher, with `INSTALL_LAUNCHER = 1`, an empty `HOST_PORT`, and `LAUNCH_ARGS = -e GH_TOKEN`. The target `bin/gh-sweep` and the copy to `~/.local/bin` are gone. `ADR-0002`, `README.md`, `CLAUDE.md`, and `docs/pipeline-rules.md` name the image delivery.

## Review

Not invoked yet.

## Release

Not invoked yet.
