# GNU make 3.81 (the make shipped with macOS) and newer.
# Recipes are POSIX sh.

# Go runs through $(GO) and $(GO_RUN) of go.mk in the r-go skill, in
# Podman. The Containerfile compiles nothing: make build writes the
# binaries to build/dist.
GO_IMAGE ?= docker.io/library/golang:1.27-trixie
GO_RUN_ARGS ?= -e CGO_ENABLED=0

# Extra arguments for the checklist, for example:
#   make run ARGS='rbe/erechnung --dry-run'
ARGS ?=

# The Make contract of the r-project-setup skill. Each command variable is
# set before the include.
SETUP_CMD = $(GO) mod download
# make build cross-compiles one static binary for each architecture of
# PLATFORMS into build/dist/linux-<arch>/gh-sweep, then builds and tests
# the image. The image holds these binaries and compiles nothing.
BUILD_CMD = set -eu; \
	rm -rf build/dist; \
	for arch in $$(printf '%s' "$(PLATFORMS)" | tr ',' ' ' | sed 's|linux/||g'); do \
	  mkdir -p build/dist/linux-$$arch; \
	  $(GO_RUN) env GOOS=linux GOARCH=$$arch CGO_ENABLED=0 \
	    go build -trimpath -ldflags="-s -w" -o build/dist/linux-$$arch/gh-sweep ./cmd/gh-sweep; \
	done; \
	$(THIS_MAKE) --no-print-directory image-ci
TEST_CMD = $(GO) test ./...
INTEGRATION_CMD = true
# gofmt reads the package directories of the project and no other directory.
FORMAT_CMD = $(GO_RUN) sh -c 'files=$$(gofmt -l $$(go list -f "{{.Dir}}" ./...)); if [ -n "$$files" ]; then printf "%s\n" "gofmt would change:" "$$files"; exit 1; fi'
FORMAT_FIX_CMD = $(GO_RUN) sh -c 'gofmt -w $$(go list -f "{{.Dir}}" ./...)'
LINT_CMD = $(GO) vet ./...
COVERAGE_CMD = $(GO_COVERAGE)
TEST_CHANGED_RUNNER = $(GO) test

# The image block of the r-github-pipeline skill. OWNER and NAME come from
# the git remote origin, so IMAGE is ghcr.io/rbe/gh-sweep.
# IMAGE, PACKAGE, and KEEP_VERSIONS keep the defaults of container.mk and
# sdlc.mk.
PUBLISH_IMAGE = 1
SMOKE_ARGS = --help
# The image is built from the tested binaries in build/dist.
IMAGE_FROM_DIST = 1
# The run targets come from container.mk: make run builds the image if
# needed and starts it, make stop removes the container. The program is a
# terminal program, so run keeps the terminal. GH_TOKEN_FROM_KEYRING of
# sdlc.mk reads the token from the keyring of the host without gh, and the
# container gets GH_TOKEN by name, so the value is not an argument of the
# engine. Set ARGS to owner/repo.
RUN_IMAGE = 1
RUN_INTERACTIVE = 1
# The container reads its preferences from XDG_CONFIG_HOME, which the
# Containerfile sets to /config. make run and the launcher mount the
# preferences folder of gh-sweep of the host there, so the preferences
# outlive the container. CONFIG_PREPARE creates that folder on the host
# and names it in gh_sweep_config before the mount uses it.
CONFIG_PREPARE = gh_sweep_config="$${XDG_CONFIG_HOME:-$$HOME/.config}/gh-sweep"; mkdir -p "$$gh_sweep_config"
CONFIG_MOUNT = -v "$$gh_sweep_config:/config/gh-sweep:Z"
RUN_PREPARE = $(GH_TOKEN_FROM_KEYRING); $(CONFIG_PREPARE)
RUN_ARGS = -e GH_TOKEN $(CONFIG_MOUNT) -v "$(CURDIR):/work:Z" -w /work
# make install writes the launcher PREFIX/bin/gh-sweep, which runs the
# image. The program listens on no port, so HOST_PORT is empty. When
# GH_TOKEN is empty, the launcher reads the token from the keyring of the
# host (GH_TOKEN_LAUNCH of sdlc.mk) and passes it to the container by name.
INSTALL_LAUNCHER = 1
HOST_PORT =
LAUNCH_PREPARE = $(GH_TOKEN_LAUNCH); $(CONFIG_PREPARE)
# A report file comes from > FILE.
LAUNCH_ARGS = -e GH_TOKEN $(CONFIG_MOUNT)

# make schedule writes a launchd agent on a Mac that runs the installed
# launcher with ARGS at TIME every day, and make unschedule removes it.
# They run on the host, because launchd is not in the image. scripts/
# schedule.sh holds the checks and writes the plist. Set SCHEDULE_LABEL to
# change the label of the agent. PREFIX of container.mk names the launcher.
TIME ?= 03:00
SCHEDULE_LABEL ?= com.user.gh-sweep
# The targets that run a tool on the host.
HOST_TARGETS = schedule unschedule

# After a merge that raises the version in apm.yml, the CI job release-tag
# creates the tag vX.Y.Z.
TAG_VERSION_FILE = apm.yml

include .claude/skills/r-github-pipeline/sdlc.mk
include .claude/skills/r-go/go.mk

.PHONY: clean schedule unschedule

# help-group: Delivery
schedule: ## Host: write the launchd agent of an unattended run on a Mac. ARGS="--clean-artifacts --mine --older-than 5" TIME=03:00
	@SCHEDULE_ARGS='$(subst ','\'',$(ARGS))' SCHEDULE_TIME='$(TIME)' SCHEDULE_LABEL='$(SCHEDULE_LABEL)' PREFIX='$(PREFIX)' \
		sh scripts/schedule.sh install

unschedule: ## Host: remove the launchd agent that make schedule wrote
	@SCHEDULE_LABEL='$(SCHEDULE_LABEL)' sh scripts/schedule.sh remove

# help-group: Project
clean: ## Remove build/, a leftover .cache, and the Go volumes. FORCE=1 also removes the image
	rm -rf build
	if [ -d .cache ]; then \
		chmod -R u+w .cache 2>/dev/null || true; \
		if ! rm -rf .cache 2>/dev/null; then \
			$(GO_RUN) rm -rf .cache; \
		fi; \
	fi
	-podman volume rm -f $(GO_CACHE)-gocache $(GO_CACHE)-gomod >/dev/null 2>&1
	if [ "$(FORCE)" = "1" ]; then \
		ids=$$(podman ps -aq --filter ancestor=$(LOCAL_IMAGE) 2>/dev/null || true); \
		if [ -n "$$ids" ]; then podman rm -f $$ids; fi; \
		podman rmi -f $(LOCAL_IMAGE) >/dev/null 2>&1 || true; \
	fi
