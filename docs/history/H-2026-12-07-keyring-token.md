---
id: H-2026-12-07-keyring-token
title: gh-sweep reads the keyring token without gh on the host
status: started
adrs: []
skills: [r-develop, r-github-pipeline, r-review, r-record]
roadmap: []
proposals: []
---

# gh-sweep reads the keyring token without gh on the host

## Plan

`r-plan` was not invoked. On 7 December 2026 the owner decided that the token comes from the macOS Keychain into the container as `GH_TOKEN` only, never in a file or a volume. Before, `make auth`, `make token`, and `RUN_PREPARE` ran `gh` of the host, a recorded divergence of `docs/pipeline-rules.md`.

## Develop

RalfSkills v0.29.0 adds `make gh-token`, `make gh-login`, and `GH_TOKEN_FROM_KEYRING` to `sdlc.mk`. `RUN_PREPARE` is now `$(GH_TOKEN_FROM_KEYRING)`. The own targets `auth` and `token` and the divergence entry are gone. `README.md` names `make gh-login` and `make gh-token`.

## Review

`make gates` passed in Podman mode in a cloud session on 7 December 2026. A fake `security` printed a `go-keyring-base64:` value, and `make gh-token` printed the decoded token. No run used the real macOS Keychain.

## Release

Not invoked yet.
