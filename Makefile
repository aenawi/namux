# namux — development & release Makefile
# Release codenames via TAGtastic (https://github.com/aenawi/tagtastic), theme: arabian_birds.

SHELL := /bin/bash

BINARY      := namux
MODULE      := github.com/aenawi/namux
VERSION     := $(shell cat VERSION 2>/dev/null || echo dev)
COMMIT      := $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
BUILD_DATE  := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
CODENAME    := $(shell cat RELEASE_NAME 2>/dev/null || echo dev)
# Pin gosec so local and CI use the same rule set (avoid @latest drift).
GOSEC_VERSION ?= v2.22.10

LDFLAGS := -s -w \
	-X $(MODULE)/internal/cli.Version=$(VERSION) \
	-X $(MODULE)/internal/cli.Commit=$(COMMIT) \
	-X $(MODULE)/internal/cli.BuildDate=$(BUILD_DATE) \
	-X $(MODULE)/internal/cli.Codename=$(CODENAME)

.PHONY: help build test lint fmt fmt-check vet clean \
	verify pre-push security security-push security-strict \
	codename release-name check-version release release-snapshot \
	hooks-install tools version

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

#
# Build / test / lint
#

build: ## Build binary with VERSION + RELEASE_NAME (tagtastic codename)
	@echo "building $(BINARY) version=$(VERSION) codename=$(CODENAME)"
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) ./cmd/namux

test: ## Run unit tests with race detector
	go test -race -count=1 ./...

vet: ## go vet
	go vet ./...

fmt: ## Format sources
	gofmt -s -w .
	@command -v goimports >/dev/null 2>&1 && goimports -w -local $(MODULE) . || true

fmt-check: ## Fail if gofmt would change files
	@test -z "$$(gofmt -l . | tee /dev/stderr)" || { echo "✗ gofmt needed — run: make fmt"; exit 1; }

lint: ## golangci-lint (includes gosec)
	@command -v golangci-lint >/dev/null 2>&1 || { \
		echo "golangci-lint not installed."; \
		echo "  brew install golangci-lint  OR  go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
		exit 1; \
	}
	golangci-lint run ./...

clean: ## Remove build artifacts
	rm -f $(BINARY) coverage.out

version: ## Print version metadata that would be baked into the binary
	@echo "VERSION=$(VERSION)"
	@echo "CODENAME=$(CODENAME)"
	@echo "COMMIT=$(COMMIT)"
	@echo "BUILD_DATE=$(BUILD_DATE)"

#
# Release codename (TAGtastic · arabian_birds)
#

codename: ## Generate a one-off arabian_birds codename (stdout only)
	@command -v tagtastic >/dev/null 2>&1 || { \
		echo "tagtastic not installed. Run: go install github.com/aenawi/tagtastic/cmd/tagtastic@latest"; \
		exit 1; \
	}
	@tagtastic generate --theme arabian_birds --format json

release-name: ## Write RELEASE_NAME from tagtastic arabian_birds (slug form)
	@command -v tagtastic >/dev/null 2>&1 || { \
		echo "tagtastic not installed. Run: go install github.com/aenawi/tagtastic/cmd/tagtastic@latest"; \
		exit 1; \
	}
	@slug=$$(tagtastic generate --theme arabian_birds --format shell --quiet | sed -n 's/^RELEASE_CODENAME=//p'); \
	if [ -z "$$slug" ]; then echo "✗ tagtastic produced empty codename"; exit 1; fi; \
	printf '%s\n' "$$slug" > RELEASE_NAME; \
	echo "✓ RELEASE_NAME=$$slug (theme=arabian_birds)"; \
	echo "  rebuild with: make build"

#
# Quality gates (verify / security / pre-push)
#

check-version: ## Assert VERSION is single source of truth (no hardcoded SemVer in Go)
	@sh scripts/check-version.sh

verify: check-version fmt-check vet test lint build ## Full pre-PR check: version, format, vet, test, lint, build
	@sh scripts/check-version.sh --binary
	@echo ""
	@echo "✓ verify: all checks passed (version=$(VERSION) codename=$(CODENAME))"

security: ## Security scan (gosec + govulncheck + gitleaks) — report only
	@echo "=== security: gosec (Go SAST) ==="
	@command -v gosec >/dev/null 2>&1 || { echo "gosec missing. Run: make tools"; exit 1; }
	@# G404: non-crypto PRNG for Namelix UI seeds. G704: fixed baseURL host, not user-controlled SSRF.
	@gosec -quiet -exclude=G404,G704 -exclude-generated -fmt=text ./... || echo "  (gosec found issues — see above)"
	@echo ""
	@echo "=== security: govulncheck (Go CVEs) ==="
	@command -v govulncheck >/dev/null 2>&1 || { echo "govulncheck missing. Run: make tools"; exit 1; }
	@govulncheck ./... || echo "  (govulncheck found vulnerabilities — see above)"
	@echo ""
	@echo "=== security: gitleaks (secrets) ==="
	@command -v gitleaks >/dev/null 2>&1 || { echo "gitleaks missing. Run: brew install gitleaks"; exit 1; }
	@gitleaks detect --no-banner --redact --exit-code 0 --config .gitleaks.toml --source . 2>&1 | tail -30 || true
	@echo ""
	@echo "✓ security: scans complete (review findings; this target does not fail)"

