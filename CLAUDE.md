# Claude Code Project Rules — VevorWeatherbridge

## Project Context

Home Assistant app (formerly "add-on") that intercepts Weather Underground
uploads from VEVOR weather stations and republishes them to Home Assistant via
MQTT discovery. The station hardware is OEM Fujian Youtong (YT60231/60234
family); the same WU protocol is emitted under many brand names. See
`docs/hardware.md`.

Project management via Backlog.md CLI (`backlog`). See `backlog board` for the
kanban board, `backlog search` for tasks and decisions.

External setup required by the user:

- DNS redirect for `rtupdate.wunderground.com` to the Home Assistant IP
- Weather station configured to push to the intercepted endpoint (AP-mode Web-UI)

**Tech stack:** Go 1.26, `net/http`, `paho.mqtt.golang`, `log/slog`, Docker
(multi-stage), Home Assistant app framework, MQTT.

## Code Quality Standards

Everything runs through **prek** (`prek.toml`), which is the single source of
truth for local gates. Nothing else defines hooks.

| Gate | Tool | Scope |
|------|------|-------|
| Format / lint | `gofmt`, `golangci-lint` v2 | `vevor-weatherbridge-go/` |
| AI-slop / quality | `bunx aislop scan` (score must be 100, 0 warnings) | `vevor-weatherbridge-go/` |
| Vulnerabilities | `govulncheck` | Go module |
| Outdated deps | `go list -m -u all` (informational) | Go module |
| Secrets | `gitleaks`, `trufflehog` | whole repo |
| Dockerfile | `hadolint` | `vevor-weatherbridge-go/Dockerfile` |
| Markdown | `rumdl` | repo |
| Commit message | `cog verify` (Conventional Commits) | commit-msg |

`prek` and the Go toolchain come from the devcontainer (`.devcontainer/`), so
the gates do not depend on host-installed tooling.

- **Tests:** `go test ./...` in `vevor-weatherbridge-go/`, table-driven.
- **Dependencies:** `go mod`, managed by Renovate (see below).

### Docker

- **Base images:** `golang:1.26-alpine` (build), `ghcr.io/home-assistant/base:3.24`
  (runtime, multi-arch). The base tag is pinned in the Dockerfile; Renovate
  keeps it current.
- **Security:** multi-stage build, no dev tooling in the runtime image, HA
  labels (`io.hass.*`) set in the Dockerfile. `build.json` is deprecated by HA
  and no longer used; all build configuration lives in the Dockerfile.
- `apparmor.txt` holds a custom profile that the Supervisor installs under the
  app slug; it is what earns the AppArmor point in the app security rating. Keep
  it tight and test changes on a live install (start, MQTT connect, one upload)
  before releasing.
- Security rating: every app starts at 5. Ingress or a fully unexposed app adds
  +2, a custom AppArmor profile +1, signed images would add +1 but the Supervisor
  never awards it today. This app publishes a port by design (the station pushes
  plain HTTP), so its ceiling is 6.

## Automation Rules

Hooks are not duplicated in editor-specific config. After any change run:

```bash
prek run --all-files                       # all gates
bunx aislop ci --staged vevor-weatherbridge-go   # score gate (100 required)
```

The same gates run in CI; a change that fails locally will fail there.

## Dependency & Release Automation

- **Renovate** (`.github/renovate.json`) is the single dependency manager:
  weekly updates, automerge for digest/minor/patch once CI is green, security
  fixes without delay, dependency dashboard issue enabled.
- **Dependabot is not used** (removed: it duplicated Renovate with a broken
  config).
- **Release:** version is the single source of truth in
  `vevor-weatherbridge-go/config.yaml`. A release derives the tag, changelog
  (from Conventional Commits) and the GHCR image from that file. Do not bump
  the version by hand in more than one place.
- Images are published to GHCR per architecture (`…-go-amd64`, `…-go-aarch64`)
  because `config.yaml` references `…-go-{arch}`.

## Reference Links

- Home Assistant app docs: <https://developers.home-assistant.io/docs/apps/>
- Docker base images: <https://github.com/home-assistant/docker-base>
- MQTT discovery: <https://www.home-assistant.io/integrations/mqtt/#mqtt-discovery>
- Conventional Commits: <https://www.conventionalcommits.org/>
- Hadolint: <https://github.com/hadolint/hadolint>
- Semantic Versioning: <https://semver.org/>
