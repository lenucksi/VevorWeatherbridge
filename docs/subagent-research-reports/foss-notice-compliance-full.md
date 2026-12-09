Here is the comprehensive report on NOTICE file requirements for FOSS compliance in a Go Docker project.

---

## 1. License Families Requiring NOTICE/Attribution

### Licenses that explicitly require NOTICE file propagation

- **Apache-2.0** — Section 4(d) of the license mandates: if upstream provides a NOTICE file, any derivative work *must* include a readable copy of its attribution notices. ASF policy *also* requires every Apache project distribution to ship a NOTICE file even if no dependencies require one. [Source: Apache License §4(d)](https://www.apache.org/licenses/LICENSE-2.0); [ASF licensing-howto](https://infra.apache.org/licensing-howto.html)

- **EPL-2.0 (Eclipse Public License)** — Section 3.3 prohibits removal or alteration of attribution notices contained within the program. The Eclipse project guidelines recommend a NOTICE file plus an ABOUT file (or `about.html`) for every bundled third-party component. [Source: EPL-2.0 §3.3](https://www.eclipse.org/org/documents/epl-2.0/EPL-2.0.pdf); [Eclipse Legal Docs](https://blogs.eclipse.org/post/wayne-beaton/legal-documentation-requirements-eclipse-projects)

### Licenses requiring copyright/attribution preservation (typically satisfied via NOTICE or license text bundling)

- **MIT** — Requires preserving the copyright notice and permission notice in all copies or substantial portions. These can be kept in source files or aggregated into a NOTICE file. [Source: MIT license text](https://choosealicense.com/licenses/mit/)

- **BSD-2-Clause / BSD-3-Clause** — Requires reproducing the copyright notice, list of conditions, and disclaimer. BSD-3 adds a non-endorsement clause. No NOTICE file is *required* per se — embedding the license text + copyright suffices. [Source: SPDX comparison](https://spdx.org/licenses/)

- **ISC** — Identical obligation to MIT: preserve copyright + permission notice. [Source: SPDX](https://spdx.org/licenses/)

- **MPL-2.0** — Requires retention of copyright and license notices in modified files; larger work must include a copy of the license.

### Licenses requiring NOTICE-like attribution plus source disclosure

- **GPL-2.0 / GPL-3.0** — §1 (GPL-2) / §5 (GPL-3): must keep intact all copyright notices and all notices disclaiming warranty, and give recipients a copy of the license. Full Corresponding Source must be provided. No dedicated NOTICE file is mandated by GPL text, but project-level notices are common. [Source: GPL-3.0 §4-5](https://www.gnu.org/licenses/gpl-3.0.txt)

- **LGPL-2.1 / LGPL-3.0** — Same attribution requirements as GPL for the library itself; separate source obligations apply only to the library.

- **AGPL-3.0** — Same as GPL-3.0 plus network-use-as-distribution clause (§13).

### Google license classifier categories (used by `go-licenses`)

Google's `licenseclassifier` (used by `go-licenses`, `go-licence-detector`) groups licenses into compliance tiers:
- `notice` — Apache-2.0, BSD, MIT, ISC, MPL → requires copyright notice
- `permissive` — Unlicense, 0BSD → no notice required
- `reciprocal` — LGPL → source for modifications
- `restricted` — GPL, AGPL → full source disclosure
- `forbidden` — no-use licenses

[Source: google/go-licenses licenses package](https://pkg.go.dev/github.com/google/go-licenses/licenses)

---

## 2. Specific Information Each Type of License Requires

### Apache-2.0
- Full license text in a LICENSE file
- Any upstream NOTICE file content must be **bubbled up** to the project's NOTICE file (ASF calls this "propagation")
- Modified files must carry prominent notices stating changes were made (Apache-2.0 §4(b))
- Per ASF policy: project NOTICE must include the ASF boilerplate at top: "Copyright [YYYY] The Apache Software Foundation" + "This product includes software developed at The Apache Software Foundation..."
- NOTICE must list bundled dependencies with copyright notices that have been relocated from their original source files
- *Do not* add anything to NOTICE that is not legally required
- Copyright notices embedded in BSD/MIT licenses do not need duplication in NOTICE — leave them in original locations

### EPL-2.0
- Full EPL-2.0 license text must be included
- Copyright notices and attribution notices cannot be removed or altered (EPL-2.0 §3.3)
- If distributing in binary form, source must be made available (§3.2)
- Eclipse projects use ABOUT files (`about.html`/`about.ini`) per-component alongside NOTICE
- The contributor may add their own appropriate notices (EPL-2.0 §3.3)

### MIT / BSD-2-Clause / BSD-3-Clause
- Reproduce the full license text
- Include the copyright notice exactly as received
- For BSD-3: include the non-endorsement clause
- These permissive requirements are typically satisfied by bundling the upstream LICENSE file; a NOTICE entry is not *legally required* but is a best practice

### GPL-3.0
- Keep intact all copyright notices
- Keep intact all warranty disclaimer notices
- Include a copy of the GPL-3.0 license
- Provide Corresponding Source (full source + build scripts)
- Modified files must carry prominent notices stating they were modified, with date

---

## 3. Best Practices for NOTICE File Structure and Format

### File naming and location
- **Preferred name**: `NOTICE` or `NOTICE.txt` at the repository root, alongside `LICENSE`
- ASF recommends bare names (`NOTICE`, `LICENSE`), `NOTICE.txt` is acceptable
- For Docker images: include `NOTICE` and `LICENSE` in the image filesystem (e.g., `/usr/share/doc/` or alongside the binary)
- For Go CLI tools: `--notices` flag or `NOTICE.txt` bundled in the release artifact

### Format
- **Plain text (UTF-8) is preferred** — no HTML, no PDF for the primary file
- Markdown is acceptable (`NOTICE.md`) but plain text has widest compatibility
- Google recommends pure text for third-party notices
- SPDX spec: "Shall be in a human readable form... Shall be in a syntax that a software tool can read and write" (SPDX v2.3 §4.4)
- OpenChain KWG: NOTICES file format must support automated extraction for compliance artifacts

### Structure (based on ASF template + industry practice)

```
[Project Name]
Copyright [YYYY] [Copyright Holder]

This product includes software developed at
[URL if applicable]

--- Third-Party Notices ---

[Component Name] [Version]
Copyright [YYYY] [Copyright Holder]
Licensed under [License Name] - see third_party/licenses/[component]/LICENSE
```

### Per-ASF template:

```
Apache [PRODUCT_NAME]
Copyright [XXXX-XXXX] The Apache Software Foundation

This product includes software developed at
The Apache Software Foundation (https://www.apache.org/).
```

### Key rules (from [ASF licensing-howto](https://infra.apache.org/licensing-howto.html)):
1. NOTICE must exactly match the distribution's contents
2. Only bundled bits matter — non-bundled dependencies require no NOTICE modifications
3. Do not duplicate the ASF boilerplate line for upstream Apache-2.0 deps unless the dependency's NOTICE has additional non-ASF content that must propagate
4. Copyright notifications relocated from source files must be preserved in NOTICE

---

## 4. Handling Specific Scenarios

### 4a. Direct dependencies vs transitive dependencies

**Rule**: Dependencies of dependencies (transitive deps) are no different from first-order deps for NOTICE purposes. If their bits are bundled, they must be accounted for. [Source: ASF licensing-howto](https://infra.apache.org/licensing-howto.html)

In Go, **all compiled dependencies are statically linked into the binary**. Therefore:
- Every dependency that ends up in the compiled binary is "bundled" and must be accounted for
- `go-licenses` analyzes the full transitive dependency tree from a package/binary
- `go-licenses save --save_path=third_party ./...` collects licenses for all transitive deps
- `go list -m -json all` includes both direct and indirect module deps
- **Tooling**: `elastic/go-licence-detector` has `-includeIndirect` flag; Google's `go-licenses` handles transitive deps automatically

### 4b. Docker base image licenses (Alpine Linux packages)

**Challenge**: The runtime Docker image contains Alpine Linux packages (installed via `apk`) that have their own licenses (GPL-2.0-only, MIT, etc.).

**Requirements and approaches**:
- **Each package's attribution terms must be met.** Alpine packages come under licenses like GPL-2.0, MIT, BSD, ISC, MPL-2.0. All require copyright preservation.
- **Most Docker distributers rely on the distro's own licensing** rather than duplicating per-package notices. See Microsoft's approach: they document that Alpine package licenses are discoverable via `apk list -I` and `apk info --license`.
- **Alpine's Docker image license** page states: "As with all Docker images, these likely also contain other software which may be under other licenses... it is the image user's responsibility to ensure that any use of this image complies with any relevant licenses." [Source](https://hub.docker.com/_/alpine)
- **Practical recommendation**: Document in a `LICENSE-3RD-PARTY` or `NOTICE` file that the Docker image is based on Alpine Linux and list the installed packages + their detected licenses. Reference `apk list -I` output.

**Best practice**:
1. Run `apk list -I` during build to capture installed packages
2. Extract license info via `apk info --license <package>`
3. Include a summary or reference in NOTICE
4. For GPL-licensed base packages (busybox, apk-tools, alpine-baselayout), note that source is available from `https://gitlab.alpinelinux.org/alpine/aports`

### 4c. Build-time only dependencies vs runtime dependencies

**Rule (ASF)**: Do not modify LICENSE/NOTICE for non-bundled dependencies. [Source: ASF licensing-howto](https://infra.apache.org/licensing-howto.html)

**For Go projects**:
- Go statically links dependencies into the binary by default (with CGO_ENABLED=0, which is the multi-stage Docker build approach used here)
- All Go dependencies (direct + indirect) end up in the final binary and are "bundled"
- **Build-stage tooling** (golang:1.26-alpine base image, apk packages installed only in builder stage) are NOT in the final image and need not be listed in NOTICE for the distribution
- **Exception**: If build tools leave artifacts in the runtime image (e.g., `/usr/share/doc/`), those count as bundled
- Alpine base image packages installed in the **runtime stage** (FROM ghcr.io/home-assistant/amd64-base:3.23) ARE bundled and must be accounted for

---

## 5. Industry Standards and Common Templates

### Industry standards

| Standard | Role |
|----------|------|
| **SPDX 2.3+** | Machine-readable SBOM; `FileNotice` field (§8.13) captures per-file notices; can include NOTICE-equivalent data in structured JSON/RDF format |
| **OpenChain ISO 5230** | Requires documented procedure for preparing Compliance Artifacts including NOTICES files, retention for ≥3 years after last distribution |
| **REUSE Software (FSFE)** | Recommends `LICENSES/` directory + SPDX headers in every file; NOTICE is not explicitly required but attribution info must be machine-readable |
| **Google third_party** | `METADATA` file per dep + `licenses()` BUILD rule + LICENSE file per dep; compliance linter validates against common mistakes |
| **AboutCode (nexB)** | Per-component ABOUT files (YAML) documenting provenance; `notice_file` field for legal notices |

### Recommended approach for Go Docker projects

**Google's `go-licenses`** is the de-facto standard for Go:

```bash
go-licenses csv ./...
go-licenses save --save_path=third_party/licenses ./...
```

**Elastic's `go-licence-detector`** generates NOTICE from Go modules:

```bash
go list -m -json all | go-licence-detector -includeIndirect \
  -noticeOut=NOTICE.txt -depsOut=dependencies.asciidoc
```

**Combined workflow** (based on ckeletin-go pattern [source](https://github.com/peiman/ckeletin-go/blob/main/docs/licenses.md)):
1. `go-licenses csv ./...` → audit CSV
2. `go-licenses save --save_path=third_party/licenses ./...` → save all license texts
3. Generate NOTICE file with per-component entries
4. Add Alpine package licensing appendix
5. Bundle everything in Docker image at `/usr/share/doc/` or alongside binary

---

## 6. NOTICE vs ABOUT vs CREDITS vs THIRD_PARTY_NOTICES

| File | Purpose | Content | When to use |
|------|---------|---------|-------------|
| **NOTICE** | License-mandated attribution (Apache-2.0 §4(d), EPL-2.0, GPL copyright notices) | ASF boilerplate + per-component copyright attributions that must propagate; references to license texts | **Required** for Apache-2.0/EPL projects; best practice for all FOSS |
| **ABOUT file** (AboutCode) | Per-component provenance metadata in YAML | Package name, version, license expression, copyright, notice_file path, source URL | For structured machine-readable compliance per component; optional supplement to NOTICE |
| **CREDITS** | Concise human-readable attribution (not legally required in most cases) | Component name + license name only (no full license text) | In-game credits, store pages, UI "About" dialogs; **does not** replace NOTICE for legal compliance |
| **THIRD_PARTY_NOTICES** / THIRDPARTYLICENSE | Comprehensive per-component attribution with full license texts | Component name + version + copyright + full license text per dependency | Industry de-facto aggregate file; most thorough; effectively supersedes a bare NOTICE |
| **compliance-manifest.json** | Machine-readable SBOM for diffing/auditing | Structured JSON with SPDX identifiers, URLs, hashes | CI/CD pipelines, release auditing, regulatory compliance |

**Key distinction** (from [Kevin Bjorvand's compliance analysis](https://bjorv.com/articles/compliance/export-unity-credits-and-compliance-manifests-before-release/)):
- **NOTICE** is legally required by certain licenses — it is the *minimum*
- **THIRD_PARTY_NOTICES** is the common superset format that satisfies all permissive/copyleft attribution requirements
- **CREDITS** is marketing/UX, not a substitute for legal notices
- **SBOM/manifest** is machine-readable infrastructure, not a substitute for human-readable legal notice

**OpenChain [§3.4.1 guidance](https://openchain-project.github.io/OpenChain-KWG/en/guide/iso5230_guide/4-artifacts/1-compliance-artifacts/)**: Determine artifact types per license:
- Notice obligation licenses (MIT, Apache-2.0, BSD) → NOTICES file
- GPL-2.0/3.0 → NOTICES file + source code package
- LGPL → NOTICES file + library source (if modified)

---

## Summary for Your Project

Your project (`github.com/lenucksi/vevor-weatherbridge-go`) has these compliance obligations:

1. **Project code**: GPL-3.0-or-later (per SPDX headers in all `.go` files, contrary to the CLAUDE.md "MIT-licensed" note). MUST include full GPL-3.0 license text, copyright notices, and offer Corresponding Source.
2. **`eclipse/paho.mqtt.golang`** (EPL-2.0): Requires EPL-2.0 license text + attribution notices preserved. Source must be available.
3. **`gorilla/websocket`** (BSD-2-Clause): Requires BSD license text + copyright notice.
4. **`golang.org/x/net`** + **`golang.org/x/sync`** (BSD-3-Clause): Requires BSD-3 license text + copyright + non-endorsement clause.
5. **Alpine base image packages** (busybox: GPL-2.0, musl: MIT, apk-tools: GPL-2.0, etc.): Each has attribution requirements; document packages + licenses.
6. **No NOTICE file currently exists** — this should be created.

**Recommended deliverable files**:
- `/vevor-weatherbridge-go/NOTICE.txt` — project-level attribution with all third-party notices
- `/vevor-weatherbridge-go/third_party/licenses/` — verbatim license texts for each dependency (auto-generated by `go-licenses save`)
- Docker image placement: copy NOTICE.txt to `/usr/share/doc/weatherbridge/NOTICE.txt` in runtime stage
