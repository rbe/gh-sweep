# Glossary

Each row is one term that the user and the agents use for one thing. `r-record` writes each row. The communication contract says when an agent reads this file.

| Term | Meaning | Path |
| --- | --- | --- |
| action | One write flag or read-only flag of the tool, held as one `Action` that the command line and the checklist both read. | `internal/sweep/sweep.go` |
| action menu | The menu that `m` opens in the checklist; it runs the same actions as the flags, in the marked repositories. | `internal/ui/actions.go` |
| ADR | An architecture decision record: one file that states a rule for every change, with the reason. | `docs/adr/` |
| advice | The numbered report that `--advice` prints about the largest repositories, expired artifacts, old artifacts, and large artifacts. | `internal/project/advice.go` |
| artifact | A file that a GitHub Actions workflow run uploads; it counts against the Actions storage quota until it is deleted. | `internal/project/artifact_list.go` |
| board | The files that record open work and rules: the roadmap, the ADRs, the history files, the glossary, and `docs/ids.yaml`. | `docs/` |
| cache | A GitHub Actions cache entry that the tool lists and deletes by its id. | `internal/project/caches.go` |
| checklist | The terminal screen where the user marks repositories, artifacts, and caches and then deletes them. | `internal/ui/app.go` |
| clean shortcut | One of the flags `--clean-all`, `--clean-artifacts`, and `--clean-images`, which delete everything of their kind in each repository with no filter. | `internal/sweep/clean.go` |
| CI | Continuous integration: the GitHub Actions workflow that runs `make` targets. | `docs/pipeline-rules.md` |
| deletion log | The file `gh-sweep/deletions.jsonl` beside the preferences file, which gets one JSON line for each entry that a real delete removed. | `internal/project/deletion_log.go` |
| dry run | The flag `--dry-run`, which opens the checklist or runs a write flag and sends no delete request. | `internal/cli/cli.go` |
| expired artifact | An artifact that can no longer be downloaded but still counts against the Actions storage quota. | `internal/project/artifact_list.go` |
| gate | One of the six checks `make editorconfig`, `make format`, `make lint`, `make test`, `make integration`, and `make coverage`; `make gates` runs all six. | `Makefile` |
| gh | The GitHub command line tool that gh-sweep calls for every GitHub request, and whose token it uses. | `internal/gh/client.go` |
| gh-sweep | The terminal checklist that deletes GitHub Actions artifacts and caches, and the name of its binary. | `cmd/gh-sweep/main.go` |
| GH_TOKEN | The environment variable that carries the GitHub token; `make run` fills it from the keyring of the host. | `Makefile` |
| history file | The record of one closed task: what each stage did and what each gate returned. | `docs/history/` |
| large artifact | An artifact at or above the large size, which is 50 MB by default and which the preferences change. | `internal/project/advice.go` |
| mock-gh | The fake `gh` program that the tests put on `PATH`, so that no test calls GitHub. | `test/mock-gh` |
| old artifact | An active artifact that was created more than the old days ago, which is 5 days by default. | `internal/project/advice.go` |
| Podman | The only container engine of this project. | `Makefile` |
| image build minutes | The preference that keeps an untagged image version created this close to a version that stays, because it is a platform part of that image. | `internal/project/packages.go` |
| preferences | The thirteen values that the user can change on the preferences screen and that the command line reads too. | `internal/project/preferences.go` |
| preferences file | The file `gh-sweep/preferences.json` in the user configuration directory, which keeps the preferences between runs. | `internal/project/preferences.go` |
| project | One repository with its artifacts and caches, as the checklist shows it. | `internal/project/project.go` |
| proposal | A file in `docs/proposals/` that holds work for later. | `docs/proposals/` |
| report | The output of `--summary`, `--usage`, `--artifact-list`, or `--advice`, which prints text, JSON, or CSV and deletes nothing. | `internal/cli/usage.go` |
| roadmap row | One row of `docs/ROADMAP.md`: a feature, a defect, or a question that is not done. | `docs/ROADMAP.md` |
| scheduled clean | The launchd agent that `make schedule` writes on a Mac, which runs the installed launcher with write flags every day. | `scripts/schedule.sh` |
| skipped repository | A repository for which `gh` gave an error; the report prints a line for it, goes on, and ends with exit status 1. | `internal/project/skipped.go` |
| stale repository | A repository whose last push is older than a given number of days, as `--stale-list` shows it. | `internal/gh/stale.go` |
| summary | The report that `--summary` prints: one line for each repository with its artifacts, caches, and size. | `internal/cli/report.go` |
| sweep | The package that holds the actions of the flags, which the command line and the checklist share. | `internal/sweep/` |
| wipe | The delete of everything in a marked repository, which the checklist confirms before it sends the requests. | `internal/ui/app.go` |
