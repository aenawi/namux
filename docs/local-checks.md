# Local checks (and push gates)

**Status**: Active. Local quality and security gates for this Go CLI, plus [TAGtastic](https://github.com/aenawi/tagtastic) release codenames (`arabian_birds`).

There is **one definition of good code**: whatever passes `make verify` and `make security-strict` may be pushed. The pre-push hook runs `make pre-push` (verify + security-push).

## Layered defense

| Layer | When | What | Speed |
| --- | --- | --- | --- |
| `make verify` | before PR / via pre-push | gofmt, `go vet`, tests (race), golangci-lint (incl. gosec), build | ~30–90s |
| `make security` | manual review | gosec + govulncheck + gitleaks (report only) | ~20s |
| `make security-push` | every push | gosec + gitleaks **fail**; govulncheck **warn** (set `GOVULNCHECK_STRICT=1` to fail) | ~20s |
| `make security-strict` | before release | gosec + gitleaks + govulncheck all **fail** on findings | ~20s |
| `.githooks/pre-push` | every `git push` | `make pre-push` (= verify + security-push); blocks direct push to `main`/`master` | ~1–2 min |

Skip hooks only in emergencies: `git push --no-verify`.

## One-time setup

```bash
# From repo root
make tools          # gosec, govulncheck, golangci-lint, tagtastic
brew install gitleaks   # if not already installed

make hooks-install  # git config core.hooksPath .githooks
make release-name   # write RELEASE_NAME via tagtastic arabian_birds
make build
./namux version
```

Confirm hooks:

```bash
git config --get core.hooksPath   # → .githooks
```

## Release codenames (TAGtastic)

| File / command | Role |
| --- | --- |
| `.tagtastic.yaml` | default theme = `arabian_birds` |
| `VERSION` | SemVer source of truth |
| `RELEASE_NAME` | current codename slug (e.g. `houbara-bustard`) |
| `make release-name` | regenerate `RELEASE_NAME` with tagtastic |
| `make codename` | preview a name without writing |
| `make build` | bakes `VERSION` + `RELEASE_NAME` into the binary via ldflags |

```bash
make release-name
make build
./namux version
# → 0.1.0 (crab-plover) commit=abc1234 built=2026-...
```

Codename theme is **Arabian birds** (English display names; Arabic vernaculars live in tagtastic theme descriptions). Not related to tmux/mux branding.

## When to run what

| Moment | Command |
| --- | --- |
| Before commit | optional: `make fmt && make test` |
| Before push | automatic via hook → `make pre-push` |
| Before opening a PR | `make verify` |
| Security review | `make security` (report) |
| Before a release | `make security-strict` (or upgrade Go if stdlib CVEs) |
| Cut a release name | `make release-name && make build` |

**Note:** `govulncheck` may flag **stdlib** CVEs fixed only by upgrading the local Go toolchain (e.g. go1.26.1 → go1.26.5). Those do not block push by default; they **do** fail `make security-strict`.

## Tool notes

### golangci-lint

Config: [`.golangci.yml`](../.golangci.yml). Includes **gosec** so SAST runs as part of `make lint` / `make verify`.

### gosec

Also run standalone in `make security*`. `G404` (weak PRNG) is excluded — Namelix seed generation is not crypto-sensitive.

### govulncheck

Checks the module graph against [vuln.go.dev](https://vuln.go.dev). namux has no third-party deps today; still run to catch stdlib advisories.

### gitleaks

Config: [`.gitleaks.toml`](../.gitleaks.toml). Scans the working tree for leaked secrets. Test files are allowlisted for synthetic fixtures.

## What the gates cover

| Concern | How namux handles it |
| --- | --- |
| Format / vet / tests / build | `make verify` |
| Go SAST | `golangci-lint` (gosec) + standalone `gosec` |
| Dependency / stdlib CVEs | `govulncheck` |
| Secrets | `gitleaks` |
| Pre-push automation | pure `.githooks/pre-push` (no Node) |
| Version identity | `VERSION` file + `RELEASE_NAME` (tagtastic) + ldflags |
