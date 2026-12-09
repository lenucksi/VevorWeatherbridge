Here is my complete research report for the 6 open Scorecard alerts.

---

## COMPREHENSIVE SCORECARD ALERT RESOLUTION PROPOSAL

### Project: VevorWeatherbridge (`lenucksi/VevorWeatherbridge`)

---

## EXECUTIVE SUMMARY

The project has made partial progress on supply-chain security (SBOM, vulnerability scanning, Scorecard workflow itself, dependency pinning) but has **5 open Scorecard areas** needing remediation. The fixes span three categories: **workflow YAML edits**, **new governance documents**, and **GitHub repo settings changes**.

---

## ALERT 1: Token-Permissions (2 sub-alerts)

### What Scorecard Requires

The Token-Permissions check requires that:
1. Every workflow's **top-level** permissions are set to `read-all` (or `contents: read` with NO write permissions at the top level)
2. Any **write** permission needed by a job must be declared at the **job level** only, using `permissions:` under the `jobs.<job_id>` key
3. The highest score (10/10) comes from `permissions: read-all` at the top with write permissions scoped to individual jobs

### Current State

**4 out of 8 workflows** have write permissions declared at the top level instead of at the job level:

| Workflow | Top-Level Permissions | Problem |
|---|---|---|
| `security-supply-chain.yml` | `contents: read`, `security-events: write`, `packages: write` | `security-events: write` and `packages: write` should be job-level |
| `dependency-review.yml` | `contents: read`, `pull-requests: write` | `pull-requests: write` should be job-level |
| `release-please.yml` | `contents: write`, `pull-requests: write` | Both `contents: write` and `pull-requests: write` should be job-level |
| `rebuild-nightly.yml` | `contents: read`, `packages: write` | `packages: write` should be job-level |

The remaining 4 workflows (`scorecard.yml`, `build-addon.yml`, `ci.yml`, `actionlint.yml`) either already have `read-all` or `contents: read` at the top level, which is compliant.

### Files to Modify and How

**File 1: `.github/workflows/security-supply-chain.yml`**

Change top-level to:
```yaml
permissions: read-all
```

Add to the job `sbom-and-scan`:
```yaml
jobs:
  sbom-and-scan:
    name: SBOM + Vuln Scan + Notices
    runs-on: ubuntu-latest
    permissions:
      contents: read
      security-events: write
      packages: write
```

**File 2: `.github/workflows/dependency-review.yml`**

Change top-level to:
```yaml
permissions: read-all
```

Add to each job (there are two jobs `dependency-review` and `go-security-scan`):
- For `dependency-review` job: add `permissions: { contents: read, pull-requests: write }`
- For `go-security-scan` job: add `permissions: { contents: read }` (it only reads)

**File 3: `.github/workflows/release-please.yml`**

Change top-level to:
```yaml
permissions: read-all
```

For the `release-please` job, add:
```yaml
    permissions:
      contents: write
      pull-requests: write
```

For the `trigger-build` job, add:
```yaml
    permissions:
      contents: read
```

**File 4: `.github/workflows/rebuild-nightly.yml`**

Change top-level to:
```yaml
permissions: read-all
```

Add to the `check` job:
```yaml
    permissions:
      contents: read
      packages: read   # or packages: write if it does push operations
```

Add to the `rebuild` job:
```yaml
    permissions:
      contents: read
      packages: write
```

### GitHub Settings

No GitHub settings changes needed for this alert.

---

## ALERT 2: Branch-Protection

### What Scorecard Requires

The Branch-Protection check uses a **tiered scoring system** (0-10):

| Tier | Points | Requirements |
|---|---|---|
| 1 | 3/10 | Prevent force push, prevent branch deletion |
| 2 | 6/10 | Require PRs, require >=1 reviewer, require up-to-date, require approval of most recent push (admin) |
| 3 | 8/10 | Require >=1 status check passing |
| 4 | 9/10 | Require >=2 reviewers, require Code Owners review |
| 5 | 10/10 | Dismiss stale reviews, include admins in enforcement |

The check applies to the **default branch** (main) and any release branches.

### Current State

The `main` branch currently has **zero** branch protection rules configured. Score: **0/10**.

### Files to Modify

