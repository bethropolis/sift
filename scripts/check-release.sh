#!/bin/sh
# Pre-tag release gate: everything that must be true before creating and
# pushing a release tag. Publishing itself stays a manual action
# (see RELEASING.md); this script only validates.
#
# Usage: scripts/check-release.sh v1.2.3
set -eu

cd "$(dirname "$0")/.."

tag=${1:?usage: check-release.sh <tag>}

step() { printf '\n== %s ==\n' "$1"; }

step "tag format"
if ! printf '%s' "$tag" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$'; then
	echo "Invalid tag '$tag'. Expected vMAJOR.MINOR.PATCH." >&2
	exit 1
fi
if git show-ref --verify --quiet "refs/tags/$tag"; then
	echo "Tag $tag already exists — published versions are never reused."
	exit 1
fi
case "$(git branch --show-current)" in
main) ;;
*)
	echo "Warning: not on main ($(git branch --show-current)). Release from main." >&2
	;;
esac

step "tools"
command -v git-cliff >/dev/null 2>&1 || { echo "git-cliff missing: mise install (pinned in mise.toml)" >&2; exit 1; }
command -v goreleaser >/dev/null 2>&1 || { echo "goreleaser missing: mise use --global goreleaser" >&2; exit 1; }

step "format + vet"
test -z "$(gofmt -l cmd internal)"
go vet ./...

step "tests"
go test ./... -count=1

step "goreleaser config"
goreleaser check

step "release notes preview (commits since last tag)"
notes=$(git-cliff --unreleased --strip header 2>/dev/null)
printf '%s\n' "$notes" | head -40
printf '%s' "$notes" | grep -q '^- ' || { echo "No unreleased commits — nothing to release." >&2; exit 1; }

step "clean tree"
if ! git diff --quiet || ! git diff --cached --quiet; then
	echo "Working tree is dirty. Commit or stash before tagging." >&2
	exit 1
fi
if [ -n "$(git status --porcelain --untracked-files=normal)" ]; then
	echo "Untracked files present. Commit, remove, or exclude them before tagging:" >&2
	git status --short
	exit 1
fi

printf '\nReady to tag %s. Next (manual):\n' "$tag"
printf '  git tag -a %s -m "Release %s" && git push origin %s\n' "$tag" "$tag" "$tag"
