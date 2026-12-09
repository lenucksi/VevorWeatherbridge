# SPDX-License-Identifier: GPL-3.0-or-later
# Copyright (C) 2025 Lenucksi
#
# This program is free software: you can redistribute it and/or modify
# it under the terms of the GNU General Public License as published by
# the Free Software Foundation, either version 3 of the License, or
# (at your option) any later version.
#
# This program is distributed in the hope that it will be useful,
# but WITHOUT ANY WARRANTY; without even the implied warranty of
# MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
# GNU General Public License for more details.
#
# You should have received a copy of the GNU General Public License
# along with this program. If not, see <https://www.gnu.org/licenses/>.

# Stage 1: Build the Go binary
FROM golang:1.26-alpine@sha256:7092ef53ed1c692a612acc4547cd4f7779deff8936f5e12bd0da12e61fc06b95 AS builder

WORKDIR /build

# Install CA certificates for HTTPS requests
# hadolint ignore=DL3018
RUN apk add --no-cache ca-certificates tzdata

# Copy go.mod and go.sum first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY *.go ./

# Build the binary
ARG TARGETARCH
ARG TARGETVARIANT
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} GOARM=${TARGETVARIANT#v} \
    go build -ldflags="-s -w -X main.Version=${VERSION}" -o weatherbridge .

# Copy project license for go-licenses (it requires a LICENSE file in the module root)
COPY LICENSE ./

# Save dependency license texts for FOSS compliance
RUN go install github.com/google/go-licenses@v1.6.0 && \
    go-licenses save ./... --save_path=/build/licenses --ignore=github.com/lenucksi/vevor-weatherbridge-go

# Stage 2: Runtime image using the multi-arch Home Assistant base
# hadolint ignore=DL3006
FROM ghcr.io/home-assistant/base:3.24@sha256:5021aac8a4b7f2a1397e23a9749dfe9f736463ffa471df6b200216c68d530fe6

# Home Assistant app labels (required for images built outside build-image)
ARG VERSION=dev
LABEL io.hass.version="${VERSION}" \
      io.hass.type="app" \
      io.hass.arch="amd64|aarch64"

# Pull current Alpine security fixes into the runtime layer.
# The pinned HA base tag can lag behind the distro repository; the nightly
# rebuild keeps this fresh (trivy/grype gate the result in CI).
RUN apk upgrade --no-cache \
    && rm -f /usr/bin/tempio

# Copy the binary from builder
COPY --from=builder /build/weatherbridge /weatherbridge

# Copy dependency license texts for FOSS compliance
COPY --from=builder /build/licenses /usr/share/doc/weatherbridge/licenses/

# Copy run script
COPY run.sh /

# Make sure run.sh is executable
RUN chmod a+x /run.sh

# Expose HTTP port
EXPOSE 80

# Start via run.sh for bashio integration
CMD [ "/run.sh" ]
