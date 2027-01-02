# Pipeline rules

The rules of the pipeline stand once, in the skills `r-project-setup` (the Make contract) and `r-github-pipeline` (the GitHub contract, the publish rules with `AUTO_PUBLISH`, versions, cleanup, and retention). This file does not repeat them. It holds only the facts of this repository and its divergences.

## This repository

This repository is gh-sweep, a Go terminal program. It ships as a container image on GHCR, and `make install` writes a launcher that runs the image.

| | |
| --- | --- |
| Image | `ghcr.io/rbe/gh-sweep` |
| Default branch | `main` |
| Toolchain | Go 1.27 in the image `docker.io/library/golang:1.27-trixie`, run through Podman |

The final image also holds the GitHub CLI `gh`, because the program starts it. [ADR-0001](adr/ADR-0001.md) says that only `internal/gh` reaches GitHub, through `gh`.

There is no `docs` job, because the project renders no docs.

`TAG_VERSION_FILE` names `apm.yml`, because the project has no other file with a version. After a merge to the default branch that raises the version there, the CI job `release-tag` creates the tag `vX.Y.Z`. The tag starts no workflow.

## Divergences

None.
