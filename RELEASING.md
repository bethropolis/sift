# Releasing Sift

Sift uses **manual SemVer tags + GoReleaser publishing + git-cliff notes**.
Nothing publishes without a human pushing a tag; there is no auto-versioning.

## Versioning

- Tags are `vMAJOR.MINOR.PATCH` (optional `-prerelease`/`+build`), created as
  annotated tags on commits reachable from `main`.
- The version has a single source of truth: the tag. GoReleaser injects it
  into the binary (`-X .../internal/config.Version={{.Version}}`); there is no
  version file to keep in sync (`web/package.json` and `site/package.json`
  stay `0.0.0` on purpose).
- `MAJOR`: breaking user-visible changes. `MINOR`: new features, backwards
  compatible. `PATCH`: fixes and small changes.
- Prerelease tags (e.g. `v1.2.0-rc.1`) publish as GitHub prereleases
  automatically (GoReleaser `prerelease: auto`).

## Commit conventions

Conventional Commits classify changelog entries. Direct commits to `main`
are the current workflow; squash-merged PRs work too if their titles follow
the same convention (`.github/workflows/validate-pr.yml` enforces it).

```text
feat(cli): add config show
fix(serve,web): close pairing gaps      # comma-separated scopes are fine
feat(cli)!: drop the legacy flag        # ! marks a breaking change
```

Types: `feat`, `fix`, `perf`, `docs`, `refactor`, `test`, `build`, `ci`,
`chore`, `style`, `revert`. Non-conventional subjects are not dropped — they
land in the changelog's **Other** group — but prefer conventional subjects so
notes stay organized. `style:` and `docs(changelog):` commits are skipped by
`cliff.toml` because they are not user-visible changes.

## Tools

| Tool | Local | CI |
| --- | --- | --- |
| git-cliff 2.14.2 | pinned in `mise.toml` (`mise install`) | `taiki-e/install-action` (pinned) |
| GoReleaser | `mise use --global goreleaser` | `goreleaser-action` (SHA-pinned), GoReleaser pinned to `v2.20.5` in the workflow |
| Go / bun | see `mise.toml` | `setup-go` / `setup-bun` (SHA-pinned) |

Versions are pinned in workflows by full commit SHA (commented with the
human-readable tag, e.g. `# actions/checkout v4`).

## Prepare a release

```sh
git checkout main && git pull --ff-only

# 1. Full pre-tag gate: tag format, gofmt, vet, tests, goreleaser check,
#    notes preview, clean-tree check.
just release-check v1.2.3

# 2. Preview / curate the notes that will be published.
just release-notes
git-cliff --unreleased --strip header > /tmp/opencode/release-notes.md  # if you want to edit

# 3. Refresh the cumulative changelog and commit it (skipped by cliff.toml,
#    so this commit never appears in later release notes).
just changelog
git diff -- CHANGELOG.md
git add CHANGELOG.md
git commit -m "docs(changelog): refresh generated changelog"
git push origin main
```

Then stop and review. Publishing is the explicit human step:

```sh
# 4. Tag and publish. This push is the release action.
git tag -a v1.2.3 -m "Release v1.2.3"
git push origin v1.2.3
```

Never move or reuse a published tag. If a release goes wrong, fix forward
with a new patch version.

## What the tag push does automatically

`.github/workflows/release.yml`, in order:

1. Checks out full history; validates the tag format and that its commit is
   reachable from the default branch (`scripts/validate-release-tag.sh`).
2. Sets up Go (latest stable) and bun 1.4.2; installs git-cliff 2.14.2.
3. Runs the frontend hygiene check (`scripts/check-hygiene.sh`).
4. Runs GoReleaser with `--release-notes=RELEASE_NOTES.md`. A before-hook
   (`scripts/generate-release-notes.sh`) generates that file with git-cliff
   (`--current` for the tag, `cliff.toml` groups, install footer appended),
   so GoReleaser publishes the categorized notes as the release body
   directly — its own changelog generation is skipped and
   `release.header`/`footer` are intentionally unset in `.goreleaser.yaml`.

For major releases, curate after publishing: edit the notes with
`gh release edit v1.2.3 --notes-file <file>` (breaking-change callouts,
migration steps). The generated notes are a faithful categorized draft, not
a substitute for human review of breaking changes.

PRs (when used) get one check, `Conventional PR title`
(`validate-pr.yml`); it does not merge, comment, or label anything.

## Artifacts

On the GitHub Release: per-platform archives (`sift_<version>_<os>_<arch>`,
`.zip` on Windows), `checksums.txt`, and source. Install via the one-liner in
the release footer or Homebrew/Scoop/AUR packages.

## Secrets and repository settings (already configured)

| Secret | Used for | If missing |
| --- | --- | --- |
| `GITHUB_TOKEN` | automatic (workflow) | — |
| `HOMEBREW_TAP_GITHUB_TOKEN` | Homebrew cask push | cask skipped |
| `SCOOP_BUCKET_GITHUB_TOKEN` | Scoop manifest push | scoop skipped |
| `AUR_KEY` | AUR package push (SSH) | AUR publish fails |

Remaining manual GitHub settings, if PR-based development is adopted:
protect `main` and require the `Conventional PR title` check; set squash
merging with the PR title as the default squash message. Neither changes this
release flow — direct commits to `main` keep working.

## Troubleshooting

- **`just release-check` fails "dirty tree"** — commit or stash first; the
  gate intentionally tags only committed states.
- **Release workflow fails at "Validate tag"** — tag format or the tag is not
  on `main`. Delete the *unpublished* local/remote tag, fix, retag.
- **GoReleaser fails after creating the release** — do not reuse the tag.
  Delete the draft/failed release if needed, fix on `main`, publish a new
  patch version.
- **Notes look wrong** — preview locally first with
  `git-cliff v1.2.2..v1.2.3 --strip header` for a past range, or
  `just release-notes` for the next one. Check the commit subject against the
  parsers in `cliff.toml`.
- **Homebrew/Scoop missing from a release** — their tokens were unset; the
  cask/manifest publish is skipped by design (see above).
- **Cumulative changelog merges two same-day historical tags** — known
  git-cliff 2.14.2 quirk: `v1.4.0` (lightweight, same-day re-tag) folds into
  `v1.5.0` in full-history output. Per-range generation
  (`git-cliff v1.3.0..v1.4.0`) is correct; no commits are lost, only split
  attribution for that pair.
