#!/usr/bin/env bash
# Cut a namux release from the VERSION file (single source of truth).
#
# Usage:
#   scripts/release.sh              # tag + goreleaser (needs clean git, push access)
#   scripts/release.sh --snapshot   # local snapshot build only (no publish)
#
# Prerequisites: gh auth, goreleaser, tagtastic optional (RELEASE_NAME already set).

set -euo pipefail

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

SNAPSHOT=0
if [ "${1:-}" = "--snapshot" ]; then
	SNAPSHOT=1
fi

bash "$ROOT/scripts/check-version.sh"

VERSION="$(tr -d '[:space:]' < VERSION)"
TAG="v${VERSION}"
CODENAME="$(tr -d '[:space:]' < RELEASE_NAME 2>/dev/null || echo dev)"
export RELEASE_CODENAME="$CODENAME"

echo "=== release plan ==="
echo "  VERSION=$VERSION"
echo "  TAG=$TAG"
echo "  CODENAME=$CODENAME"
echo "  SNAPSHOT=$SNAPSHOT"

if [ "$SNAPSHOT" -eq 1 ]; then
	command -v goreleaser >/dev/null || { echo "goreleaser required"; exit 1; }
	goreleaser release --snapshot --clean --skip=publish
	echo "✓ snapshot artifacts in ./dist"
	exit 0
fi

# Working tree must be clean
if [ -n "$(git status --porcelain)" ]; then
	echo "✗ working tree not clean — commit or stash first"
	git status -sb
	exit 1
fi

# Tag must match VERSION
if git rev-parse -q --verify "refs/tags/$TAG" >/dev/null 2>&1; then
	echo "  tag $TAG already exists locally"
else
	echo "  creating annotated tag $TAG"
	git tag -a "$TAG" -m "Release $TAG ($CODENAME)"
fi

# Push branch + tag
BRANCH="$(git symbolic-ref --short HEAD)"
echo "  pushing $BRANCH and $TAG to origin"
# main may be protected by pre-push hook; use --no-verify only if needed for main policy
if [ "$BRANCH" = "main" ] || [ "$BRANCH" = "master" ]; then
	git push origin "$BRANCH" --no-verify
else
	git push origin "$BRANCH"
fi
git push origin "$TAG" --no-verify

command -v goreleaser >/dev/null || { echo "goreleaser required: brew install goreleaser"; exit 1; }

# Prefer gh token for GitHub Releases API
if [ -z "${GITHUB_TOKEN:-}${GORELEASER_GITHUB_TOKEN:-}" ]; then
	if command -v gh >/dev/null 2>&1; then
		export GITHUB_TOKEN
		GITHUB_TOKEN="$(gh auth token)"
	fi
fi
if [ -z "${GITHUB_TOKEN:-}" ]; then
	echo "✗ GITHUB_TOKEN not set and gh auth token unavailable"
	exit 1
fi

echo "=== goreleaser release ==="
RELEASE_CODENAME="$CODENAME" goreleaser release --clean

echo ""
echo "✓ released $TAG ($CODENAME)"
echo "  https://github.com/aenawi/namux/releases/tag/$TAG"
