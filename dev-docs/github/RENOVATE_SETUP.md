# Renovate Bot Setup

Renovate is the only dependency bot for this repository (Dependabot is not
used). Configuration lives in `.github/renovate.json`.

## Activation

Renovate runs as a GitHub App, not as a workflow:

1. Install the app for `lenucksi/VevorWeatherbridge` at <https://github.com/apps/renovate>.
2. Renovate opens an onboarding PR and then maintains the
   `Dependency Dashboard 🤖` issue.
3. Check the dashboard: if it is not updated, the app is not installed for the
   repository. Nothing in the repo can detect this — it is a browser-side check.

No `RENOVATE_TOKEN` secret is needed for the GitHub App; a self-hosted runner
(`renovatebot/github-action`) would need one and is not used here.

## What the config does

- **Ecosystems**: Go modules (`vevor-weatherbridge-go`), Docker base image
  (`ghcr.io/home-assistant/base` in the Dockerfile), GitHub Actions.
- **Automerge**: digest, pin, minor and patch updates merge automatically once
  CI is green (`platformAutomerge` + required check `CI Summary`). Major updates
  stay manual.
- **Grouping**: Go module updates are grouped in one PR (`groupName: "go modules"`),
  actions and Docker updates keep their own groups.
- **Security**: vulnerability alerts carry the `security` label, are created
  immediately (`schedule: ["at any time"]`) and are never auto-merged.
- **Dashboard**: `:dependencyDashboard` is enabled, title `Dependency Dashboard 🤖`.
- **Rate limits**: max 5 concurrent PRs, no hourly cap, `minimumReleaseAge: 3 days`
  for regular updates (Renovate skips this for security fixes).

## Troubleshooting

| Symptom | Check |
|---|---|
| No PRs at all | App installation, dashboard updated?, `renovate.json` valid JSON |
| PR stuck unmerged | Required check `CI Summary` must pass; automerge only covers digest/pin/minor/patch |
| Base image tag not bumped | Renovate reads the Dockerfile `FROM` tag; workflow build-args are no longer used |

Docs: <https://docs.renovatebot.com/> · related: [DEPENDENCY_MANAGEMENT.md](DEPENDENCY_MANAGEMENT.md)
