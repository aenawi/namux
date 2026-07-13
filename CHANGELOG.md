# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

**Version source of truth:** the root [`VERSION`](./VERSION) file. Git tags are `v` + that value (e.g. `v0.1.0`). Release codenames live in [`RELEASE_NAME`](./RELEASE_NAME) (TAGtastic `arabian_birds`).

## [0.1.0] — 2026-07-13 — scrub-warbler

### Added

- Initial public release of **namux**, an independent Go CLI for brandable business/domain names.
- Default backend adapter for Namelix (`POST /generate`) in `internal/namelix` — not an official Namelix product.
- CLI: `generate`, `styles`, `extensions`, `schema`, `version`.
- Filters: domain availability, TLD filter, limit, unique, contains/exclude, multi-page.
- Output formats: table, json, csv, plain, ndjson.
- Agent-friendly exit codes (0/1/2/3) and `namux schema` contract.
- Build metadata: `VERSION` + `RELEASE_NAME` baked via ldflags.
- Quality gates: `make verify`, `make security-push`, `make security-strict`, `.githooks/pre-push`.
- Release automation: GoReleaser multi-platform binaries.

[0.1.0]: https://github.com/aenawi/namux/releases/tag/v0.1.0
