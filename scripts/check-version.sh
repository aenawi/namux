#!/usr/bin/env sh
# Assert VERSION is the single source of truth for release identity.
#
# Checks:
#   1. VERSION file exists and is valid SemVer (no leading v)
#   2. Optional: git tag v$VERSION exists and matches
#   3. Optional: running binary (./namux) reports the same version
#   4. No hardcoded product SemVer in Go sources (only "dev" fallback)

set -eu

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

VERSION_FILE="$ROOT/VERSION"
if [ ! -f "$VERSION_FILE" ]; then
	echo "✗ VERSION file missing (single source of truth)"
	exit 1
fi

VERSION="$(tr -d '[:space:]' < "$VERSION_FILE")"
if [ -z "$VERSION" ]; then
	echo "✗ VERSION file is empty"
	exit 1
fi

case "$VERSION" in
v*|V*)
	echo "✗ VERSION must not include a leading 'v' (got $VERSION). Tags use v\$(cat VERSION)."
	exit 1
	;;
esac

# SemVer-ish: MAJOR.MINOR.PATCH with optional -prerelease
if ! printf '%s' "$VERSION" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+([.-][0-9A-Za-z.-]+)?$'; then
	echo "✗ VERSION '$VERSION' is not valid SemVer (expected X.Y.Z or X.Y.Z-prerelease)"
	exit 1
fi

CODENAME="dev"
if [ -f "$ROOT/RELEASE_NAME" ]; then
	CODENAME="$(tr -d '[:space:]' < "$ROOT/RELEASE_NAME")"
fi

echo "VERSION=$VERSION"
echo "RELEASE_NAME=$CODENAME"
echo "TAG=v$VERSION"

# Fail if Go sources hardcode a product SemVer (must stay "dev" + ldflags).
# Allow VERSION file itself and docs/examples.
if command -v rg >/dev/null 2>&1; then
	hits="$(rg -n --glob '*.go' -e 'Version\s*=\s*"[0-9]+\.[0-9]+\.[0-9]+' . || true)"
	if [ -n "$hits" ]; then
		echo "✗ Hardcoded product SemVer found in Go sources (must use ldflags + VERSION file):"
		echo "$hits"
		exit 1
	fi
fi

# Optional: --tag  → require local tag v$VERSION
if [ "${1:-}" = "--tag" ] || [ "${1:-}" = "--release" ]; then
	want="v$VERSION"
	if ! git rev-parse -q --verify "refs/tags/$want" >/dev/null 2>&1; then
		echo "✗ git tag $want does not exist (create it from VERSION)"
		exit 1
	fi
	echo "✓ git tag $want present"
fi

# Optional: --binary → ./namux version must start with VERSION
if [ "${1:-}" = "--binary" ] || [ "${2:-}" = "--binary" ]; then
	if [ ! -x "$ROOT/namux" ]; then
		echo "✗ ./namux missing — run make build first"
		exit 1
	fi
	out="$("$ROOT/namux" version 2>/dev/null || true)"
	case "$out" in
	"$VERSION"*)
		echo "✓ binary reports: $out"
		;;
	*)
		echo "✗ binary version mismatch"
		echo "  expected prefix: $VERSION"
		echo "  got:             $out"
		exit 1
		;;
	esac
fi

echo "✓ VERSION is single source of truth"
