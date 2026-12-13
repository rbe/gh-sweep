# gh-sweep

A terminal checklist for deleting GitHub Actions artifacts and caches.

The screen is built with [Charmbracelet](https://github.com/charmbracelet): Bubble Tea runs the program, Lip Gloss draws the colors, and Bubbles provides the text prompt. GitHub itself is still the `gh` CLI.

The first screen is a list of repositories. Check one or more and delete everything in them, or open a repository and check individual artifacts and cache entries.

Expired artifacts cannot be downloaded, but they still count against the Actions storage quota. A few large files usually hold most of the bytes, so deletes run largest-first. GitHub recalculates usage every 6–12 hours, which means a deploy can still report a full quota after the deletes have succeeded.

The source code has this layout. [ADR-0016](docs/adr/ADR-0016.md) names which package may import which.

| Directory | What it holds |
| --- | --- |
| `cmd/gh-sweep` | The program entry. It calls `internal/cli`. |
| `internal/cli` | The flags, their checks, the reports, the settings change, and the run of an action. |
| `internal/ui` | The checklist screen. |
| `internal/sweep` | The actions of the flags, which the command line and the checklist share. |
| `internal/gh` | The calls of the GitHub CLI. |
| `internal/project` | A repository, its artifacts and caches, the filters, and the lines of the reports. |
| `internal/format` | Sizes, times, and refs as text on screen. |
| `test/mock-gh` | The fake `gh` that the tests put on `PATH`. |

## Requirements

- macOS or Linux, with GNU make (the `make` that ships with both)
- Podman
- [GitHub CLI](https://cli.github.com) 2.40 or newer, logged in, when you run the tool on the host
- a token with the permissions of the table in [Token permissions](#token-permissions)

Go does not need to be installed. `make build` and `make test` compile inside `docker.io/library/golang:1.22-bookworm`. `make build` writes Linux binaries to `build/dist`. The Go cache is kept in the container volumes `gh-sweep-gocache` and `gh-sweep-gomod`, not in the project directory. `make clean` removes `build/`, those volumes, and a leftover `.cache` from an older build. `make clean FORCE=1` also force-removes the `gh-sweep` image and any containers still using it. On macOS that directory belongs to the container user, so `make clean` deletes it from inside the container.

## Token permissions

gh-sweep uses the token of `gh`. A fine-grained personal access token works for each flag in the table. Give the token access to the repositories you name. Log in with it as `gh auth login --with-token < token.txt`, or set `GH_TOKEN`. The classic scope is the fallback for a classic token or for the token of `gh auth login`.

| What | Fine-grained permission | Classic scope |
| --- | --- | --- |
| Checklist, `--summary`, `--usage`, `--artifact-list` | Repository: Actions read, and write to delete | `repo` |
| `--retention-days`, `--actions-pr-approval` | Repository: Administration read and write | `repo`, and admin access to the repository |
| `--delete-runs`, `--delete-run-logs` | Repository: Actions read and write | `repo` |
| `--delete-caches` | Repository: Actions read and write | `repo` |
| `--cache-usage` | Repository: Actions read, and Administration read for the retention limit | `repo`, and `admin:repository` for both limits |
| `--delete-releases`, `--delete-release-assets` | Repository: Contents read and write | `repo` |
| `--delete-package-versions` | **Does not work with a fine-grained token.** Use a classic token. | `read:packages` and `delete:packages` |
| `--delete-codespaces` | Repository: Codespaces read and write | `codespace` |
| `--billing` | User: Plan read. With `--org`: Organization: Administration read | The REST API description names no scope. |
| `--delete-merged-branches` | Repository: Contents read and write, Pull requests read | `repo` |
| `--delete-deployments` | Repository: Deployments read and write | `repo`, or `repo_deployment` for the deployment calls |
| `--delete-unused-environments` | Repository: Actions read, Deployments read, Administration write | `repo` |
| `--stale-list` | Repository: Metadata read | `repo` for private repositories |
| `--archive` | Repository: Administration write | `repo`, and admin access to the repository |

Each fine-grained token also has Repository: Metadata read. The REST endpoints of GitHub Packages are not in the list of endpoints that accept a fine-grained token, so `--delete-package-versions` needs a classic token. With the token of `gh auth login`, add the scopes with `gh auth refresh -s read:packages,delete:packages`. The table comes from the GitHub data files `fine-grained-pat.json` and `fine-grained-pat-permissions.json` (repository github/docs) and from the REST API description (repository github/rest-api-description), read on 2026-11-28. [docs/token-permissions.md](docs/token-permissions.md) lists each endpoint with its permission. The tests of this project do not call GitHub, so no test proves the table. `gh repo list`, which gh-sweep runs when no repository is named, uses the GraphQL API of GitHub. It is expected to list only the repositories that the fine-grained token can access, but this is not tested.

## Install

```bash
make build
make install
```

`make build` cross-compiles static Linux binaries for amd64 and arm64 into `build/dist`, then builds the image from them. `make` with no target prints the targets. `make install` writes the launcher `~/.local/bin/gh-sweep`, which runs the image with Podman, and needs no root. `PREFIX` and `DESTDIR` still work. If that directory is not on your `PATH` yet, add `export PATH="$HOME/.local/bin:$PATH"` to your shell startup file. The launcher passes `GH_TOKEN` to the container by name. When `GH_TOKEN` is empty in your shell, the launcher reads the token from the keyring, as `make run` does.

## Scheduled clean

On a Mac, launchd can run a clean every day with no terminal. gh-sweep runs in a container, so the schedule is written on the host. Install the launcher first with `make install`, then:

```bash
make schedule ARGS="--clean-artifacts --mine --older-than 5" TIME=03:00
make unschedule
```

`make schedule` writes `~/Library/LaunchAgents/com.user.gh-sweep.plist`, which calls the launcher `~/.local/bin/gh-sweep` (or `$PREFIX/bin/gh-sweep`) with `ARGS` every day at `TIME` (default 03:00, 24-hour `HH:MM`). It then loads the agent with `launchctl bootstrap gui/<uid>`. Run again with other values to replace the schedule. `SCHEDULE_LABEL` changes the label `com.user.gh-sweep`. launchd writes standard output and standard error to `~/Library/Logs/gh-sweep/launchd.out.log` and `launchd.err.log`. Nothing rotates these two files, so delete them now and then.

`make schedule` refuses these cases and writes nothing:

- The host is not macOS.
- `ARGS` has no write flag or clean shortcut, such as `--clean-all` or `--delete-runs`. A scheduled run has no terminal, so it cannot open the checklist, and a report flag would only print. `--dry-run` is allowed.
- `ARGS` names no repository. Pass `owner/name`, `--mine`, `--org NAME`, or `--user NAME`.
- `TIME` is not `HH:MM`, or the launcher is not installed, or `podman` is not found.

The settings flags `--retention-days` and `--actions-pr-approval` are not scheduled.

What I found about the token of a run with no terminal. I read the code of the launcher in the `Makefile` and in `.claude/skills/r-github-pipeline/sdlc.mk`, and I did not run it on a Mac:

- The launcher reads the token itself with `security find-generic-password -s gh:github.com -w` when `GH_TOKEN` is empty. It needs no terminal and no `gh` on the host. `-t 0` fails under launchd, so the launcher starts Podman without a pseudo-terminal, which a write flag does not need.
- The agent runs in your login session (`gui/<uid>`), so the login keychain is open while you are logged in. I assume this. macOS may ask once whether `security` may read the item. Nobody can answer that prompt in a scheduled run, so open a terminal and run the launcher once with the same flags first, and choose "Always Allow".
- If the keychain gives no token, `GH_TOKEN` stays empty, `gh` in the container fails with "gh is not logged in", and the run ends with status 1 and a line in `launchd.err.log`. Nothing is deleted. The agent sets a `PATH` that names the folder of `podman`, because launchd starts with a short `PATH`.
- On a Mac, Podman needs a running machine (`podman machine start`). If it is stopped, the run fails the same way. I assume this.

## Podman

The Makefile runs Go and the image in Podman. The checklist needs a terminal.

```bash
make gh-login
make run ARGS="rbe/erechnung"
```

`make gh-login` saves a token that you paste in the system keyring (macOS Keychain, or the Secret Service on Linux), service name `gh:github.com`. A login of `gh auth login` on the host since gh 2.40 is in the same item, so it also works. The container cannot read that keyring, so `make run` and the launcher read the token on the host with `make gh-token` and gives the container the variable `GH_TOKEN`. The host needs no `gh`. The value is in no file and not on a command line, but `podman inspect` shows it while the container runs. `make gh-token` prints the same value. With no repository argument, gh-sweep lists the repositories of the logged-in user.

An existing `GH_TOKEN` in the environment is used as-is and the keyring is not read.

## Usage

```bash
gh-sweep                              # repositories of the logged-in user
gh-sweep rbe/erechnung                # one repository
gh-sweep rbe/erechnung other/app      # several repositories
gh-sweep --org my-org                 # pick from an organization
gh-sweep --mine                       # same list as with no arguments
gh-sweep owner/repo --artifacts-only
gh-sweep owner/repo --caches-only
gh-sweep owner/repo --dry-run
```

A flag may stand before or after a repository name, and between repository names. `--` ends the flags, and each argument after it is a repository name.

### Clean shortcuts

```bash
gh-sweep --clean-all owner/repo                # artifacts, caches, and container images
gh-sweep --clean-all --user name               # the same in every repository of a user
gh-sweep --clean-all --mine --top 5            # the same in your 5 largest repositories
gh-sweep --clean-artifacts owner/repo other/app
gh-sweep --clean-images --dry-run owner/repo
```

A shortcut deletes everything of its kind in each repository, then exits. It needs no filter: it works as if `--keep 0` were given. `--clean-all` deletes all artifacts, all caches, and the container image versions of the repository. `--clean-artifacts` deletes only artifacts. `--clean-images` deletes only container image versions. `--older-than N` keeps entries that are N days old or newer. `--keep N` keeps the newest N artifacts of each name and the newest N versions of each image. `--keep` does not apply to caches. `--top N` runs the shortcut only in the N repositories with the most storage in artifacts and caches. gh-sweep reads the storage of each repository first.

The container images of a repository are the container packages that GitHub links to it. gh-sweep reads them from the organization that owns the repository, or from your own account. Packages of another user are never deleted. The version tagged `latest` and the newest version always stay, as in `--delete-package-versions`. An untagged version created within 10 minutes of such a version also stays, because it is a platform version of a multi-platform image. The preferences field "image build, minutes" changes the 10 minutes. The Packages API needs a classic token, see [Token permissions](#token-permissions).

The action menu (`m`) offers the same three shortcuts.

### Summary

```bash
gh-sweep --summary                    # repositories of the logged-in user
gh-sweep --summary rbe/erechnung other/app
```

`--summary` prints one line for each repository, then a total line, and exits. It opens no checklist and deletes nothing. Put `--summary` before the repository names. The output is plain text on standard output:

```text
rbe/erechnung: artifacts 42, caches 7, size 3.4 GB
other/app: artifacts 3, caches 0, size 12.0 MB
total: artifacts 45, caches 7, size 3.4 GB
```

A repository with no artifact and no cache gets no line. When no repository has an entry, the tool prints only the total line, with zeros. The total line comes last. `--org`, `--user`, `--artifacts-only`, and `--caches-only` work as they do for the checklist. `--summary` together with `--dry-run` behaves as `--summary`. If `gh` gives an error for one repository, the tool skips that repository and finishes the summary. The skipped repository gets a line before the total line, with the first line of the error. The total counts only the repositories the tool read. Standard error then says how many repositories were skipped, and the exit status is 1:

```text
rbe/erechnung: artifacts 42, caches 7, size 3.4 GB
other/app: skipped, HTTP 403: Resource not accessible by personal access token
total: artifacts 42, caches 7, size 3.4 GB
```

An error before the first repository, for example when `gh` is not logged in, stops the tool before it prints a summary.

### Storage usage

```bash
gh-sweep --usage                      # repositories of the logged-in user
gh-sweep --usage rbe/erechnung other/app
```

`--usage` prints one line for each repository, largest first, then a total line, and exits. It deletes nothing:

```text
rbe/erechnung: size 3.4 GB (3650722201 bytes), artifacts 3.1 GB, expired artifacts 1.2 GB, caches 300 MB, share 99.7%
other/app: size 12.0 MB (12582912 bytes), artifacts 12.0 MB, expired artifacts 0 B, caches 0 B, share 0.3%
total: size 3.4 GB (3663305113 bytes), artifacts 3.1 GB, expired artifacts 1.2 GB, caches 300 MB
```

The size is the sum of the artifacts and the caches that the API lists. A repository with no artifact and no cache gets no line.

### Artifact list

```bash
gh-sweep --artifact-list rbe/erechnung
```

`--artifact-list` prints one line for each artifact, then a total line, and exits. It deletes nothing and reads no cache. The artifacts of a repository stand largest first. Dates are UTC, and `-` is a date that GitHub did not give:

```text
rbe/erechnung: dist #2207435, size 512 MB, created 2026-11-20, expires 2027-02-18, status active
rbe/erechnung: coverage #2101113, size 40.0 MB, created 2026-08-01, expires 2026-10-30, status expired
total: artifacts 2, size 552 MB, expired 1, expired size 40.0 MB
```

`--artifact-list` shows the workflow of each artifact. It reads the name of each workflow run once. If the run is gone, the workflow is `-`. A large artifact ends its line with `, large`. By default an artifact is large from 50 MB; the preferences change that. `--min-size 50MB` shows only the artifacts of that size or more, and the total counts only those. The size can be bytes, or a number with `KB`, `MB`, or `GB`.

`--usage --top 5` shows only the 5 largest repositories. The total line and the shares still count every repository.

Use only one of `--summary`, `--usage`, `--artifact-list`, and `--advice`. `--artifact-list` together with `--caches-only` is an error. Errors from `gh`, the skipped lines, and the other flags behave as for `--summary`.

### Advice

```bash
gh-sweep --advice                     # repositories of the logged-in user
gh-sweep --advice --org my-org
```

`--advice` prints numbered advice, then a total line, and exits. It deletes nothing:

```text
1. Largest repositories: rbe/erechnung (3.4 GB), other/app (12.0 MB).
2. Expired artifacts: 12, size 1.2 GB. They still count against the quota. In a repository of the checklist, x selects them.
3. Active artifacts older than 5 days: 4, size 300 MB. In a repository of the checklist, o selects them.
4. Artifacts of 50.0 MB or more: 3, size 2.1 GB. Upload fewer files, or set a shorter retention with --retention-days.
total: repositories 2, size 3.4 GB
```

A line with a count of 0 is left out. With nothing to say, the report prints `no advice: no expired, old, or large artifact, and no storage`. [ADR-0018](docs/adr/ADR-0018.md) holds the rules.

### Report formats and files

```bash
gh-sweep --summary --format json rbe/erechnung
gh-sweep --usage --format csv --mine > usage.csv
gh-sweep --artifact-list --format json rbe/erechnung > artifacts.json
```

`--format` takes `text` (the default), `json`, or `csv`. `--output` writes the report to a file and nothing to standard output. Both work only with `--summary`, `--usage`, `--artifact-list`, or `--advice`. Put them before the repository names. The launcher of `make install` mounts no folder of yours except `~/.config/gh-sweep`, so `--output` writes inside the container. Use `> FILE` with the launcher.

JSON is one object with the keys `report`, `rows`, `skipped`, and `total`. Sizes are bytes, and dates are RFC 3339 times in UTC, or `null`:

```json
{
  "report": "summary",
  "rows": [
    {
      "repository": "rbe/erechnung",
      "artifacts": 42,
      "caches": 7,
      "bytes": 3650722201
    }
  ],
  "skipped": [],
  "total": {
    "artifacts": 42,
    "caches": 7,
    "bytes": 3650722201
  }
}
```

CSV has a header record, one record for each row, and one record for each skipped repository. The last two columns are `result` (`ok` or `skipped`) and `error`. CSV has no total record. A skipped repository still makes the exit status 1. [ADR-0017](docs/adr/ADR-0017.md) lists the keys of each report.

### Repository settings

```bash
gh-sweep --retention-days 30 rbe/erechnung other/app
gh-sweep --actions-pr-approval deny --org my-org
gh-sweep --dry-run --retention-days 7 --actions-pr-approval allow --mine
```

`--retention-days N` sets the artifact and log retention to N days. This is the setting "Artifact and log retention" under Settings, Actions, General. GitHub applies the one value to checks, workflow runs, commit statuses, artifacts, and logs. A public repository accepts 1 to 90 days. The tool reads the maximum of each repository and refuses a larger value.

`--actions-pr-approval allow` or `deny` sets "Allow GitHub Actions to create and approve pull requests". The default `GITHUB_TOKEN` permission (read or write) stays as it is. GitHub says that `allow` can be a security risk.

The tool reads each setting first and prints one line for each repository and setting. It writes only a value that differs. With `--dry-run` it writes nothing and prints `would set`:

```text
rbe/erechnung: retention-days 90, set 30 (maximum 90)
other/app: retention-days 30, unchanged (maximum 90)
rbe/erechnung: actions-pr-approval allow, set deny
```

Name the repositories, or pass `--mine`, `--org`, or `--user`. With none of them, the tool changes nothing and exits with an error. Put the flags before the repository names. A settings flag together with `--summary`, `--usage`, or `--artifact-list` is an error. If one repository fails, for example because you are not an admin there, the tool prints the error, goes on with the next repository, and exits with status 1. An organization or enterprise policy can block either setting, and GitHub then refuses the change.

### Workflow runs

```bash
gh-sweep --dry-run --delete-runs --older-than 90 rbe/erechnung
gh-sweep --delete-runs --status failure --branch main rbe/erechnung
gh-sweep --delete-run-logs --older-than 30 --mine
```

`--delete-runs` deletes workflow runs. GitHub deletes the logs of a run together with the run. `--delete-run-logs` deletes only the logs and keeps the runs. Both flags take only runs with the status `completed`, so a run that still runs or waits stays. They print one line for each run, then a total line, and exit:

```text
rbe/erechnung: run 1234567 "CI", branch main, conclusion failure, created 2026-08-01, deleted
total: deleted 1 workflow runs
```

The filters select the runs. Give at least one:

- `--older-than N` takes runs created more than N days ago.
- `--branch NAME` takes runs of that branch.
- `--status VALUE` takes runs with that status or conclusion, such as `failure`, `cancelled`, or `success`.

GitHub gives at most 1,000 runs for one call with `--branch` or `--status`. Run the flag again to take more. With `--dry-run` the tool deletes nothing and prints `would delete`. Name the repositories, or pass `--mine`, `--org`, or `--user`. With none of them, the tool changes nothing and exits with an error. If one repository fails, the tool prints the error, goes on with the next repository, and exits with status 1. A deleted run cannot be restored.

### Caches

```bash
gh-sweep --dry-run --delete-caches --key-prefix node- rbe/erechnung
gh-sweep --delete-caches --branch dependabot/npm --older-than 7 --mine
gh-sweep --cache-usage rbe/erechnung other/app
```

`--delete-caches` deletes the caches that the filters select, prints one line for each cache, then a total line, and exits. Give at least one filter:

- `--key-prefix TEXT` takes caches whose key starts with TEXT.
- `--branch NAME` takes caches of the ref `refs/heads/NAME`.
- `--older-than N` takes caches last used more than N days ago.

```text
rbe/erechnung: cache 7 "node-Linux-abc", ref main, size 2.0 MB, last used 2026-11-13, deleted
total: deleted 1 caches, size 2.0 MB
```

The tool deletes each cache by its id, so a filter on the branch or the age keeps the caches of the same key on other refs. `--dry-run`, the guard against an empty target, and errors behave as for `--delete-runs`.

`--cache-usage` prints one line for each repository with the number and the size of the active caches, the storage limit, and the retention limit, then a total line. It deletes nothing and works with no repository argument:

```text
rbe/erechnung: caches 3, size 2.0 MB (2097152 bytes), storage limit 10 GB, retention limit 7 days
total: caches 3, size 2.0 MB (2097152 bytes)
```

The tool reads the limits from `actions/cache/storage-limit` and `actions/cache/retention-limit`. GitHub refuses the retention limit to a token without admin access. The line then says `unknown`, standard error gives the reason, and the exit status is 1.

### Releases, packages, and codespaces

```bash
gh-sweep --dry-run --delete-releases --keep 5 rbe/erechnung
gh-sweep --delete-release-assets --older-than 180 rbe/erechnung
gh-sweep --dry-run --delete-package-versions --package gh-sweep --untagged --mine
gh-sweep --delete-package-versions --package @acme/ui --package-type npm --keep 10 --org acme
gh-sweep --delete-codespaces --mine
```

`--delete-releases` deletes releases. The Git tags stay. `--delete-release-assets` deletes the files of releases and keeps the releases. An immutable release keeps its files, because GitHub refuses the delete. Both flags need `--keep N`, which keeps the newest N releases, or `--older-than N`, which takes releases created more than N days ago:

```text
rbe/erechnung: release 1234 "v1.0.0", tag v1.0.0, created 2026-01-01, assets 2, size 3.0 MB, deleted
total: deleted 1 releases, size 3.0 MB
```

`--delete-package-versions` deletes versions of one package. `--package NAME` names the package, and `--package-type` is `container` (the default), `npm`, `maven`, `rubygems`, `docker`, or `nuget`. Pass `--mine` for your own package or `--org NAME` for a package of an organization. Give at least one of `--untagged`, `--older-than N`, and `--keep N`. The newest version always stays. A version with the tag `latest` also stays: it is the last image published from `main`, and it stays until another build of `main` replaces it. GitHub refuses to delete a version of a public package with more than 5,000 downloads.

A multi-platform container image is a tagged index plus one untagged version for each platform. An untagged version created within the image build minutes (default 10) of a version that stays also stays, so that the tagged image still pulls. A platform version pushed more than that time before its index is not protected. Run `--dry-run` first.

`--delete-codespaces` deletes your stopped codespaces (state `Shutdown`). A codespace with uncommitted or unpushed changes stays, and a `kept:` line counts it. Pass `--mine` for all your codespaces, or name the repositories. `--older-than N` takes only codespaces last used more than N days ago. `--org` and `--user` are an error, because GitHub lists only the codespaces of the logged-in user.

`--dry-run` and the errors behave as for `--delete-runs`. A deleted release, package version, or codespace cannot be restored.

### Billed Actions usage

```bash
gh-sweep --billing                    # the logged-in user
gh-sweep --billing --org my-org
```

`--billing` prints the GitHub Actions items of the billing usage summary of this month, then a total line, and exits. It reads `users/NAME/settings/billing/usage/summary?product=Actions`, or `organizations/NAME/settings/billing/usage/summary?product=Actions` with `--org`. `--user NAME` reads another user, and GitHub allows that only for your own account. Each line is one SKU, such as the minutes of Linux runners or the Actions storage:

```text
rbe: Actions actions_linux, 1200 minutes, gross $9.60, discount $9.60, net $0.00
total: items 1, gross $9.60, net $0.00
```

The amounts are the US dollars that GitHub reports. The net amount is what GitHub bills after the included usage. GitHub marks this endpoint as public preview, and it gives data of the last 24 months only. A repository argument is an error, because GitHub bills an account.

### Merged branches

```bash
gh-sweep --dry-run --delete-merged-branches rbe/erechnung
gh-sweep --delete-merged-branches --mine
```

`--delete-merged-branches` deletes each branch whose pull request is merged or closed, prints one line for each branch, then a total line, and exits:

```text
rbe/erechnung: branch feature/login, pull request #12 merged, deleted
rbe/erechnung: branch try-ci, pull request #15 closed, deleted
total: deleted 2 branches
```

A branch stays when:

- it is the default branch, or a branch protection rule covers it,
- an open pull request has it as head or as base,
- its head commit differs from the head commit of the closed pull request, because it then holds commits that no pull request has,
- the pull request came from a fork. The tool deletes only branches of the repository itself.

The tool reads every pull request of the repository, so a repository with many pull requests takes one call for each 100. `--dry-run`, the guard against an empty target, and the errors behave as for `--delete-runs`. A deleted branch can be restored from the page of its pull request on GitHub.

### Deployments and environments

```bash
gh-sweep --dry-run --delete-deployments --keep 3 rbe/erechnung
gh-sweep --delete-deployments --older-than 90 --mine
gh-sweep --dry-run --delete-unused-environments rbe/erechnung
```

`--delete-deployments` deletes old deployments. In each environment the newest deployment always stays, because it can be the active one. `--keep N` keeps the newest N of each environment, and `--older-than N` takes deployments created more than N days ago. Give at least one. GitHub deletes only an inactive deployment when a repository has more than one, so the tool first sets each deployment inactive and then deletes it:

```text
rbe/erechnung: deployment 1234, environment production, ref main, created 2026-05-01, deleted
total: deleted 1 deployments
```

`--delete-unused-environments` deletes each environment that has no deployment. With `--older-than N` it also deletes an environment whose newest deployment is more than N days old. GitHub deletes the secrets, the variables, and the protection rules of the environment with it, and they cannot be restored. Run `--dry-run` first.

`--dry-run`, the guard against an empty target, and the errors behave as for `--delete-runs`.

### Stale repositories

```bash
gh-sweep --stale-list                         # repositories of the logged-in user
gh-sweep --stale-list --older-than 365 --org my-org
gh-sweep --dry-run --archive --older-than 365 rbe/old-app rbe/old-lib
```

`--stale-list` prints each repository with the date of its last push, the days since then, its disk usage, and whether it is archived, oldest push first, then a total line. It changes nothing. `--older-than N` shows only repositories pushed more than N days ago. With no repository argument it lists the first 200 repositories of the logged-in user, `--org`, or `--user`:

```text
rbe/old-app: pushed 2024-11-28 (730 days ago), disk 10.0 MB, archived no
total: repositories 1, disk 10.0 MB
```

The disk usage is the size that GitHub reports for the Git data. It does not hold artifacts, caches, or packages.

`--archive` archives the repositories that you name. `--mine`, `--org`, and `--user` are an error, so that a list never archives by accident. A repository that is already archived stays as it is. With `--older-than N`, the tool refuses to archive a named repository pushed in the last N days, and goes on with the next one. An archived repository is read-only. The owner can unarchive it under Settings, General, Danger Zone. `--dry-run` writes nothing.

### Projects

| Key | Action |
| --- | --- |
| space | Mark or unmark the repository. A marked repository is wiped entirely. |
| enter | Open it and pick individual artifacts and caches. |
| a / n | Mark all shown repositories, or clear them. |
| d | Delete everything in the marked repositories, after a confirmation. |
| s | Scan sizes without deleting. |
| u | Show the storage usage of the scanned projects, largest first. |
| m | Open the action menu for the marked repositories, or for the repository under the cursor. See [Actions](#actions). |
| + | Add `owner/repo`. |
| / | Filter the list. Type to narrow it. Esc clears it. |
| q | Quit. |

### Actions

`m` on the project list opens the action menu. The menu runs the same actions as the flags of the command line, in the marked repositories, or in the repository under the cursor when none is marked. The menu has these actions:

| Action | Flag |
| --- | --- |
| Delete workflow runs and their logs | `--delete-runs` |
| Delete the logs of workflow runs | `--delete-run-logs` |
| Delete caches | `--delete-caches` |
| Show the cache usage and the cache limits | `--cache-usage` |
| Delete releases and keep their tags | `--delete-releases` |
| Delete the files of releases | `--delete-release-assets` |
| Delete versions of a package | `--delete-package-versions` |
| Delete your stopped codespaces | `--delete-codespaces` |
| Show the billed Actions usage of this month | `--billing` |
| Delete branches of merged or closed pull requests | `--delete-merged-branches` |
| Delete old deployments | `--delete-deployments` |
| Delete unused environments | `--delete-unused-environments` |
| List repositories by their last push | `--stale-list` |
| Archive repositories | `--archive` |
| Set the artifact and log retention | `--retention-days` |
| Allow or deny pull requests from GitHub Actions | `--actions-pr-approval` |

Package versions and billing belong to an account, not to a repository. For package versions, the menu uses `--org` or `--user` of the command line, else the logged-in user. For billing, the menu uses `--org` or `--user`, else the logged-in user. Codespaces, the stale list, and archive use the marked repositories.

1. Choose an action with `j`, `k`, and `enter`.
2. Fill the form. The form has one field for each filter flag that the action reads, such as `older-than`. A settings action has one field for its value. `tab` goes to the next field. An empty field is not used. The form refuses the same filters as the command line, for example a delete of workflow runs with no filter.
3. Press `enter`. A read-only action, such as `--billing`, shows its report at once. For a write, the preview lists each entry that the filters select, with its line of `--dry-run`. Each entry with a write is checked. A line with no write, such as a setting that already has the value, has no box. `space` toggles an entry, `a` checks all, `n` clears all.
4. Press `d`. `y` confirms. More than 20 entries, 1 GB or more, or more than one repository asks you to type the verb of the action, such as `delete`.
5. The result lists one line for each entry done, the total line, and one line for each entry that failed. `ctrl-c` stops after the current request.

With `--dry-run`, the action sends no write request, and the result says what would change.

### Inside a repository

| Key | Action |
| --- | --- |
| space | Toggle the row. A group toggles every row inside it. |
| enter | Toggle an item, or open and close a group. |
| j / k | Move. Arrow keys do the same. |
| h / l | Collapse or expand the group. `e` and `c` fold all. |
| a / n | Select or clear what the filter shows. |
| A / C | Select shown artifacts, or shown caches. |
| x | Select expired artifacts. |
| o | Select artifacts older than a number of days. |
| t | Keep the newest N of each artifact name, and select the rest. |
| i | Show each artifact with its size, creation date, expiration date, and status. |
| d | Delete the checked rows. `y` confirms. |
| b | Back to the project list. |
| / | Filter by name, branch, ref, or id. |
| r | Reload from GitHub. |
| q | Quit. |

The row of a large artifact ends with `large` in the warning color.

Nothing is deleted until the confirmation. One large repository asks you to type its name. Marking more than one repository asks you to type `wipe`.

The confirm screen, in a real run and in a dry run, shows one line for each repository with its artifacts, its caches, and their size. It then splits the entries into up to three groups. Each group line shows its count and its size:

1. Expired artifacts.
2. Active artifacts older than the old artifact days of the [preferences](#preferences), 5 by default.
3. Other checked entries: newer active artifacts and caches.

Every group starts confirmed (`[x]`, `delete`). Up and down move the cursor, and space skips a group (`[ ]`, `skip`) or confirms it again. The total line counts only the confirmed groups. `y` deletes the confirmed groups. A skipped group is not deleted, and its entries are unchecked in the list. Esc changes nothing. If every group is skipped, `y` deletes nothing and says so. The typed confirmation (the name, or `wipe`) follows the confirmed groups: after you skip a group, the number of entries and the size of the rest decide whether you type the name. With several repositories you still type `wipe`, and a skipped group is skipped in every repository.

Checking an artifact group selects every run with that name. Checking a cache group selects every entry with that key, which is the whole cache across refs. Open the group to keep one.

## Preferences

`p` on the project list opens the preferences. Tab moves to the next field, enter saves, and esc goes back without a change.

| Field | Default | Used by |
| --- | --- | --- |
| old artifact, days | 5 | `--advice`, and the first value of the prompt of `o` |
| large artifact, size | 50MB | the mark `large`, and `--advice` |
| advice, repositories | 3 | the first line of `--advice` |
| keep newest (t) | 3 | the first value of the prompt of `t` |
| retention, days | 90 | the first value of the retention field in the action menu |
| type to confirm, entries | 20 | more entries than this ask you to type the name or the verb |
| type to confirm, size | 1GB | this size or more asks you to type the name or the verb |
| image build, minutes | 10 | an untagged image version created this close to a version that stays also stays |
| scan, repositories at once | 8 | how many repositories a scan reads at the same time (1 to 32) |
| delete, entries at once | 3 | how many deletes run at the same time (1 to 16) |
| gh calls, tries | 6 | how often gh-sweep tries a `gh` call that GitHub limits or answers with a 5xx status (1 to 20) |
| gh retry, longest wait, s | 16 | the wait between two tries starts at 2 seconds and doubles up to this many seconds (1 to 300) |
| deletion log, days, 0 off | 90 | how many days a line stays in the deletion log, 0 to 3650. 0 turns the log off |

A size is bytes, or a number with `KB`, `MB`, or `GB`. gh-sweep saves the preferences to `gh-sweep/preferences.json` in the user configuration directory: `~/.config` on Linux, and `~/Library/Application Support` on macOS. The command line reads the same file. A key that the file does not name keeps its default. If the file has an unknown key or a value out of range, gh-sweep stops with the path and the key. `make run` and the installed launcher mount the folder `gh-sweep` of `$XDG_CONFIG_HOME`, or of `~/.config`, of the host at `/config/gh-sweep` in the container, so the preferences file and the deletion log stay on the host. I read this in the `Makefile`. I did not run the launcher here.

## Deletion log

Each real delete appends one JSON line to `deletions.jsonl`. A dry run writes nothing. The file stands in the folder of `preferences.json`, so in the container it is `/config/gh-sweep/deletions.jsonl`, and on the host it is the file of the same name in the folder `gh-sweep` of your configuration directory. The log covers every write flag that deletes, the delete of the checklist, and the action menu. A line has these keys:

| Key | Meaning |
| --- | --- |
| `time` | the time of the delete, RFC 3339, in UTC |
| `repository` | `owner/name`, or the owner of a package version of an account |
| `kind` | `artifact`, `cache`, `run`, `run logs`, `package version`, `branch`, `deployment`, `environment`, `release`, `release asset`, or `codespace` |
| `name` | the name of the entry |
| `id` | the id of the entry, or its name when GitHub has no id |
| `bytes` | the size, only when gh-sweep knows it |
| `source` | the write flag, such as `--clean-artifacts`, or `checklist` for the checklist and its action menu |

The log holds no token and no data about you beyond the repository and the name of the entry. The first write of a run drops each line that is older than `deletion_log_days` (default 90, set on the preferences screen). With 0 days the log is off. If gh-sweep cannot write the log, it prints one warning on standard error, and the deletes go on. The log does not change the exit status.

## What gets deleted

An artifact:

```bash
gh api -X DELETE repos/OWNER/REPO/actions/artifacts/ARTIFACT_ID
```

A cache entry:

```bash
gh cache delete CACHE_ID -R OWNER/REPO
```

## Tests

```bash
make test
```

The tests run inside the Go container. `make coverage` reports the lines a change touched, and `make test-changed` then runs the tests of the packages that cover the change.

A workflow run, or only its logs:

```bash
gh api -X DELETE repos/OWNER/REPO/actions/runs/RUN_ID
gh api -X DELETE repos/OWNER/REPO/actions/runs/RUN_ID/logs
```

A release, a release asset, a package version, or a codespace:

```bash
gh api -X DELETE repos/OWNER/REPO/releases/RELEASE_ID
gh api -X DELETE repos/OWNER/REPO/releases/assets/ASSET_ID
gh api -X DELETE user/packages/TYPE/NAME/versions/VERSION_ID
gh api -X DELETE orgs/ORG/packages/TYPE/NAME/versions/VERSION_ID
gh api -X DELETE user/codespaces/CODESPACE_NAME
```

A branch:

```bash
gh api -X DELETE repos/OWNER/REPO/git/refs/heads/BRANCH
```

A deployment, and an environment:

```bash
gh api -X POST repos/OWNER/REPO/deployments/DEPLOYMENT_ID/statuses -f state=inactive
gh api -X DELETE repos/OWNER/REPO/deployments/DEPLOYMENT_ID
gh api -X DELETE repos/OWNER/REPO/environments/ENVIRONMENT
```

## What gets changed

The archive state:

```bash
gh api -X PATCH repos/OWNER/REPO -F archived=true
```

The retention:

```bash
gh api -X PUT repos/OWNER/REPO/actions/permissions/artifact-and-log-retention -F days=30
```

The pull request setting:

```bash
gh api -X PUT repos/OWNER/REPO/actions/permissions/workflow \
  -f default_workflow_permissions=read -F can_approve_pull_request_reviews=false
```

## Notes

- The artifacts API returns the artifacts GitHub still lists, including expired ones. If the reported total is higher than the list, the screen says so.
- Cache deletion needs the `repo` scope.
- Deleting thousands of artifacts can hit GitHub's secondary rate limit. gh-sweep waits and retries, and it has already removed the largest files by the time that happens.