security-push: ## Push gate: gosec + gitleaks hard-fail; govulncheck reported (strict with GOVULNCHECK_STRICT=1)
	@echo "=== security-push: gosec ==="
	@command -v gosec >/dev/null 2>&1 || { echo "gosec missing. Run: make tools"; exit 1; }
	@# G404: non-crypto PRNG for Namelix UI seeds. G704: fixed baseURL host, not user-controlled SSRF.
	gosec -quiet -exclude=G404,G704 -exclude-generated -fmt=text ./...
	@echo "=== security-push: gitleaks ==="
	@command -v gitleaks >/dev/null 2>&1 || { echo "gitleaks missing. Run: brew install gitleaks"; exit 1; }
	gitleaks detect --no-banner --redact --config .gitleaks.toml --source .
	@echo "=== security-push: govulncheck ==="
	@command -v govulncheck >/dev/null 2>&1 || { echo "govulncheck missing. Run: make tools"; exit 1; }
	@if [ "$${GOVULNCHECK_STRICT:-0}" = "1" ]; then \
		govulncheck ./...; \
	else \
		govulncheck ./... || { \
			echo ""; \
			echo "⚠ govulncheck reported issues (often fixed by upgrading the Go toolchain)."; \
			echo "  Push is NOT blocked. For release/strict: GOVULNCHECK_STRICT=1 make security-strict"; \
		}; \
	fi
	@echo ""
	@echo "✓ security-push: gosec + gitleaks clean"

security-strict: ## Full security gate (fails on gosec, gitleaks, AND govulncheck) — use before release
	@echo "=== security-strict: gosec ==="
	@command -v gosec >/dev/null 2>&1 || { echo "gosec missing. Run: make tools"; exit 1; }
	@# G404: non-crypto PRNG for Namelix UI seeds. G704: fixed baseURL host, not user-controlled SSRF.
	gosec -quiet -exclude=G404,G704 -exclude-generated -fmt=text ./...
	@echo "=== security-strict: govulncheck ==="
	@command -v govulncheck >/dev/null 2>&1 || { echo "govulncheck missing. Run: make tools"; exit 1; }
	govulncheck ./...
	@echo "=== security-strict: gitleaks ==="
	@command -v gitleaks >/dev/null 2>&1 || { echo "gitleaks missing. Run: brew install gitleaks"; exit 1; }
	gitleaks detect --no-banner --redact --config .gitleaks.toml --source .
	@echo ""
	@echo "✓ security-strict: clean"

pre-push: verify security-push ## What the git pre-push hook runs (blocks dirty pushes)
	@echo ""
	@echo "✓ pre-push gate: verify + security-push OK"

#
# Tooling bootstrap
#

tools: ## Install Go security/lint tools (gosec, govulncheck, golangci-lint)
	go install github.com/securego/gosec/v2/cmd/gosec@$(GOSEC_VERSION)
	go install golang.org/x/vuln/cmd/govulncheck@latest
	@command -v golangci-lint >/dev/null 2>&1 || go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@command -v tagtastic >/dev/null 2>&1 || go install github.com/aenawi/tagtastic/cmd/tagtastic@latest
	@echo "Also install gitleaks if missing: brew install gitleaks"
	@echo "✓ tools installed (ensure \$$GOPATH/bin is on PATH)"

hooks-install: ## Enable repo .githooks (pre-push → make pre-push)
	@sh scripts/install-hooks.sh

install: build ## Install namux into GOPATH/bin
	go install -ldflags "$(LDFLAGS)" ./cmd/namux

#
# Release (VERSION file is the only SemVer source of truth)
#

release-snapshot: ## Local multi-platform snapshot via goreleaser (no publish)
	@chmod +x scripts/release.sh scripts/check-version.sh
	RELEASE_CODENAME=$(CODENAME) bash scripts/release.sh --snapshot

release: ## Tag v$$(cat VERSION), push, and publish GitHub release binaries (goreleaser)
	@chmod +x scripts/release.sh scripts/check-version.sh
	@echo "Releasing v$(VERSION) ($(CODENAME)) from VERSION file…"
	bash scripts/release.sh
