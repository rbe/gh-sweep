# gh-sweep image. This file compiles nothing. make build cross-compiles one
# static binary for each platform into build/dist/linux-<arch>/gh-sweep, and
# IMAGE_PREPARE copies build/dist into the image context as dist/. Prefer the
# Makefile:
#
#	make run ARGS="rbe/erechnung"
#
# gh 2.40 and later keeps the token in the system keyring (service name
# gh:github.com), not in ~/.config/gh. The container cannot read that keyring.

FROM docker.io/library/debian:bookworm-slim

RUN apt-get update -qq > /dev/null \
	&& apt-get install -y -qq --no-install-recommends ca-certificates curl git > /dev/null \
	&& install -d -m 755 /etc/apt/keyrings \
	&& curl -fsSL https://cli.github.com/packages/githubcli-archive-keyring.gpg \
		-o /etc/apt/keyrings/githubcli-archive-keyring.gpg \
	&& chmod go+r /etc/apt/keyrings/githubcli-archive-keyring.gpg \
	&& printf 'deb [arch=%s signed-by=/etc/apt/keyrings/githubcli-archive-keyring.gpg] https://cli.github.com/packages stable main\n' \
		"$(dpkg --print-architecture)" > /etc/apt/sources.list.d/github-cli.list \
	&& apt-get update -qq > /dev/null \
	&& apt-get install -y -qq --no-install-recommends gh > /dev/null \
	&& rm -rf /var/lib/apt/lists/*

ARG TARGETARCH
COPY dist/linux-${TARGETARCH}/gh-sweep /usr/local/bin/gh-sweep

ENV TERM=xterm-256color
# The preferences file is /config/gh-sweep/preferences.json. make run and the
# launcher mount the preferences folder of the host there.
ENV XDG_CONFIG_HOME=/config
WORKDIR /work
ENTRYPOINT ["gh-sweep"]
