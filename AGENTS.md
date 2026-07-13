# AGENTS.md — namux

Instructions for AI coding agents (Codex, Grok, Claude, OpenCode, Pi, etc.) using or extending this tool.

## What this is

**Namux** is an independent Go CLI for brandable business/domain names.  
Default backend: unofficial adapter to [Namelix](https://namelix.com) (`POST https://namelix.com/generate`) in `internal/namelix`.  
**Not** an official Namelix product.

## How to invoke (preferred)

```bash
# From repo root after build
go run ./cmd/namux generate "<keywords>" \
  --description "<one sentence>" \
  --style brandable \
  --random medium \
  --ext com,io,ai \
  --require-domains \
  --available \
  --limit 20 \
  --format json --pretty
```

Always prefer `--format json` when parsing results programmatically.

## Discover contract

```bash
go run ./cmd/namux schema
go run ./cmd/namux styles
go run ./cmd/namux extensions
go run ./cmd/namux generate -h
```

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | OK, ≥1 result |
| 1 | API/runtime error (JSON error on stderr if format is json/ndjson) |
| 2 | Bad flags / validation |
| 3 | No results after filters |

## Request fields (default backend)

Required: `keywords`.

Optional: `description`, `blacklist`, `max_length`, `style`, `random`, `extensions`, `require_domains`, `page`, `num`, `seed`, `category`.

Styles: `default|brandable|twowords|threewords|compound|spelling|nonenglish|dictionary`  
Random: `low|medium|high`  
TLDs: no leading dots; use `co-uk` for `.co.uk`.

## Response shape (CLI JSON)

```json
{
  "query": { "...": "echo of GenerateRequest" },
  "count": 0,
  "results": [
    {
      "name": "string",
      "has_domain": true,
      "available_tlds": ["com"],
      "domains": "com",
      "suggested_fqdns": ["name.com"],
      "description": "string",
      "id": "logo-…",
      "page": -1
    }
  ]
}
```

Raw backend payload fields of interest: `logos[].businessName`, `logos[].hasDomain`, `logos[].domains`, `new_bans`.

## Architecture rules

- Domain types live in `internal/domain` (no I/O).
- HTTP details for Namelix live only in `internal/namelix` (adapter name, not product name).
- CLI flags live only in `internal/cli`.
- Product binary is `cmd/namux` → `namux`.
- Prefer small diffs; keep KISS. No new dependencies unless necessary.
- Tests: unit-test filters/formatters; use `httptest` for the client.

## Quality gates (required before push)

```bash
make hooks-install   # once per clone
make verify          # fmt, vet, test, lint, build
make security-push   # gosec + gitleaks (fail); govulncheck (warn)
# or simply: make pre-push
# before release:
make security-strict # also fails on govulncheck (often needs newer Go)
```

Release codename (TAGtastic `arabian_birds`):

```bash
make release-name    # writes RELEASE_NAME
make build
./namux version
```

Details: [`docs/local-checks.md`](docs/local-checks.md).

## Live smoke test

```bash
go run ./cmd/namux generate "coffee shop" --ext com,io --available --limit 5 --format json --timeout 120s
```

Network is required. Empty backend responses are retried automatically.
