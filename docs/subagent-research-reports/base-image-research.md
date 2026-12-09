Now I have all the information needed. Here is my comprehensive report:

---

## Comprehensive Research Report: VevorWeatherbridge Base Image Analysis

### 1. Current Dockerfile and Base Image Specs

**Dockerfile location:** `/home/jo/kit/homeass/VevorWeatherbridge/vevor-weatherbridge-go/Dockerfile`

**Multi-stage build structure:**

| Stage | Image | Purpose |
|-------|-------|---------|
| **Builder** | `golang:1.26-alpine@sha256:91eda977...` | Compile Go binary with CGO_ENABLED=0 |
| **Runtime** | `ghcr.io/home-assistant/amd64-base:3.21` (via `BUILD_FROM` ARG) | Run the compiled binary |

**Architecture mapping** (in all three workflow files and the Dockerfile ARG default):

| Architecture | HA Base Image |
|---|---|
| `amd64` | `ghcr.io/home-assistant/amd64-base:3.21` |
| `armv7` | `ghcr.io/home-assistant/armv7-base:3.21` |
| `aarch64` | `ghcr.io/home-assistant/aarch64-base:3.21` |
| `armhf` | `ghcr.io/home-assistant/armhf-base:3.21` |
| `i386` | `ghcr.io/home-assistant/i386-base:3.21` |

**Additional related files:**
- `/home/jo/kit/homeass/VevorWeatherbridge/vevor-weatherbridge-go/build.json`
- `/home/jo/kit/homeass/VevorWeatherbridge/vevor-weatherbridge-go/config.yaml`
- `/home/jo/kit/homeass/VevorWeatherbridge/.github/workflows/build-addon.yml`
- `/home/jo/kit/homeass/VevorWeatherbridge/.github/workflows/rebuild-nightly.yml`
- `/home/jo/kit/homeass/VevorWeatherbridge/.github/workflows/security-supply-chain.yml`

---

### 2. Are There Newer HA Base Images Available?

