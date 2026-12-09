#!/bin/sh
# Generate RELEASE_NOTES.md for the GoReleaser release body.
#
# Wired as a GoReleaser before-hook (see .goreleaser.yaml); the release
# workflow passes the result via `goreleaser release --release-notes=...`,
# so GoReleaser publishes these notes directly — no post-publish edit.
#
# Tag resolution:
#   $GITHUB_REF_NAME (CI tag push) > exact tag at HEAD > unreleased commits.
set -eu

cd "$(dirname "$0")/.."

if ! command -v git-cliff >/dev/null 2>&1; then
	echo "git-cliff is required to generate release notes. Install the pinned version with: mise install" >&2
	exit 1
fi

tag=${GITHUB_REF_NAME:-}
case "$tag" in
v*) ;;
*)
	tag=$(git describe --tags --exact-match 2>/dev/null || true)
	;;
esac

if [ -n "$tag" ]; then
	git-cliff --current --tag "$tag" --strip header > RELEASE_NOTES.md
else
	git-cliff --unreleased --strip header > RELEASE_NOTES.md
fi
# shellcheck disable=SC2016 # backticks are literal markdown, not a command
printf '\nInstall with `curl -fsSL https://bethropolis.github.io/sift/install.sh | sh`.\n' >> RELEASE_NOTES.md

test -s RELEASE_NOTES.md
