# Security Policy

## Supported Versions

| Version | Supported |
| ------- | --------- |
| latest release | ✅ |
| anything older | ❌ |

Only the **latest release** receives security fixes, and those land in the next
release on `main`. There are **no backports** to older tags — if you are on an
older version, update instead of asking for a patch.

## What you can expect

- **Best effort, no SLA.** This is a spare-time project.
- Dependency and base-image updates are handled by Renovate; the gates
  (govulncheck, Trivy, Grype, CodeQL, Scorecard) run in CI.
- Published images are signed keyless with Cosign and carry an SBOM and build
  provenance attestation.
- **No warranty of any kind.** Not for function, safety or security. Do not use
  this software where a failure could endanger people, buildings or machinery.

## Need more than that? Insert coin

Guaranteed response times, backports to a version you are pinned to, a security
review of your deployment, or a maintained fork: that is paid work.

- [Sponsor this project on GitHub Sponsors](https://github.com/sponsors/lenucksi)
  — that is the "insert coin" button, and it also shows up in the repository
  header.
- To talk about scope **before** paying, use the private
  [vulnerability reporting](https://github.com/lenucksi/VevorWeatherbridge/security/advisories/new)
  channel. It is private, it gets read, and nothing appears publicly.
- GitHub Sponsors itself has no direct messaging: sponsors can opt in to email
  updates from the maintainer, but there is no way to reply inside a
  sponsorship. Use one of the two channels above when you need an answer.

## Reporting a Vulnerability

1. **Do NOT** open a public issue for a security problem.
2. Use GitHub's [private vulnerability reporting](https://github.com/lenucksi/VevorWeatherbridge/security/advisories/new).
3. Include a description, steps to reproduce, the impact, and a suggested fix if
   you have one.

## Security measures in this repository

- Dependency updates via Renovate, auto-merged once CI is green
- CodeQL for Go and GitHub Actions, plus OpenSSF Scorecard
- `govulncheck` in CI and locally through `prek`
- Trivy and Grype scans of the published images, SBOM generated with Syft
- Actions and base images pinned by digest, least-privilege workflow permissions
- Cosign keyless signatures and provenance attestations on every image

## Scope

In scope: the Home Assistant app, its Docker images, and the workflows in this
repository.

Out of scope: third-party dependencies (report those upstream) and Home
Assistant core or MQTT broker issues.
