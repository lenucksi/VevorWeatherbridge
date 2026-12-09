# GitHub Actions Workflows

Overview of the workflows in this repository. Everything is Go; there is no
Python toolchain left.

| Workflow | Trigger | What it does |
|---|---|---|
| `ci.yml` | PR + push `main` | Detect source changes, then hadolint + golangci-lint (`Lint`), `go test` (`Test`) and aislop (`Aislop`, PR only). `CI Summary` is the required status check of the `protect-default-branch` ruleset and stays green when jobs are skipped for non-source changes. |
| `actionlint.yml` | PR + push `main`, workflow paths | Lints `.github/workflows/*` with actionlint. |
| `dependency-review.yml` | PR + weekly | `dependency-review` on every PR, `govulncheck` on PRs and weekly. |
| `scorecard.yml` | weekly + branch protection changes | OpenSSF Scorecard, SARIF to code scanning. |
| `security-supply-chain.yml` | weekly | Builds the amd64 image locally, generates a Syft CycloneDX SBOM, scans it with Trivy and Grype (report-only, SARIF). No pushes. |
| `build-addon.yml` | tag push, `workflow_dispatch`, called by `release.yml` | Builds and pushes `ghcr.io/lenucksi/vevor-weatherbridge-go-{amd64,aarch64}`. Also a reusable workflow (`workflow_call`). |
| `rebuild-nightly.yml` | nightly | Compares the HA base image digest; rebuilds and pushes both architectures when the base changed. |
| `release.yml` | push `main` with `vevor-weatherbridge-go/config.yaml` | Reads the version from `config.yaml`, creates `vevor-weatherbridge-go-vX.Y.Z` + GitHub release (git-cliff notes) if the tag does not exist, then builds the images and attaches `NOTICE.md`. |

## Versioning and releases

`vevor-weatherbridge-go/config.yaml` (`version:`) is the single source of truth.
A release happens when a version bump lands on `main`; `release.yml` never pushes
to `main` and never opens a PR, so required checks cannot block it.

Images are tagged with the raw version, semver tags and `latest`. The Home
Assistant Supervisor pulls `ghcr.io/lenucksi/vevor-weatherbridge-go-{arch}`.

## Registry permissions

The images live in GitHub Container Registry. After the first push, set both
`vevor-weatherbridge-go-amd64` and `vevor-weatherbridge-go-aarch64` to **public**
in the package settings so the Supervisor can pull without credentials.
