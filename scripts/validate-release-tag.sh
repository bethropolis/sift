#!/bin/sh
# Validate a release tag before publishing: SemVer shape, the tag exists in
# this checkout, and its commit is reachable from the default branch.
# Used by the release workflow; also safe to run locally.
#
# Usage: scripts/validate-release-tag.sh <tag> [default-branch]
set -eu

tag=${1:?usage: validate-release-tag.sh <tag> [default-branch]}
default_branch=${2:-main}

if ! printf '%s' "$tag" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$'; then
	echo "::error::Invalid release tag '$tag'. Expected vMAJOR.MINOR.PATCH (optionally with -prerelease or +build metadata)."
	exit 1
fi

if ! git show-ref --verify --quiet "refs/tags/$tag"; then
	echo "::error::Tag '$tag' is not present in this checkout."
	exit 1
fi

remote_branch="refs/remotes/origin/$default_branch"
if ! git show-ref --verify --quiet "$remote_branch"; then
	echo "::error::Could not find origin/$default_branch. Fetch with full history (git fetch origin)."
	exit 1
fi

tag_commit=$(git rev-parse "${tag}^{commit}")
if ! git merge-base --is-ancestor "$tag_commit" "$remote_branch"; then
	echo "::error::Tag '$tag' does not point to a commit reachable from origin/$default_branch."
	exit 1
fi

echo "Validated $tag at $tag_commit (reachable from origin/$default_branch)."
