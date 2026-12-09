# NOTICE Generation Fix — Execution Plan

## Problem

`gen-notice.py` produces 400+ file-level entries (terminfo, zoneinfo, CA certs)
instead of component-level entries. Go dependencies (EPL-2.0 paho, BSD
gorilla/x/net) are completely absent. AboutCode HTML output lists individual
files like `/usr/share/zoneinfo/Africa/Cairo` as "components".

## Steps

### Step 0 — Pre-work (DONE)
- [x] Extracted subagent research reports to `docs/subagent-research-reports/`
  - `aboutcode-notice-generation-full.md` (AboutCode Toolkit capabilities)
  - `foss-notice-compliance-full.md` (NOTICE file requirements)
- [x] go-licenses is installed

### Step 1 — Investigate go-licenses locally
Run `go-licenses csv ./...` and `go-licenses save` against the Go module to
see what dependency metadata and license texts are available.

### Step 2 — Rewrite gen-notice.py
Change from flat file-level inventory to proper component grouping:
- Parse Syft CycloneDX SBOM, group by package (purl), not by file path
- Filter out noise paths: zoneinfo/, terminfo/, ca-certificates/, apk/keys/
- Run `go list -m -json all` to capture Go module metadata (name, version,
  license hint)
- Merge both sources into clean AboutCode inventory JSON with:
  - Proper `name` (package name, not file path)
  - `version`
  - `license_expression`
  - `copyright` (where known)
- Output to `/tmp/about-inventory.json`

### Step 3 — Write plain-text NOTICE Jinja2 template
Create `scripts/notice-template.jinja` for AboutCode `--template` flag.
Produce NOTICE.txt (plain text, standard for FOSS compliance in Docker images)
and optionally NOTICE.html.

### Step 4 — Update Dockerfile
Add builder stage step to copy Go dependency license texts:
```
RUN go-licenses save ./... --save_path=/build/licenses
```
Add to runtime stage:
```
COPY --from=builder /build/licenses /usr/share/doc/weatherbridge/licenses/
```

### Step 5 — Update security-supply-chain.yml
- Add `go-licenses csv` step in the build stage or via container
- Install `aboutcode-toolkit` and render NOTICE.txt via `about attrib --template`
- Upload both NOTICE.txt and NOTICE.html as artifacts
- Add `hashFiles()` guards for upload steps

### Step 6 — Quality checks
- `go mod tidy`
- `go fmt ./...`
- `golangci-lint run`
- `go test ./...`

### Step 7 — Write analysis report
Write `tmp/foss-notice-compliance-analysis.md` summarizing changes.

## Design Decisions

1. **Filtering**: Exclude zoneinfo, terminfo, CA cert bundles — they're system
   data files, not licensed components. Alpine system packages (alpine-baselayout,
   musl, busybox, openssl, etc.) ARE attributed.
2. **Output format**: Both NOTICE.txt (in Docker image) and NOTICE.html (artifact).
3. **Go license texts**: go-licenses` `save` copies LICENSE files to
   `/usr/share/doc/weatherbridge/licenses/` in the image.
4. **Copyright strings**: Where Syft provides publisher info, use it. Otherwise
   use standard per-license copyright templates.
