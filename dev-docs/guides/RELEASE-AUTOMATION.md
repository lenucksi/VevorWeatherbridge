# Release Automation

`vevor-weatherbridge-go/config.yaml` (`version:`) is the single source of truth
for the app version.

## How a release happens

1. A version bump lands on `main` (the only path that triggers
   `.github/workflows/release.yml`).
2. `release.yml` reads the version from `config.yaml` and checks whether
   `vevor-weatherbridge-go-vX.Y.Z` already exists (`git ls-remote`). If it does,
   nothing happens — the workflow is safe to re-run.
3. Otherwise it creates the tag and the GitHub release in one step
   (`gh release create … --target <sha>`). Release notes come from
   Conventional Commits via `git-cliff` and `cliff.toml`.
4. The same run calls `build-addon.yml` (reusable workflow) and pushes
   `ghcr.io/lenucksi/vevor-weatherbridge-go-{amd64,aarch64}:<version>`.
5. The `notice` job scans the published amd64 image with syft (`scripts/notice.tmpl`)
   and attaches `NOTICE.md` to the release.

There is **no** CI push to `main` and **no** release PR: the flow cannot be
blocked by required status checks (`CI Summary`).

## Why not release-please

release-please opened a release PR with `GITHUB_TOKEN`. Pull requests created
that way do not run workflows until someone approves them, so the required
`CI Summary` check never appeared and the release PR stayed blocked. Tags it
pushed also did not trigger `build-addon.yml`. Both problems disappear with the
current flow.

## Manual bump

```bash
cd vevor-weatherbridge-go
# edit config.yaml: version: "0.2.1"
git commit -am "chore(release): 0.2.1"
git push origin main
```

Optional: keep `CHANGELOG.md` in the app folder in sync
(`git cliff -o vevor-weatherbridge-go/CHANGELOG.md --tag vevor-weatherbridge-go-vX.Y.Z`).

## Nightly rebuild

`rebuild-nightly.yml` compares the HA base image digest with the published
image and rebuilds both architectures when the base changed. It does not bump
the version — Renovate updates the Dockerfile `FROM` tag.

## Troubleshooting

| Symptom | Cause |
|---|---|
| No release after a version bump | Version unchanged in `config.yaml`, or the tag already exists |
| Release exists, no images | `build-addon.yml` job failed; re-run the release workflow via `workflow_dispatch` — it rebuilds the images for the current `config.yaml` version |
| No `NOTICE.md` asset | syft could not pull the image; run `security-supply-chain.yml` to inspect the build |
