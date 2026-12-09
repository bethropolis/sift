# Configuration

This page is the guide to `.sift.toml`, the per-repository config file. Flags
configure a single run; profiles and targets make settings reusable and
committable so `sift dump` does the right thing without flags — suitable for CI
and automated dumping. For the full flag list see
[Flag reference](#flag-reference).

## Quick start: `[sift]` defaults

Put repository-wide defaults in `.sift.toml` (project-local, committed) so any
clone can run `sift dump` with no flags:

```toml
[sift]
style = "xml"
budget = 40000
compress_mode = "full"
output = "codebase.md"
smart_filter = true
extensions = ["go", "md", "ts"]
ignore = ["vendor/**", "dist/**"]
prompt = "Review for correctness."
# copy_on_generate = true  # also copy each generated document to the clipboard
# prompt_file = "prompts/review.md"   # file path instead of inline prompt
```

Every field is optional. Anything you omit keeps its built-in default, so start
with only the two or three settings you actually care about.

Flags still win: `sift dump --budget 80000` overrides `budget = 40000`.

### Where the file is looked up

The local file is resolved against the directory you are scanning, not your
current working directory:

- `sift dump` / `sift pick` in a repo → `./.sift.toml`
- `sift dump /path/to/repo` → `/path/to/repo/.sift.toml`

This means CI and tooling that scan a checkout from elsewhere still pick up the
committed config. A relative `--dir` is resolved to an absolute path before the
lookup, so `sift dump .` and `sift dump /abs/path` behave the same.

## Key names

TOML keys are **snake_case** and do not always match the flag spelling:

| TOML key | Flag | Notes |
| --- | --- | --- |
| `compress_mode` | `--mode` | Values: `full`, `signatures`, `outline`, `skip` |
| `extensions` | `--ext` | Comma-separated on the CLI, a TOML array in the file |
| `ignore` | `--ignore` | Globs in the file, comma-separated on the CLI |
| `smart_filter` | `--smart` | Name differs from the flag |
| `smart_max_tokens` | `--smart-max-tokens` | Per-file token ceiling |
| `copy_on_generate` | `--clipboard` | Name differs from the flag |
| `tokenize_model` | `--tokenize-model` | tiktoken names or aliases (`cl100k`, `o200k`, `gpt-4o`, `gpt-5`, `claude`, `gemini`) |
| `fallback_mode` | `--fallback-mode` | Fallback compression mode when budget exceeded (`signatures` or `outline`) |
| `fallback_threshold` | `--fallback-threshold` | Budget threshold fraction before fallback activates (default: `1.0`) |
| `include_graph` | `--include-graph` | Emit a compact directory-level dependency map in the header |
| `collapse_tests` | `--collapse-tests` | Render test files as signatures while non-test files stay full |
| `ui_theme_file` | `--ui-theme-file` | Picker themes only |

### Inverted booleans

Several settings are phrased as "ignore/skip X" in TOML but as "include X" on
the command line, because the flags default to filtering. This is the most
common source of confusion in the file:

| TOML key | Default | Set to `false` to | Flag (mirror image) |
| --- | --- | --- | --- |
| `ignore_hidden` | `true` | **include** hidden files | `--hidden=false` |
| `ignore_git` | `true` | **include** Git-ignored files | `--git=false` |
| `secret_scan` | `true` | disable secret redaction | `--secrets=false` |
| `smart_filter` | `false` | disable the smart filter | `--smart=false` |

So `ignore_hidden = false` means "do not ignore hidden files" — the opposite of
how it reads at a glance.

`ignore_git` / `--git` controls `.gitignore` handling, and the `.git` directory
is always skipped. Note the flag's help text says "Ignore .git directories",
which is misleading — the setting actually turns off `.gitignore` rule matching.

One exception: the interactive picker always walks hidden and Git-ignored files
so you can opt into them with its visibility toggles, regardless of these
settings. They apply to `dump` and `select`.

Token-model aliases are offline approximations: `claude`/`anthropic` map to
`cl100k_base`, and `gpt-4o`/`gpt-5`/`gemini` map to `o200k_base`. Exact
tiktoken names stay canonical. `sift check` rejects unknown values early.

`force_secrets = true` includes detected credentials verbatim instead of
redacting them. Only use this on trusted input.

Project-specific scanner overrides live in `[secrets]`:

```toml
[secrets]
allowlist_paths = ["testdata/**", "**/fixtures/*.json"]
extra_patterns = ["CORP_[A-Z0-9]{6}"]
```

Allowlisted files are emitted untouched; `extra_patterns` add regular
expressions to the generated rules. `sift check` rejects invalid patterns.

### Lists

`extensions` and `ignore` are TOML arrays:

```toml
extensions = ["go", "md", "ts"]
ignore = ["vendor/**", "dist/**", "**/*.min.js"]
```

`ignore` entries are glob patterns matched against repository-relative paths.
`.gitignore` is honored independently; these patterns are additive.

### Keep generated output out of the scan

The document sift writes lands inside the repository by default, so on a second
run it can be picked up and fed back into the next document. Add the output
names to `ignore` (and to `.gitignore`) if that matters to you:

```toml
[sift]
output = "codebase.md"
ignore = ["codebase.md", "docs-context.md"]
```

Or point `output` outside the tree, or use `-` for stdout.

## Profiles

Profiles are named presets you select with `--profile` (or via a target):

```toml
[profiles.review]
style = "markdown"
budget = 60000
compress_mode = "signatures"
prompt = "Review this codebase for correctness and security issues."
extensions = ["go", "md"]

[profiles.claude]
style = "xml"
budget = 60000

[profiles.rust-strict]
extends = ["claude"]           # inherit, then override
extensions = ["rs"]
compress_mode = "signatures"
prompt_file = "prompts/rust-review.md"
output = "rust-context.md"
```

```sh
sift dump . --profile review
sift dump . --profile rust-strict
```

`extends` composes profiles: ancestors are overlaid in order, then the
profile's own fields win. Cycles are an error.

You can make one profile the default so plain `sift dump` uses it:

```toml
default_profile = "claude"
```

A default profile still overrides `[sift]`, because profiles sit later in the
chain. If you set both, the profile's values win.

::: warning Top-level keys must precede the first table header
`default_profile` (and any other bare key) must appear **before** the first
`[table]` header. TOML assigns a bare key to whatever table is currently open,
so this silently does nothing:

```toml
[profiles.review]
prompt = "Review this."

default_profile = "review"   # parsed as profiles.review.default_profile!
```

There is no error — the profile just never activates, and `[sift]` values are
used as if you had not configured a default. Put top-level keys at the top of
the file.

### Ignore inheritance and `override_ignore`

Profiles automatically inherit ignore rules configured in `[sift].ignore`. To opt out and start with a blank slate, set `override_ignore = true`:

```toml
[sift]
ignore = ["**/build/**", "**/.gradle/**"]

[profiles.tests]
# Automatically inherits build and .gradle ignores, plus adds test filters:
ignore = ["**/*_test.go"]

[profiles.raw]
# Starts with a clean slate (does not inherit [sift].ignore):
override_ignore = true
ignore = ["node_modules/**"]
```

## Path-Based Compression Mapping (`[modes]`)

Support glob-based compression rules in `.sift.toml` for deterministic, automated dumps without manual picking:

```toml
[modes]
full = [
  "**/data/**",
  "**/repo/**",
  "**/domain/model/**",
  "docs/**"
]
signatures = [
  "**/ui/**",
  "**/components/**"
]
outline = [
  "**/generated/**"
]
skip = [
  "**/test/**",
  "**/*_test.go"
]
```

- `skip`: Paths matching these globs are skipped.
- `full`: Paths matching these globs are rendered in full fidelity.
- `signatures`: Paths matching these globs are compressed using tree-sitter signatures (stripping function/method bodies while keeping structure and types).
- `outline`: Like `signatures`, but also drops doc comments for denser output.
- `skip`/`full`/`outline`/`signatures` precedence is skip, full, outline, signatures.

## Multiple roots

`dump` accepts several directory paths, and `roots` declares them in config:

```toml
[sift]
roots = ["services/api", "services/worker"]
```

With more than one root, each tree is walked with its own ignore rules and its
paths are namespaced under a unique root label (`api/...`, `worker/...`), so
duplicate basenames stay distinct. A single root keeps unnamespaced paths.

## All targets at once

`[[targets]]` entries can be rendered in one run:

```sh
sift dump --all-targets
```

`--all-targets` rejects `--target`, requires at least one target, and refuses
to run when two targets write the same output path. Targets share one content
cache.

## Git hooks (`[automation]`)

```toml
[automation]
git_hook = "pre-commit"
hook_targets = ["docs", "code"]
```

`sift hook install` resolves the real hooks directory with
`git rev-parse --git-path hooks`, writes a script that runs the listed targets,
and refuses to overwrite an unmanaged hook without `--force`. `sift hook
status` reports installed/foreign/missing, and `sift hook uninstall` removes
only scripts carrying Sift's ownership marker.

## Progressive Fallback Compression (`fallback_mode`)

When dumping a codebase against a token budget, `compress_mode = "full"` ordinarily drops remaining files completely once the budget ceiling is hit. Setting `fallback_mode = "signatures"` automatically converts overflowing and remaining files to tree-sitter signatures:

```toml
[sift]
budget = "200k"
compress_mode = "full"
fallback_mode = "signatures"
fallback_threshold = 1.0   # switch to signatures when 100% of budget is hit (default)
```

To reserve budget headroom for high-priority architecture while ensuring broad repository coverage, tune `fallback_threshold`:

```toml
fallback_threshold = 0.8   # pack full until ~80% of budget, then signatures
```

This guarantees maximum file coverage within the token limit while preserving critical code in full fidelity.

`fallback_mode = "outline"` uses comment-free signatures instead, giving a
denser tier for tight budgets; XML output labels those files `mode="outline"`
and summaries report them separately.

Uncompressible files (for example Markdown or TOML) are kept in full when they
still fit the budget, even if they are the outlier that triggers fallback.

## Human-Readable Token Units

Budget values in CLI flags and configuration files accept human-friendly suffixes (`k`/`K` for thousands, `m`/`M` for millions) as well as visual separators:

```bash
sift dump --budget 200k
sift dump --budget 1.5M
sift dump --budget 120_000
```

In `.sift.toml`:

```toml
[sift]
budget = "200k"
# or budget = "1.5M"
# or budget = 200_000
```

## Custom Configuration Flag (`--config`)

Specify an alternative configuration file anywhere on the filesystem without editing the repository's `.sift.toml`:

```bash
sift dump --config /path/to/custom.toml
sift pick --config ./configs/benchmark.toml
```

## Targets: multiple artifacts from one file

Each `[[targets]]` is one dump artifact. Select one with `--target`:

```toml
[[targets]]
name = "full"
profile = "claude"             # optional; inherits that profile first
output = "codebase.md"

[[targets]]
name = "sig"
profile = "rust-strict"
output = "codebase.sig.xml"
style = "xml"

[[targets]]
name = "docs"
extensions = ["md"]
prompt = "Summarize the architecture for a new teammate."
output = "docs-context.md"
budget = 12000
```

```sh
sift dump --target full        # codebase.md
sift dump --target sig         # codebase.sig.xml
sift dump --target docs        # docs-context.md (md-only, short budget)
```

Target fields (`config`, `style`, `budget`, `compress_mode`, `output`,
`prompt`/`prompt_file`, `extensions`, `ignore`, `scoring`) override the resolved
profile and `[sift]` defaults. Flags override everything.

Targets are the cleanest way to keep several committed artifacts in one repo —
one `--target` per artifact, each writing its own file.

### Target configs for modules

A target can point at another config file, so a monorepo can keep a standalone
`.sift.toml` beside each module while the root config emits every module's
artifact:

```toml
[[targets]]
name = "api"
config = "services/api/.sift.toml"
output = "api-context.txt"
style = "plain"

[[targets]]
name = "web"
config = "services/web/.sift.toml"
output = "web-context.md"
```

```sh
sift dump --all-targets
sift dump --target api
```

The referenced file is a full Sift config. Its `[sift]`, `[profiles]`,
`[prompts]`, `[modes]`, `[scoring]`, and `[history]` act as a more specific
layer than the project config; the target's own fields override it. The target
`profile` may name a profile defined in either file.

Rules for paths:

- `config` is resolved relative to the config file that declares the target.
- Relative paths inside the referenced config (`roots`, `prompt_file`,
  `ui_theme_file`, `output`, and `[prompts.*].file`) resolve relative to the
  referenced file's directory.
- A target's own `output` resolves relative to the project root, so module
  artifacts land at the root even when the module config lives in a subdirectory.
  If the target omits `output`, the referenced config's output is used relative
  to its own directory.
- If neither the referenced config nor the selected profile declares `roots`,
  the target scans the referenced file's directory. Outer `roots` and `output`
  are not inherited by the module target.
- `[[targets]]` inside the referenced config are ignored; only the target entry
  in the declaring config defines the artifact.

`--all-targets` still rejects duplicate output paths. `sift check` validates
that each target's `config` exists, parses, and stays inside the project.

## Prompts

Inline `prompt` or file-backed `prompt_file` on `[sift]`, any profile, or any
target:

```toml
[profiles.review]
prompt_file = "prompts/review.md"

[[targets]]
name = "api"
prompt_file = "prompts/api.md"
```

A `[prompts.NAME]` library is also parsed:

```toml
[prompts.review]
text = "Review for correctness and security."

[prompts.docs]
file = "prompts/docs.md"
```

Select a named entry with `prompt_ref = "review"` on `[sift]`, a profile, or a
target, or with `--prompt-ref review`. Within one layer only one of `prompt`,
`prompt_file`, and `prompt_ref` may be set; a later layer (profile, then target,
then an explicit flag) replaces the earlier choice. An explicit `--prompt`
always wins. A `[prompts.*]` entry with both `text` and `file` set is an error.

## Automation hints

Declarative hints for `watch` / hooks (opt-in; nothing runs from TOML alone):

```toml
[automation]
watch_interval = "500ms"
git_hook = "post-commit"       # `sift hook install` reads this
hook_targets = ["full", "sig"]
```

## Dump history (`[history]`)

History is enabled by default and records successful `dump`, `pick`, `select`,
`diff`, `delta` and `clone` renders (including temporary `clone` checkouts),
plus `sift serve` packs and diffs. The history log is user data; archived
dumps are regenerable cache. `watch` never writes history; MCP pack tools
record like serve packs (temp dump under `sift/web/`, returned text unchanged).
Paired
(read-only) serve sessions and unredacted serve renders are never recorded.

```toml
[history]
enabled = true
keep = 20
```

| Key | Default | Meaning |
| --- | --- | --- |
| `enabled` | `true` | Record successful renders. Set `false` to opt out. |
| `keep` | `20` | Entries retained after each record; older archives are pruned. |

Use `--no-history` on a single run to skip recording. Read or clear it with
`sift history`, `sift history --json`,
`sift history --limit N`, `sift history --path`, and `sift history clear [-y]`.
`--here` limits the list to the current project. Archived documents can be
replayed with `sift history show [id]`, re-copied with `sift history copy [id]`,
and compared with `sift history diff [id1] [id2]` (`--stat` for the summary
only). IDs accept unique prefixes; omitting them selects the newest entry.

Paths follow XDG on Linux (`os.UserConfigDir()` / `os.UserCacheDir()` on
macOS and Windows):

- `${XDG_DATA_HOME:-~/.local/share}/sift/history.jsonl` (mode `0600`)
- `${XDG_CACHE_HOME:-~/.cache}/sift/dumps/<name>-<YYYYMMDD-HHMMSS>.<ext>`
  (mode `0600`)

`sift serve` pack/diff renders are also written as files under
`<temp-dir>/sift/web/<project>-…/codebase.<ext>` (OS temp dir: `$TMPDIR` on
Unix, `%TEMP%` on Windows); temporary clones live under
`<temp-dir>/sift/clone/…/`. The OS temp cleaner reclaims them; the history
archive above is the durable copy.

`history --json` records both locations for each render: `file` is the cached
archive, and `output` is the absolute path of the original dump file. `output`
is omitted for stdout and clipboard-only renders. Older entries without
`output` remain readable.

Archive errors are reported to stderr but never fail or alter a successful
render.

## Precedence

```
Built-in defaults (Config.New())
  → global ~/.config/sift/config.toml
  → local .sift.toml [sift] defaults
  → selected target's config [sift] (if set)
  → default_profile (if set)
  → selected profile (+ extends expansion)
  → selected target overrides
  → explicit --flags (pflag.Changed guard)
```

Local `.sift.toml` overlays global; `sift dump /path` resolves
`.sift.toml` relative to the scanned root, not just `cwd`. Within a layer only
the fields you actually set are applied, so a local file can override a single
global key without restating the rest.

## Legacy

Bare `[profiles.NAME]` without `[sift]`/`[[targets]]` continues to work, and so
does `default_profile` in either config file.

`extensions` and `ignore` as TOML arrays (e.g. `extensions = ["go", "md"]`)
are canonical; comma strings are a CLI concern (`--ext go,md`), not TOML.

## What applies to which command

`.sift.toml` is read by every subcommand, but not every key means the same thing
everywhere. The differences are by design:

| Key | `dump` | `select` | `pick` (TUI) |
| --- | --- | --- | --- |
| `extensions` | yes | yes | yes (filters the walk) |
| `ignore` | yes | yes | yes (filters the walk) |
| `ignore_git`, `ignore_hidden` | yes | yes | **no** — always walked |
| `budget` | yes | yes | yes (shown in the footer) |
| `prompt` | yes | yes | yes (prompt bar) |
| `style`, `scoring` | yes | n/a | yes (preview styling) |
| `window_title` | n/a | n/a | yes |
| `compress_mode` | **yes** | **no** | per-file, interactive |
| `skip_roles` | **no** | yes | yes (smart-select) |

Two entries deserve explanation:

- **`compress_mode` only affects `dump`.** `sift select` derives a mode per file
  from the relevance ranker (git recency, churn, centrality, role, and
  compression yield). Forcing it uniform would defeat the command, so your
  `[sift] compress_mode` is deliberately ignored there. Tune `[scoring]`
  instead.
- **`skip_roles` only affects `select` and the picker.** `dump` has no role
  classifier, so to skip tests in a dump you need `ignore` globs such as
  `"*_test.go"`. Conversely, `select` and the picker already skip
  test/fixture/mock roles automatically unless the task prompt is about tests.

`smart_filter` is forced on for `select` and `pick` regardless of the setting,
since those workflows would otherwise surface generated and lock files.

`ignore_git` and `ignore_hidden` are the reverse exception: the picker always
walks hidden and Git-ignored files so its visibility toggles have something to
toggle, so those two keys only affect `dump` and `select`.

## Tuning selection (`[scoring]`)

Any `[sift]`, profile, or target may carry a `scoring` table. Unset keys keep
built-in defaults; `retention` overrides per-role retention under budget
(config priority over language default):

```toml
[profiles.min]
scoring = { retention = { docs = 0.0 } }        # don't guarantee docs under budget

[profiles.lean]
[profiles.lean.scoring]
recency_weight = 0.40
churn_weight   = 0.20
centrality_weight = 0.20
role_weight    = 1.0
full_band      = 0.55
skip_band      = 0.20
base_min       = 0.01
base_max       = 1.0
relevance_weight = 0.20
preference_bonus = 0.05
signature_bonus  = 0.05
skip_multiplier  = 0.35
sig_quality_min  = 0.35
sig_quality_max  = 0.85
test_task_boost  = 0.20
area_diminishing = 0.65
area_budget_share = 0.35
area_roots       = { "internal/ui" = "frontend", "pkg/api" = "public-api" }
skip_roles       = ["test", "fixture", "mock", "generated", "vendor"]
retention        = { entrypoint = 0.30, docs = 0.22, config = 0.18, api = 0.12 }
```

Top-level `[scoring]` is also honored. The default `skip_roles` are tests,
fixtures, mocks, generated files, and vendored code. With the default policy,
test files become eligible and receive `test_task_boost` when the task prompt
mentions tests, bugs, regressions, coverage, or fixing an issue. An explicit
`skip_roles` list replaces the defaults and always takes precedence.
Automatic selection first reserves strong prompt matches and an affordable
representative from each architectural area, then enforces a soft per-area
budget ceiling and applies diminishing utility to later files in the same
area. Role-based retention is limited to two reserved files per area, while
recent implementation files get at most one reservation per area.

Areas default to the first two path components (`internal/app`, `cmd/sift`);
root files and files directly under a top-level directory share their
respective areas. `area_diminishing` controls the multiplier for the second
file and repeated later files (default `0.65`, with a floor of `0.20`).
`area_budget_share` sets the per-area budget ceiling (default `0.35`; the
effective share is raised when there are few areas). `area_roots` maps
directory prefixes to custom area names; the longest matching prefix wins.

## Settings reference

### Output

| Flag | Default | TOML key | Purpose |
| --- | --- | --- | --- |
| `--output` | `codebase.md` | `output` | Output file; `-` writes to stdout |
| `--style` | `markdown` | `style` | `plain`, `markdown`, `json`, or `xml` |
| `--mode` | `full` | `compress_mode` | `full` content, `signatures`, or comment-free `outline` |
| `--clipboard` | off | — | Copy the rendered output to the system clipboard |
| `--copy-on-generate` | off | `copy_on_generate` | Also copy generated documents while writing them to the output file |
| `--target` | — | — | Target from `.sift.toml` (`--target NAME`) |
| `--profile` | — | — | Profile from config (`--profile NAME`) |

### Context and tokens

| Flag | Default | Purpose |
| --- | --- | --- |
| `--budget` | `0` | Maximum output tokens; `0` is unlimited |
| `--tokenize-model` | `cl100k_base` | BPE encoding used for counting |
| `--prompt`, `-p` | — | Task directive prepended to the output |

### Filtering

| Flag | Default | TOML key | Purpose |
| --- | --- | --- | --- |
| `--ext` | — | `extensions` | Only include these extensions (comma-separated) |
| `--ignore` | — | `ignore` | Extra gitignore-style patterns (comma-separated) |
| `--max-size` | `0` | — | Max file size in MB; `0` is unlimited |
| `--hidden` | `true` | `ignore_hidden` | Ignore hidden files; set `false` to include them |
| `--git` | `true` | `ignore_git` | Honor `.gitignore`; set `false` to include ignored files (`.git` is always skipped) |
| `--binary` | off | — | Include binary files (skipped by default) |
| `--smart` | off | `smart_filter` | Skip generated/lock/minified/oversized files |
| `--smart-max-tokens` | `15000` | `smart_max_tokens` | Per-file token ceiling for the smart filter |

### Safety

| Flag | Default | TOML key | Purpose |
| --- | --- | --- | --- |
| `--secrets` | `true` | `secret_scan` | Scan and redact detected credentials |
| `--force-secrets` | off | `force_secrets` | Include secrets instead of redacting |

### Terminal display

| Flag | Default | Purpose |
| --- | --- | --- |
| `--highlight` | `true` | Terminal syntax highlighting |
| `--theme` | `auto` | Highlight palette: `auto`, `none`, `dark`, `light` |
| `--ui-theme-file` | — | TOML file containing custom interactive picker themes |
| `--no-color` | off | Disable color output |
| `--window-title` | — | Set the picker's terminal title |
| `--no-window-title` | off | Disable terminal title updates |
| `--no-nerd-fonts` | off | Plain ASCII glyphs in the picker |

### Scan behavior

| Flag | Default | Purpose |
| --- | --- | --- |
| `--dir` | `.` | The root directory to scan |
| `--concurrent` | `true` | Concurrent file processing |
| `--workers` | CPU count | Number of concurrent workers |
| `--timeout` | — | Maximum execution time (e.g. `30s`, `5m`) |
| `--show-skipped` | off | List excluded files and reasons |
| `--progress` | off | Show progress information |

### Diagnostics

| Flag | Default | Purpose |
| --- | --- | --- |
| `--verbose` | off | Debug-level logging |
| `--quiet` | off | Only warn/error logging |
| `--log-level` | — | Set the logging level explicitly |

## Interactive theme vs. syntax theme

Two related but separate settings:

- `--theme` controls **terminal syntax highlighting** of rendered output
  (`auto`, `none`, `dark`, `light`). Color output automatically degrades for
  truecolor, ANSI256, ANSI16, and no-color terminals.
- The picker's **interactive color palette** (chosen with `t` in the TUI) is
  stored separately under the user's application configuration directory and
  reloaded on the next picker session. Inside the picker, the active palette
  also drives preview syntax highlighting; `--theme` still governs
  non-interactive output. The built-in `Terminal (Emulator)` palette uses the
  terminal's configured ANSI colors rather than fixed RGB values.

### Custom picker themes

Pass a TOML file with `--ui-theme-file` (or set `ui_theme_file` in `.sift.toml`):

```toml
[[theme]]
id = "midnight"
name = "Midnight"
extends = "catppuccin-mocha"
border = "#112233"
title = "#abcdef"

[[theme]]
id = "midnight-soft"
name = "Midnight Soft"
extends = "midnight"
selected = "#89b4fa"
```

Each theme requires a stable `id` and display `name`. Themes may inherit from a
built-in theme or an earlier definition in the same file. The file is loaded only
by the interactive picker; it does not change the `--theme` setting used by
non-interactive output. Theme IDs are persisted across sessions, while older
saved display names remain supported.

## Where state lives

Per-project dump state (used by `delta`) and interactive preferences are kept
outside the scanned repository — by default under the application
configuration directory (e.g. `~/.config/sift/`). Nothing is written into your
project, so the context document and repo stay clean.

Opt-in dump history uses the XDG data and cache directories instead: the log
is `${XDG_DATA_HOME:-~/.local/share}/sift/history.jsonl` and archived dumps are
under `${XDG_CACHE_HOME:-~/.cache}/sift/dumps/`. Only `sift history clear`
removes those files; pruning deletes only archives referenced by the dropped
history entries and only after resolving them inside the dumps directory.
