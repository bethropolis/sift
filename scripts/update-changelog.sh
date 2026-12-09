#!/bin/sh
# Regenerate CHANGELOG.md from Git tags with git-cliff (cliff.toml).
# Commit the result as: docs(changelog): refresh generated changelog
# (that subject is skipped by cliff.toml, so it never appears in notes).
set -eu

cd "$(dirname "$0")/.."

if ! command -v git-cliff >/dev/null 2>&1; then
	echo "git-cliff is required. Install the pinned version with: mise install" >&2
	exit 1
fi

git-cliff --output CHANGELOG.md
echo "Updated CHANGELOG.md from the repository's Git tags."
echo "Review with: git diff -- CHANGELOG.md"