**YES.** The [home-assistant/docker-base](https://github.com/home-assistant/docker-base) repository currently publishes:

| Alpine Version | Status |
|---|---|
| `3.21` | **Currently used** -- still available, older |
| `3.22` | Available |
| `3.23` | **Latest** -- current `latest` tag |

The current release of the base image is **2026.03.1** (published 2026-03-17).

Additionally, **starting from the 2026.03.1 release**, HA now publishes **multi-arch images**:
```
ghcr.io/home-assistant/base:3.23
```
instead of the per-architecture images. The old per-arch images (`amd64-base`, `aarch64-base`, etc.) are still available but the multi-arch image is now recommended. This could simplify the workflow since you would no longer need the arch-to-image mapping step.

**Recommendation:** Upgrade from `3.21` to `3.23` (or at minimum `3.22`).

---

### 3. Packages in the HA Base Image (and What Could Be Stripped)

From the [HA docker-base `alpine/Dockerfile`](https://github.com/home-assistant/docker-base/blob/master/alpine/Dockerfile), these APK packages are **permanently installed**:

| Package | Needed for weatherbridge? |
|---|---|
| `bash` | **Yes** -- required by `run.sh` which uses `bashio::` functions |
| `ca-certificates` | **Yes** -- needed for HTTPS / WU forwarding |
| `tzdata` | **Yes** -- timezone support |
| `bind-tools` | **No** -- DNS utilities (dig, nslookup), not used |
| `curl` | **No** -- not used by Go binary (which uses `net/http`) |
| `jq` | **No** -- JSON processor, not used |
| `libstdc++` | **No** -- C++ runtime, not needed for pure Go binary |
| `xz` | **No** -- XZ compression, not used |

Additionally, these **build artifacts** are included in the final image:

| Component | Needed? |
|---|---|
| **S6-Overlay** (v3.2.2.0) | **Partially** -- the `/init` entrypoint is used by HA addon convention, but `run.sh` doesn't use s6 services |
| **jemalloc** (v5.3.0) | **No** -- memory allocator, Go has its own allocator |
| **bashio** (v0.17.5) | **Yes** -- used extensively by `run.sh` for HA config reading |
| **tempio** (v2024.11.2) | **No** -- template processor, not used |

**Redundant packages in the Dockerfile:** The runtime stage runs:
```dockerfile
RUN apk add --no-cache ca-certificates tzdata
```
But both are **already included** in the HA base image. These `apk add` lines can be removed entirely.

---

### 4. Go Version Status

| Where | Version | Status |
|---|---|---|
| **Dockerfile** | `golang:1.26-alpine` | Pinned to SHA `91eda977...` -- this SHA corresponds to **1.26.3** (from mid-May 2026) |
| **Latest available** | `golang:1.26.4-alpine3.23` | Released **2026-06-02** (5 days ago) |
| **Upcoming** | Go 1.27 | In release freeze, expected July 2026 |
| **go.mod** | `go 1.25.0` | Stale -- should be bumped to `1.26.0` or `1.26.4` |
| **build.json (stale!)** | `golang:1.22-alpine` | **Discrepancy** -- Dockerfile was updated but build.json was not |

**The pinned SHA in the Dockerfile is stale.** Go 1.26.4 was released on 2026-06-02 and includes security fixes for `crypto/x509`, `mime`, and `net/textproto`. The Dockerfile should be updated to either:
- Remove the SHA pin (let the `golang:1.26-alpine` tag float) or
- Pin to the new `1.26.4` SHA

---

### 5. Discrepancies Found

| Issue | Location | Detail |
|---|---|---|
| **build.json vs Dockerfile** | `build.json:3-7` | References `golang:1.22-alpine` but Dockerfile uses `1.26-alpine` |
| **Redundant apk add** | `Dockerfile:47` | `ca-certificates` and `tzdata` are already in the base image |
| **Stale Go SHA** | `Dockerfile:19` | Digest `91eda977...` is for 1.26.3, latest is 1.26.4 |
| **Stale go.mod** | `go.mod:3` | Says `go 1.25.0` but building with 1.26 |
| **Nightly check limited** | `rebuild-nightly.yml:53` | Only checks `amd64` for base image updates, other archs unchecked |
| **No 3.22/3.23 awareness** | All workflow files | Hardcoded to `:3.21` everywhere |

---

### 6. Recommendation: Base Image Version Auto-Detection Script

Here is a recommended script approach. The project already has the `lucacome/docker-image-update-checker` action for digest-based detection. However, for **version** bumps (e.g., 3.21 to 3.22, or 3.22 to 3.23), a different approach is needed.

**Recommended GitHub Actions step to check for latest HA base image version:**

```yaml
- name: Check for latest HA base image version
  id: ha-base-version
  run: |
    # Query the GHCR API for available tags on the HA base image
    TAGS=$(curl -s "https://ghcr.io/v2/home-assistant/base/tags/list" | jq -r '.tags[]' | grep -E '^3\.' | sort -V | tail -1)
    echo "Latest HA base version: $TAGS"
    echo "version=$TAGS" >> $GITHUB_OUTPUT
    
    # Compare with current
    CURRENT="3.21"
    if [ "$TAGS" != "$CURRENT" ]; then
      echo "newer=true" >> $GITHUB_OUTPUT
      echo "UPGRADE AVAILABLE: $CURRENT -> $TAGS"
    else
      echo "newer=false" >> $GITHUB_OUTPUT
    fi
```

**Alternative approach using `regctl` (regclient) for digest comparison across all architectures:**

```yaml
- name: Check HA base image digest per architecture
  run: |
    for ARCH in amd64 armv7 aarch64 armhf i386; do
      case $ARCH in
        amd64)   HA_ARCH="amd64" ;;
        armv7)   HA_ARCH="armv7" ;;
        aarch64) HA_ARCH="aarch64" ;;
        armhf)   HA_ARCH="armhf" ;;
        i386)    HA_ARCH="i386" ;;
      esac
      CURRENT_DIGEST=$(regctl image digest "ghcr.io/home-assistant/${HA_ARCH}-base:3.21")
      BUILT_DIGEST=$(regctl image digest "ghcr.io/${GITHUB_REPOSITORY_OWNER}/vevor-weatherbridge-go-${ARCH}:latest")
      echo "Arch $ARCH: base=$CURRENT_DIGEST built=$BUILT_DIGEST"
    done
```

**Full recommended workflow update:**
1. Replace the hardcoded `3.21` with a dynamic value read from a file or determined at workflow runtime
2. Move the base image version to `build.json` as the single source of truth
3. Use a nightly workflow step to query the GHCR API and file an issue or send a notification when a newer version is detected
4. Upgrade the nightly check from only `amd64` to all five architectures

---

### Summary Table: All Files and Key Findings

| File (path from project root) | Key Content |
|---|---|
| `vevor-weatherbridge-go/Dockerfile` | Multi-stage: `golang:1.26-alpine` -> `ghcr.io/.../amd64-base:3.21` |
| `vevor-weatherbridge-go/build.json` | **Stale**: says `golang:1.22-alpine` for all archs |
| `vevor-weatherbridge-go/go.mod` | `go 1.25.0` (should be 1.26.x) |
| `vevor-weatherbridge-go/config.yaml` | Addon config, version `0.1.8`, 5 architectures |
| `.github/workflows/build-addon.yml` | Builds 5 archs, maps each to `*-base:3.21`, passes `BUILD_FROM` |
| `.github/workflows/rebuild-nightly.yml` | Checks `amd64-base:3.21` digest, triggers full rebuild |
| `.github/workflows/security-supply-chain.yml` | SBOM/scan, hardcodes `amd64-base:3.21` |

| Finding | Recommendation |
|---|---|
| HA base `3.21` -> `3.23` available | Upgrade to `3.23` (latest Alpine) |
| `golang:1.26-alpine` SHA is stale | Update to `1.26.4` SHA or remove pin |
| `build.json` has wrong Go version | Update to match Dockerfile |
| `ca-certificates` + `tzdata` apk in Dockerfile | Remove -- already in base image |
| Nightly check only covers amd64 | Extend to all 5 architectures |
| No version detection for base image bumps | Add GHCR API check script |
| HA now recommends multi-arch `base:3.23` | Consider migrating from per-arch images |
