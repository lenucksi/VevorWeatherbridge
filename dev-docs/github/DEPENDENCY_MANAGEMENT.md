# Dependency Management

Renovate (GitHub App, config in `.github/renovate.json`) manages every
dependency in this repository. There is no Python toolchain and no Dependabot.

## Managed ecosystems

| Ecosystem | Location | Automerge |
|---|---|---|
| Go modules | `vevor-weatherbridge-go/go.mod`, `go.sum` | digest / pin / minor / patch once CI is green |
| Docker base image | `vevor-weatherbridge-go/Dockerfile` (`FROM ghcr.io/home-assistant/base:<tag>`) | digest / pin / minor / patch |
| GitHub Actions | `.github/workflows/*` (pinned to commit SHAs) | digest / pin / minor / patch |

Major updates and vulnerability fixes stay manual (`security` label).

## Workflows involved

- `dependency-review.yml` — `dependency-review-action` on every PR
  (`fail-on-severity: high`) and `govulncheck` on PRs plus weekly.
- `ci.yml` — `CI Summary` is the required check that gates automerge.
- `rebuild-nightly.yml` — rebuilds the images when the HA base image digest
  changes (CVE response without a version bump).

## Reviewing updates

1. Read the PR body (Renovate lists the versions and links the changelog).
2. For minor/patch/digest updates CI is the answer; look at the diff, then let
   automerge finish.
3. For majors: run the app locally, check `config.yaml`/Dockerfile assumptions,
   then bump the version in `vevor-weatherbridge-go/config.yaml` — that is what
   triggers a release (`release.yml`).

## Local checks before merging manually

```bash
cd vevor-weatherbridge-go
go test ./...
govulncheck ./...
go list -m -u all      # informational: what is behind
prek run --all-files   # full local gate set
```

## Temporarily disabling an update

```json
{
  "packageRules": [
    { "matchPackageNames": ["example/module"], "enabled": false }
  ]
}
```

To stop Renovate entirely, set `"enabled": false` at the top level of
`.github/renovate.json` (or uninstall the app).

## Resources

- <https://docs.renovatebot.com/configuration-options/>
- <https://github.com/home-assistant/docker-base> (base image tags)
