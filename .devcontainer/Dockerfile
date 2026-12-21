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
FROM ghcr.io/home-assistant/devcontainer:addons@sha256:3739f1c38400d466614cb397e6c27801ca3b3e44b42c9a4a247c1d79915dd678

SHELL ["/bin/bash", "-o", "pipefail", "-c"]

ARG GOLANGCI_LINT_VERSION=v2.14.0
ARG BUN_VERSION=1.4.5
ARG TRUFFLEHOG_VERSION=3.100.1
ARG PREK_VERSION=0.5.11
ARG COG_VERSION=7.0.0

# hadolint ignore=DL3008
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl tar unzip \
    && rm -rf /var/lib/apt/lists/*

# golangci-lint v2 (golangci + aislop lint engine + prek hook), pinned release
# with checksum verification instead of the installer script from HEAD.
RUN set -euo pipefail \
    && ver="${GOLANGCI_LINT_VERSION#v}" \
    && base="https://github.com/golangci/golangci-lint/releases/download/v${ver}" \
    && curl -fsSL "${base}/golangci-lint-${ver}-linux-amd64.tar.gz" -o /tmp/golangci.tar.gz \
    && curl -fsSL "${base}/golangci-lint-${ver}-checksums.txt" -o /tmp/checksums.txt \
    && echo "$(grep " golangci-lint-${ver}-linux-amd64.tar.gz\$" /tmp/checksums.txt | cut -d' ' -f1)  /tmp/golangci.tar.gz" | sha256sum -c - \
    && tar -xzf /tmp/golangci.tar.gz -C /usr/local/bin --strip-components=1 \
         "golangci-lint-${ver}-linux-amd64/golangci-lint" \
    && rm -f /tmp/golangci.tar.gz /tmp/checksums.txt

# bun + bunx for the aislop gate hook, into /usr/local/bin (all users), pinned
# release with checksum verification instead of the installer script.
RUN set -euo pipefail \
    && base="https://github.com/oven-sh/bun/releases/download/bun-v${BUN_VERSION}" \
    && curl -fsSL "${base}/bun-linux-x64.zip" -o /tmp/bun.zip \
    && curl -fsSL "${base}/SHASUMS256.txt" -o /tmp/bun-shasums.txt \
    && echo "$(grep " bun-linux-x64.zip\$" /tmp/bun-shasums.txt | cut -d' ' -f1)  /tmp/bun.zip" | sha256sum -c - \
    && unzip -q /tmp/bun.zip -d /tmp/bun \
    && install -m 0755 /tmp/bun/bun-linux-x64/bun /usr/local/bin/bun \
    && ln -s bun /usr/local/bin/bunx \
    && rm -rf /tmp/bun /tmp/bun.zip /tmp/bun-shasums.txt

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
