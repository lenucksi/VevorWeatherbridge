# Devcontainer image for this repo. Built on top of the HA add-on dev base
# that this repo already used ("ghcr.io/home-assistant/devcontainer:addons")
# so the existing add-on development workflow (HA CLI bootstrap, Docker-in-
# Docker, addon dev) keeps working — the local quality-gate toolchain is
# layered on top. The prod Dockerfile (vevor-weatherbridge-go/Dockerfile) is
# untouched; no dev tools leak into the app image.
#
# Go itself is installed via the devcontainer "go" feature in
# devcontainer.json (kept as a feature so VS Code tooling sees it); everything
# below is version-pinned to match the host dev machine (2026-12-09).
FROM ghcr.io/home-assistant/devcontainer:addons

SHELL ["/bin/bash", "-o", "pipefail", "-c"]

ARG GOLANGCI_LINT_VERSION=v2.14.0
ARG BUN_VERSION=1.4.5
ARG TRUFFLEHOG_VERSION=3.100.1
ARG PREK_VERSION=0.5.11
ARG COG_VERSION=7.0.0

# hadolint ignore=DL3008
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl tar \
    && rm -rf /var/lib/apt/lists/*

# golangci-lint v2 (golangci + aislop lint engine + prek hook)
RUN curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh \
    | sh -s -- -b /usr/local/bin "${GOLANGCI_LINT_VERSION}"

# bun + bunx for the aislop gate hook, into /usr/local/bin (all users);
# BUN_INSTALL must be set for bash (the installer), not for curl
RUN curl -fsSL https://bun.sh/install \
    | BUN_INSTALL=/usr/local bash -s -- "bun-v${BUN_VERSION}"

# second secret scanner (trufflehog gate hook), pinned like the host CLI
RUN curl -fsSL "https://github.com/trufflesecurity/trufflehog/releases/download/v${TRUFFLEHOG_VERSION}/trufflehog_${TRUFFLEHOG_VERSION}_linux_amd64.tar.gz" \
    | tar -xz -C /usr/local/bin trufflehog

# prek, single static binary, same version as on the host
RUN curl -fsSL "https://github.com/j178/prek/releases/download/v${PREK_VERSION}/prek-x86_64-unknown-linux-gnu.tar.gz" \
    | tar -xz -C /usr/local/bin --strip-components=1 prek-x86_64-unknown-linux-gnu/prek

# cocogitto — required by the commit-msg `cog-verify` hook (not installed on
# the host; without it every commit fails at the commit-msg stage)
RUN curl -fsSL "https://github.com/cocogitto/cocogitto/releases/download/${COG_VERSION}/cocogitto-${COG_VERSION}-x86_64-unknown-linux-musl.tar.gz" \
    | tar -xz -C /usr/local/bin --strip-components=1 x86_64-unknown-linux-musl/cog
