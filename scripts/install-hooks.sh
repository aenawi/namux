#!/usr/bin/env sh
# Wire git to use repo-local hooks (.githooks/).
# Safe to re-run. Does not use Node/husky — pure Go project.

set -e
REPO_ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
cd "$REPO_ROOT"

git config core.hooksPath .githooks
chmod +x .githooks/pre-push 2>/dev/null || true

echo "✓ git core.hooksPath → .githooks"
echo "  pre-push will run: make pre-push (verify + security-strict)"
echo "  current: $(git config --get core.hooksPath)"
