---
id: H-2026-12-06-podman-go-run
title: Go runs through the RalfSkills runner, Podman only
status: closed
adrs: [ADR-0002]
skills: [r-develop, r-go, r-review, r-record]
roadmap: []
proposals: []
---

# Go runs through the RalfSkills runner, Podman only

## Plan

`r-plan` was not invoked. On 6 December 2026 the owner asked to fix the adoption report findings. The own `go-run` and `go-run-rw` lines of the Makefile did not carry `PODMAN_NET_ARGS`. The owner chose on 6 December 2026 that gh-sweep uses Podman only, as RalfSkills says.

## Develop

The Makefile sets `GO_RUN_ARGS = -e CGO_ENABLED=0` and runs Go through `$(GO)` and `$(GO_RUN)` of `go.mk`. `CONTAINER_ENGINE`, `go-run`, `go-run-rw`, `SRC_MOUNT`, `CLEAN_MOUNT`, and the own host-mode block are gone. `make run` and `make clean` call `podman`. [ADR-0002](../adr/ADR-0002.md) now says Podman only, and `docs/pipeline-rules.md` has no engine divergence. `apm.yml` pins RalfSkills v0.23.0.

## Review

`make gates` passed in Podman mode in a cloud session on 6 December 2026, without the earlier engine wrapper: editorconfig, format, lint, test of 7 Go packages, integration, and coverage. `make bin/gh-sweep` built a binary that prints its help. The change adds no listener, no secret, and no personal data.

## Release

The owner merged gh-sweep#43 on 6 December 2026, after rbe/ralfskills#67. The pin moved from commit fb3c517 to the tag v0.23.0 in the next pull request.