No files. This is purely a **GitHub repository settings** change. Use either:
- **GitHub Rulesets** (recommended -- newer, more flexible, readable by Scorecard's default GITHUB_TOKEN)
- **Classic Branch Protection Rules** (older, requires admin token for full Scorecard visibility)

### GitHub Settings to Configure

**Option A: Using GitHub Rulesets (Recommended)**

Create a new ruleset:
1. **Settings > Rules > Rulesets > New ruleset**
2. Name: `Protect main branch`
3. Enforcement status: `Active`
4. Target branches: `main` and `release-please--branches--main`
5. Rules:
   - [x] Require a pull request before merging
     - [x] Required approvals: **1** (minimum for Tier 2; 2 for Tier 4)
     - [x] Require review from Code Owners
     - [x] Require approval of the most recent reviewable push
     - [x] Dismiss stale pull request approvals when new commits are pushed
   - [x] Require status checks to pass
     - [x] Require branches to be up to date before merging
     - [x] Add status checks: `CI Summary`, `Scorecard Analysis`, `Dependency Review`, `Actionlint`
   - [x] Block force pushes
   - [x] Block deletions
   - [x] Require last push approval
   - [x] Bypass list: Only repository admins

**To reach Tier 4 (9/10):** Set required approvals to 2 and enable Code Owners review.
**To reach Tier 5 (10/10):** Also require `Dismiss stale reviews` and ensure admins are not bypassing.

**Option B: Using Classic Branch Protection**

Settings > Branches > Add rule:
- Branch name pattern: `main`
- [x] Require a pull request before merging
  - Require approvals: 1 (or 2 for higher tier)
  - [x] Dismiss stale pull request approvals when new commits are pushed
  - [x] Require review from Code Owners
  - [x] Require approval of the most recent reviewable push
- [x] Require status checks to pass before merging
  - [x] Require branches to be up to date
  - Status checks: `CI Summary`, `Scorecard Analysis`, `Dependency Review`, `Actionlint`
- [x] Require conversation resolution before merging
- [x] Do not allow bypassing the above settings
- [x] Lock branch
- [x] Allow force pushes: select "Never"
- [x] Allow deletions: **uncheck** (prevent deletion)

---

## ALERT 3: Code-Review

### What Scorecard Requires

The Code-Review check examines the **last ~30 commits** and checks:
- Were they merged via PR with at least one approval?
- Are there unreviewed human-authored changes?

Scoring:
- If all commits were reviewed: 10/10
- If bot-only unreviewed changes: inconclusive (no penalty)
- If any human change was unreviewed: -7 points per single change, additional -3 if multiple unreviewed

### Current State

Without branch protection requiring PR reviews, commits may be pushed directly to `main`. Looking at the commit history, the project has human commits that were likely pushed directly. Score: likely **0/10 or very low**.

### Files to Modify

No files. This is also a **GitHub repo settings** fix, overlapped entirely with Branch-Protection above. Once branch protection requires PRs + reviews, new commits must go through review.

### Additional: Create CODEOWNERS file

To satisfy the "Require review from Code Owners" criteria in Branch-Protection Tier 4 and improve Code-Review score, create:

**File: `.github/CODEOWNERS`**
```
# Default owner for everything
* @lenucksi

# Go-specific code
vevor-weatherbridge-go/ @lenucksi

# GitHub Actions
.github/workflows/ @lenucksi

# Configuration
*.yaml @lenucksi
*.yml @lenucksi
```

### Additional: Create PULL_REQUEST_TEMPLATE

**File: `.github/PULL_REQUEST_TEMPLATE.md`**
```markdown
## Description
<!-- Describe the changes in this PR -->

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update
- [ ] Dependency update

## Testing
- [ ] Tests pass locally (`go test ./...`)
- [ ] Linting passes (`golangci-lint run`)

## Checklist
- [ ] I have read CONTRIBUTING.md
- [ ] My code follows the project style
- [ ] I have updated documentation as needed
```

---

## ALERT 4: Vulnerabilities

### What Scorecard Requires

The Vulnerabilities check queries the **OSV (Open Source Vulnerabilities)** database for known, unfixed vulnerabilities in:
- The project's own code
- Direct dependencies
- Transitive (indirect) dependencies

### Current State

The project already has robust vulnerability scanning:
- **Dependabot**: Configured for gomod, docker, GitHub Actions (`.github/dependabot.yml`)
- **Renovate**: Configured with vulnerability alerts (`.github/renovate.json`)
- **Grype**: Scans Docker images for CVEs (in `security-supply-chain.yml`)
- **Trivy**: Scans Docker images for CVEs (in `security-supply-chain.yml`)
- **govulncheck**: Scans Go vulnerabilities (in `dependency-review.yml`)

However, Scorecard checks **open, unfixed CVEs**. If there are open Dependabot alerts or OSV entries for Go package dependencies, Scorecard will report a low score.

### Files to Modify

**Action required: Resolve all open Dependabot alerts.**

1. Check open alerts: `https://github.com/lenucksi/VevorWeatherbridge/security/dependabot`
2. Update Go dependencies to patched versions:
   ```bash
   cd vevor-weatherbridge-go
   go mod tidy
   go get -u ./...
   go mod verify
   ```
3. If a vulnerability is confirmed as not exploitable in this project's context, create an `osv-scanner.toml` file to suppress it:

**File: `osv-scanner.toml`** (place in project root)
```toml
[[IgnoredVulns]]
id = "GHSA-xxxx-xxxx-xxxx"
reason = "This vulnerability does not affect the project because [reason]"
```

### GitHub Settings

Enable **Dependabot security updates** and **Dependabot alerts** (Settings > Security & analysis):
- [x] Dependabot alerts
- [x] Dependabot security updates
- [x] GitHub Advisory Database access

---

## ALERT 5: CII-Best-Practices

### What Scorecard Requires

The check looks for an **OpenSSF Best Practices Badge** at https://www.bestpractices.dev/. Scoring:
- Gold badge: 10/10
- Silver badge: 7/10
- Passing badge: 5/10
- In progress: 2/10

### Current State

The project has **no badge**. Score: **0/10**.

### Files to Modify

Several new governance files are needed to meet the badge criteria.

**File 1: `CONTRIBUTING.md`** (project root)

Required by criteria `contribution_requirements` (MUST for Silver, SHOULD for Passing).

Create a file covering:
- How to set up the development environment
- Coding standards (Go best practices, `gofmt`, `golangci-lint`)
- PR workflow (branch from main, open PR, get review)
- Commit message conventions (conventional commits already in use via Renovate)
- Testing requirements (`go test ./...`)
- Link to CODE_OF_CONDUCT

Minimum content (SHOULD level):
```markdown
# Contributing to VevorWeatherbridge

## Development Setup
- Go 1.24+
- Docker
- Home Assistant (for add-on testing)

## Code Standards
- Format: `go fmt`
- Lint: `golangci-lint run`
- Test: `go test ./...`

## Pull Request Process
1. Create a feature branch from `main`
2. Make changes with clear commit messages
3. Ensure all CI checks pass
4. Open a PR and request review

## Dependency Updates
- Automated via Renovate bot
- Do not manually update dependencies unless fixing a vulnerability
```

**File 2: `CODE_OF_CONDUCT.md`** (project root)

Required by CII criteria for higher badge levels.

```markdown
# Contributor Covenant Code of Conduct

## Our Pledge
We pledge to make participation in this project a harassment-free experience...

## Enforcement
Project maintainer: @lenucksi

## Attribution
This Code of Conduct is adapted from the Contributor Covenant, version 2.1.
```

**File 3: `GOVERNANCE.md`** (project root) -- optional but recommended

Documents who maintains the project, decision-making process, etc.

**File 4: Create a `docs/` or `dev-docs/` security documentation file**

References CII criteria `documentation_basics` -- the README covers installation and usage, which is good.

### Other Actions

1. **Apply for the badge** at https://www.bestpractices.dev/projects/new
2. Provide the repo URL: `https://github.com/lenucksi/VevorWeatherbridge`
3. The platform will check many criteria automatically
4. Fill out the self-certification form, answering:
   - **Baseline**: MUST-level security requirements
   - **Passing**: SHOULD and SUGGESTED items
   - **Silver/Gold**: Additional process requirements (optional)
5. Current strengths the project can already claim:
   - GPLv3 license (FLOSS)
   - Public repo
   - HTTPS-only (GitHub)
   - Security policy exists
   - Dependency update tools (Dependabot + Renovate)
   - CI tests in GitHub Actions
   - SAST (SonarCloud, CodeQL, gosec)
   - Binary artifacts not checked in

---

## PRIORITY ORDER FOR FIXES

### Priority 1: Token-Permissions (Highest Risk, Easiest Fix)
- **Risk**: High (compromised token with write access could push malicious code)
- **Effort**: Low (edits to 4 YAML files, clear-cut changes)
- **Impact**: Fixes 2 open alerts immediately
- **No conflicts** with any other change

### Priority 2: Branch-Protection (High Risk, Medium Effort)
- **Risk**: High (unprotected branch allows force pushes, unreviewed code)
- **Effort**: Medium (GitHub settings changes, ~15 minutes)
- **Impact**: Also improves Code-Review score (overlapping requirement)
- **No conflicts** -- this is purely a GitHub settings change

### Priority 3: Vulnerabilities (High Risk, Variable Effort)
- **Risk**: High (known unfixed vulnerabilities are readily exploitable)
- **Effort**: Variable (depends on how many open Dependabot alerts exist)
- **Impact**: Direct Scorecard score improvement + reduced exploit surface
- **No conflicts** with other changes

### Priority 4: Code-Review (High Risk, Partially Addressed by Priority 2)
- **Risk**: High (unreviewed code can contain intentional or unintentional vulnerabilities)
- **Effort**: Low (creating CODEOWNERS + PR template, then branch protection handles enforcement)
- **Impact**: Improves both Branch-Protection Tier 4 (Code Owners) and Code-Review checks
- **No conflicts** -- builds on Branch-Protection fix

### Priority 5: CII-Best-Practices (Low Risk, Ongoing Effort)
- **Risk**: Low (informational check about holistic best practices)
- **Effort**: Medium (creating CONTRIBUTING.md, CODE_OF_CONDUCT.md, applying for badge)
- **Impact**: Improves project maturity signal for consumers
- **No conflicts** with any other change

---

## CONFLICT ANALYSIS

| Fix | Conflicts With | Rationale |
|---|---|---|
| Token-Permissions | None | Pure YAML config changes to 4 workflow files |
| Branch-Protection | None | Pure GitHub repo settings; complements Code-Review |
| Vulnerabilities | None | Dependency updates + optional osv-scanner.toml |
| Code-Review | None | New files (CODEOWNERS, PR template); enforced by Branch-Protection |
| CII-Best-Practices | None | New governance files; orthogonal to all other changes |

**All 5 fixes are independent and can be implemented in any order** without conflicts.

---

## SUMMARY OF ALL FILES TO CREATE/MODIFY

### Files to Modify (existing)
| File | Change |
|---|---|
| `.github/workflows/security-supply-chain.yml` | Move `packages: write` and `security-events: write` to job level |
| `.github/workflows/dependency-review.yml` | Move `pull-requests: write` to job level |
| `.github/workflows/release-please.yml` | Move `contents: write` and `pull-requests: write` to job level |
| `.github/workflows/rebuild-nightly.yml` | Move `packages: write` to job level |

### Files to Create (new)
| File | Purpose | Related Alert |
|---|---|---|
| `.github/CODEOWNERS` | Code ownership definition | Branch-Protection (Tier 4), Code-Review |
| `.github/PULL_REQUEST_TEMPLATE.md` | Standardize PR submissions | Code-Review |
| `CONTRIBUTING.md` | Development contribution guide | CII-Best-Practices |
| `CODE_OF_CONDUCT.md` | Community behavior standards | CII-Best-Practices |
| `GOVERNANCE.md` (optional) | Project governance model | CII-Best-Practices |
| `osv-scanner.toml` (if needed) | Suppress false-positive CVEs | Vulnerabilities |

### GitHub Settings to Configure
| Setting | Location | Related Alert |
|---|---|---|
| Branch protection rules / rulesets for `main` | Settings > Rules > Rulesets | Branch-Protection, Code-Review |
| Require PRs with 1+ approvals | Ruleset settings | Branch-Protection, Code-Review |
| Require status checks (CI Summary, Scorecard) | Ruleset settings | Branch-Protection |
| Protect against force pushes and deletions | Ruleset settings | Branch-Protection |
| Dependabot alerts + security updates | Settings > Security & Analysis | Vulnerabilities |
| Apply for OpenSSF Best Practices badge | https://www.bestpractices.dev/ | CII-Best-Practices |
