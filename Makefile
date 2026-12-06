# GNU make 3.81 (the make shipped with macOS) and newer.
# Recipes are POSIX sh.

PREFIX ?= $(HOME)/.local
BINDIR ?= $(PREFIX)/bin
DESTDIR ?=
INSTALL ?= install

CONTAINERFILE ?= Containerfile
# Go runs through $(GO) and $(GO_RUN) of go.mk in the r-go skill, in
# Podman. This image matches the build stage of the Containerfile.
GO_IMAGE ?= docker.io/library/golang:1.22-bookworm
GO_RUN_ARGS ?= -e CGO_ENABLED=0

uname_s := $(shell uname -s)
uname_m := $(shell uname -m)

ifeq ($(uname_s),Darwin)
HOST_GOOS := darwin
else
HOST_GOOS := linux
endif

ifeq ($(uname_m),x86_64)
HOST_GOARCH := amd64
else ifeq ($(uname_m),aarch64)
HOST_GOARCH := arm64
else ifeq ($(uname_m),arm64)
HOST_GOARCH := arm64
else
HOST_GOARCH := $(uname_m)
endif

# Extra arguments for the checklist, for example:
#   make run ARGS='rbe/erechnung --dry-run'
ARGS ?=

# The Make contract of the r-project-setup skill. Each command variable is
# set before the include.
SETUP_CMD = $(GO) mod download
BUILD_CMD = $(MAKE) bin/gh-sweep && $(MAKE) --no-print-directory image-ci
TEST_CMD = $(GO) test ./...
INTEGRATION_CMD = true
# gofmt reads the package directories of the project and no other directory.
FORMAT_CMD = $(GO_RUN) sh -c 'files=$$(gofmt -l $$(go list -f "{{.Dir}}" ./...)); if [ -n "$$files" ]; then printf "%s\n" "gofmt would change:" "$$files"; exit 1; fi'
FORMAT_FIX_CMD = $(GO_RUN) sh -c 'gofmt -w $$(go list -f "{{.Dir}}" ./...)'
LINT_CMD = $(GO) vet ./...
COVERAGE_CMD = set -eu; \
	$(GO_RUN) sh -c 'set -eu; mkdir -p build/coverage/go; for pkg in $$(go list ./...); do go test -coverpkg=./... -coverprofile="build/coverage/go/$$(printf "%s" "$$pkg" | tr "/" "_").out" "$$pkg"; done'; \
	$(PYTHON) .claude/skills/r-project-report/scripts/go_cover_map.py; \
	REPORT=build/coverage/coverage.xml $(DIFF_COVER)
TEST_CHANGED_CMD = chosen=$$($(PYTHON) .claude/skills/r-project-report/scripts/changed_tests.py --print); \
	if [ -z "$$chosen" ]; then printf '%s\n' "test-changed: no test covers the changed files. make test runs the full suite."; \
	else printf 'test-changed: %s\n' "$$chosen"; $(GO) test $$chosen; fi

# The image block of the r-github-pipeline skill. OWNER and NAME come from
# the git remote origin, so IMAGE is ghcr.io/rbe/gh-sweep.
IMAGE ?= ghcr.io/$(OWNER)/$(NAME)
PACKAGE ?= $(OWNER)/$(NAME)
KEEP_VERSIONS ?= 2
CI_IMAGE ?= localhost/$(NAME):ci
PUBLISH_IMAGE = 1
SDLC_JOBS = setup build test publish-container
SDLC_CI = setup build editorconfig format lint test integration coverage report
SMOKE_ARGS = --help
# The run targets come from container.mk: make run builds the image if
# needed and starts it, make stop removes the container. The program is a
# terminal program, so run keeps the terminal. The token is in the keyring
# of the host, which the container cannot read. RUN_PREPARE reads it on the
# host, and the container gets GH_TOKEN by name, so the value is not an
# argument of the engine. Set ARGS to owner/repo.
RUN_IMAGE = 1
RUN_INTERACTIVE = 1
RUN_PREPARE = GH_TOKEN="$${GH_TOKEN:-$$(gh auth token 2>/dev/null || true)}"; \
	if [ -z "$$GH_TOKEN" ]; then printf '%s\n' 'No token in the keyring. Run: make auth' >&2; exit 1; fi; \
	export GH_TOKEN
RUN_ARGS = -e GH_TOKEN -v "$(CURDIR):/work:Z" -w /work

include .claude/skills/r-github-pipeline/sdlc.mk
include .claude/skills/r-go/go.mk

.PHONY: install auth token clean

SOURCES := $(wildcard cmd/*/*.go internal/*/*.go)

bin/gh-sweep: $(SOURCES) go.mod go.sum
	mkdir -p bin
	tmp=$$(mktemp); \
	if $(GO_RUN) env CGO_ENABLED=0 GOOS=$(HOST_GOOS) GOARCH=$(HOST_GOARCH) \
		sh -c 'go build -trimpath -ldflags="-s -w" -o /tmp/gh-sweep ./cmd/gh-sweep && cat /tmp/gh-sweep' \
		> "$$tmp"; then \
		mv "$$tmp" $@; \
		chmod 755 $@; \
	else \
		status=$$?; rm -f "$$tmp"; exit $$status; \
	fi

install: bin/gh-sweep ## Install to ~/.local/bin. PREFIX and DESTDIR work
	$(INSTALL) -d "$(DESTDIR)$(BINDIR)"
	$(INSTALL) -m 755 bin/gh-sweep "$(DESTDIR)$(BINDIR)/gh-sweep"
	@if [ -z "$(DESTDIR)" ]; then \
		case ":$$PATH:" in \
			*":$(BINDIR):"*) ;; \
			*) printf '%s\n' '$(BINDIR) is not on PATH. Add it with:' \
				'export PATH="$(BINDIR):$$PATH"' ;; \
		esac; \
	fi

# Log in on the host. The token goes to the system keyring, not ~/.config/gh.
# This stays on the host gh. A login through $(GH) would write to the keyring
# or the config of a container, and the host would not see the token.
auth: ## gh auth login. The token goes to the system keyring
	gh auth login

# Print the keyring token. This stays on the host gh. $(GH) runs in a
# container, which cannot read the keyring of the host.
token: ## Print the keyring token
	@gh auth token

clean: ## Remove bin/, build/, a leftover .cache, and the Go volumes. FORCE=1 also removes the image
	rm -rf bin build
	if [ -d .cache ]; then \
		chmod -R u+w .cache 2>/dev/null || true; \
		if ! rm -rf .cache 2>/dev/null; then \
			$(GO_RUN) rm -rf .cache; \
		fi; \
	fi
	-podman volume rm -f $(GO_CACHE)-gocache $(GO_CACHE)-gomod >/dev/null 2>&1
	if [ "$(FORCE)" = "1" ]; then \
		ids=$$(podman ps -aq --filter ancestor=$(IMAGE) 2>/dev/null || true); \
		if [ -n "$$ids" ]; then podman rm -f $$ids; fi; \
		podman rmi -f $(IMAGE) >/dev/null 2>&1 || true; \
	fi
