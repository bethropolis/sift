# Changelog

All notable changes to Sift are documented here, newest first.
GitHub Releases are the canonical per-release announcements; this file is
generated from the same tags and commits with git-cliff.

<!-- Generated with: git-cliff --output CHANGELOG.md -->

## Unreleased

### Features

- **history:** Record by default and persist serve/MCP dumps in temp dirs (`40acd96`)

### Build and CI

- **release:** Validate tags and generate categorized notes with git-cliff (`9472269`)

## 1.10.0 - 2026-12-03

### Features

- **history:** Record original dump path in JSON (`5c2545c`)

- **history:** Add archive replay, copy and diff commands (`ebfa7a2`)

- **render:** Add outline fallback, chunking, focus and scanner overrides (`01a41c6`)

- **cli:** Add config show, plan, diff ranges and clone isolation (`1f81475`)

### Security

- **security:** Bump vite and confine repo path reads (`71bed87`)

### Bug Fixes

- **fsx:** Read absolute files through their containing root (`7e554e3`)

- **config:** Preserve outline modes and harden validation (`9c77855`)

### Maintenance

- Remove ruby (`5d5f1aa`)

## 1.9.0 - 2026-11-22

### Features

- **cache:** Budget the emitted document and share signature work (`0ca4ba3`)

- **context:** Focus follow seeds, rank by symbols, and add diff and graph headers (`a62e7f3`)

- **compress:** Outline mode, structure summaries, and smarter import resolution (`e053b3b`)

- **mcp:** Honor client roots, jail tool paths, and pack explicit files (`e166629`)

- **cli:** Add stats and init commands and tokenizer aliases (`832c0de`)

- **modes:** Export interactive selections as \[modes\] TOML (`d8c88dd`)

- **batch:** Render all targets, multiple roots, and manage Git hooks (`52feb42`)

- **ui:** Show Git badges, token heat, and saved selection presets (`a56d02e`)

- **web:** Move workspace actions right and replace prompts with dialogs (`ab8cf7d`)

- **serve:** Add read-only mobile pairing sessions (`356f66b`)

- **serve:** Gzip API responses and add the diff endpoint (`a2b2aac`)

- **web:** Add mobile pairing, PWA install assets, and WIP diff sharing (`f1767cc`)

- **serve:** Default --pair roots to the working directory (`8365b3e`)

- **history:** Record opt-in local render history (`5c95286`)

- **config:** Load per-target module configs (`d9e7077`)

### Bug Fixes

- **graph:** Include leaf package directories in the architecture header (`9914434`)

- **config:** Keep full files when exporting modes (`c8304af`)

- **hook:** Quote targets safely and bind --config (`a2f846a`)

- **watch,config:** Resolve targets before profiles and keep local modes (`9076eca`)

- **diff:** Redact patches, fence markdown, and scope subdirectory diffs (`cb6d4f2`)

- **batch:** Resolve multi-root output from cwd and prefix its graph (`e6ec957`)

- **config,help:** Validate profile tokenizers and finish help coverage (`4803b90`)

- **rank:** Resolve module-root imports and stop at git boundaries (`57c3c95`)

- **web:** Keep mobile pack options in a bottom sheet (`1fb124c`)

- **web:** Import pairing theme helpers (`9a3def2`)

- **serve,web:** Close pairing review gaps (`332395a`)

- **web:** Keep the workspace tree usable while meta loads (`c71f598`)

- **serve,web:** Tighten pairing validation and request timeouts (`8a94808`)

### Performance

- **rank:** Consolidate git history and write XML CDATA without copies (`c91377c`)

- **secrets:** Cache clean scans and stop full-file submatch regexes (`0e7e0c2`)

- **deps:** Expand import directories in O(N+E) and reuse the picker graph (`cba15ed`)

- **budget:** Account once and restore exact token counts (`e999a10`)

- **tui,picker:** Run smart select, follow and delta off the update loop (`a8fb948`)

- **serve:** Reuse the shared content cache for previews (`ffabcd3`)

- **selection:** Hoist variants out of the DP state loop (`9d8ba0f`)

### Documentation

- **serve:** Document pairing, diff, gzip, and read-only sessions (`6f633ea`)

- **serve:** Add same-Wi-Fi pairing and troubleshooting (`7d13037`)

### Refactoring

- **cli:** Build commands per invocation instead of package globals (`4edac83`)

### Other

- **ui:** Remove the token heat bar from the picker and web tree (`05b97b1`)

## 1.8.3 - 2026-11-20

### Bug Fixes

- **secrets:** Stop generic-api-key from redacting source and prose (`721e942`)

- **output:** Replace documents atomically and report emitted metrics (`76045a5`)

- **config:** Merge profile settings, normalize aliases, confine project reads (`1fd3ab0`)

- **rank:** Rebase git paths onto the scan root and stop nested fan-in inflation (`8e3ec20`)

- Correct signature comments, highlighting, and CLI documentation (`e98bef2`)

## 1.8.2 - 2026-11-17

### Bug Fixes

- Enhance kotlin ast signatures, role classifier, and import resolution (`9a5b604`)

## 1.8.1 - 2026-11-16

### Features

- Add sift check configuration validation and formatted dump standard output (`ff9ebd3`)

### Documentation

- **skills:** Make dotfile authoring skill evergreen and remove version coupling (`0467f3f`)

## 1.8.0 - 2026-11-16

### Features

- Implement feedback compression, modes mapping, token units, and profile inheritance (`9a267c2`)

### Maintenance

- Configure .sift.toml for repository self-dumping (`9818b90`)

### Other

- Expose all command-specific options and expand help examples (`cea163d`)

- Add skill management, agent skills distribution, and MCP skill support (`7913366`)

## 1.7.0 - 2026-11-07

### Other

- Update CodeFactor badge link in README (`5ad361e`)

- Replace Jekyll site with Astro 7 (`f90bf18`)

- Point root gitignore at the Astro site outputs (`d9966b3`)

- Docs article typography pass and new install methods (`ebde351`)

- Mise github backend, dark brand mark, full SEO set (`a37fbc3`)

- Un-underline docs landing cards (`e0cf9f7`)

- Use working-directory for site steps in Pages workflow (`ca8102f`)

- Defer output file creation and align style file extensions (`3aabb62`)

- Add modern colored help output with examples and category groups (`f6e736a`)

## 1.6.0 - 2026-10-09

### Other

- Add light themes and dark parity across TUI and web (`277ff09`)

- Extract theme presets into internal/theme (`6c2930f`)

- Fix unreadable cursor/type colors across catalog themes (`2fa23e1`)

- Adopt palette-driven theme catalog (`d01cd21`)

- Generate web themes from the Go catalog (`93e5994`)

- TUI follows web theme changes live (`98b32b6`)

- Restart app heartbeat on every authenticated boot (`1daf1e5`)

- Smooth theme picker scrolling on web (`3c0f3ec`)

- Own keys and hover in the web theme picker (`cb571b5`)

- Sync web theme highlight on open and external change only (`c95c436`)

- Restore single-click theme apply on web (`05a193d`)

## 1.5.0 - 2026-10-08

### Other

- Update picker screenshot in README preview (`8394d9a`)

- Add sift serve: browser file picker with hardened engine and Svelte UI (`39783cf`)

- Serve live UI by default: VITE_MOCK=false in real builds (`c951994`)

- Serve feedback batch: live defaults, zinc themes, browser prefs (`0ba33cf`)

- Fix preview hang and settings crash; logo loader, recents spacing (`d5baa34`)

- Unify theme across TUI and serve; seamless client theme (`85c2593`)

- Scope .sift.toml per directory; fix skipped null; output loader (`96e41c4`)

- Logo loader on all output actions (`3e25b4d`)

- Stale token login says what to do (`b4f1f96`)

- Fix login token wipe on the login route (`59c874d`)

- Make half-themed state unreachable (`fae4464`)

- Persist theme on every change, not just Settings Save (`7904224`)

- Inline first-paint background, CSP-hashed (`3e93c9c`)

- Seed :root theme vars in first-paint guard (`ee9ae3c`)

- Drop duplicated shortcuts from Settings page (`83054c4`)

- Quiet the navbar status indicator (`56d8fdb`)

- Borderless theme-blending LoaderMark component (`ba38cf5`)

- Theme native selects with base-select (`1de0d0a`)

- Quiet just web output (`4739d2d`)

- Revert buttons to sparkles icons (`7629da9`)

- Isolate test preferences from the live file (`9a6cf3b`)

- Render serve startup banner with fatih/color (`174d4dc`)

- Apply saved theme on the login redirect path (`4abdf1e`)

- TUI parity for tree modes and keys (`db57abd`)

- Themed scrollbar, sigs checkbox, dirs-first, collapsed default (`2e507bb`)

- Share the highlight engine with the web preview (`23eeb15`)

- Revamp editor scrolling, overflow, and settings fit (`529ded8`)

- Persist workspace budget with .sift.toml priority (`dfca7d5`)

- Revamp tree filter: fuzzy match, highlight, filter-aware nav (`5a90335`)

- Compact shortcuts overlay into two columns (`7ae45e0`)

- Scope explorer batch menu to filtered files (`7bf09b0`)

- Modularize filter and add glob/regex/negation patterns (`08a3bed`)

- Make the output view 1M-token capable (`67b6c4f`)

- Fix outline scroll, doc padding, CSP style attrs, narrow navbar (`19e3839`)

- Remove redaction toggle; responsive projects/nav/output polish (`c4684d8`)

- Print LAN URLs at startup in remote mode (`6dbd975`)

- Fix git icon, mobile save button, and add persisted UI prefs (`acc34cf`)

- Theme the favicon in JS with no asset files (`b6c36e4`)

- Add serve --app chromeless window with Quit and window-liveness shutdown (`e86adcc`)

- Fix app-mode handshake racing the first authenticated request (`1392dd7`)

- Gate first paint on the launch exchange and resync route state (`644574c`)

- Remove the app-mode Quit button and its endpoint (`5e3548d`)

- Give light themes a light editor (`94c1b55`)

- Re-attach --open/--app to a live sift server on bind conflict (`2e60b2e`)

- Let token login accept a pasted token (`59d6c4b`)

- Float settings as a modal; drop the page and the TopBar Projects link (`5d9bdf0`)

- Add a subtle app-wide motion and loading system (`02122f6`)

- Revamp login, subtle switcher meta, Remix branch icon (`610941a`)

- Slim brand; app-mode custom right-click menu (`0083154`)

- Global custom context menu; theme-aware selection (`1b138f5`)

- Log app-mode shutdown reasons; warn that closing stops the server (`e3a4d3d`)

- Add toasts, explorer context menu, and QOL polish (`1bc324d`)

- Add repository cloning to sift serve (`06c3364`)

- Add sift desktop launcher installer (`467c8a7`)

- Steady the explorer: scroll discipline and Shift-click modes (`3718dee`)

- Keep footer status over key hints at narrow widths (`f1d38be`)

- Hand AUR -bin package to GoReleaser (`25f9109`)

- Ship an app-mode desktop entry for distro packagers (`85d71e6`)

- Fix embedded-UI detection in the release workflow (`46fc111`)

- Serve Secure cookie on every Set-Cookie, including logout (`4c6528d`)

- Remove meaningless comments across Go, configs, and scripts (`911fe4b`)

- Refresh README, web preview, and explorer scrollbar (`5da26ec`)

- Add sift follow: render a file plus its import-graph neighbors (`e621575`)

- Add pack_follow MCP tool (`cc4898c`)

- Document sift follow across README, docs, and site (`3af2f3c`)

- Follow in the explorer: context menu, server endpoint, select debug flag (`38c0683`)

- Explorer menu: fold actions, grouped sections (`076f917`)

- Empty-space menu and quiet scrollbar (`60b8a6b`)

- Unify all scrollbars: thin, quiet, buttonless (`956068d`)

- TUI follow: f/F keybinds with help, footer, and docs (`3646ecb`)

- Note clone depth tradeoff for history-based ranking (`605b4ec`)

## 1.3.0 - 2026-10-05

### Other

- Docs section, SEO pass, and landing polish (`26c4601`)

- Revamp site visual system: Sans voice, amber CTA, why-list, feature tiers, docs readability (`52fac4d`)

- Clarify hero demo states, green FULL tags, external-link markers (`d3fbf38`)

- Add r refresh key to picker, s hint to footer (`4e9c5d7`)

- Centralize state-key roots, lock state mutations, cache scan content (`9c59229`)

- Add stateless MCP server for coding agents over stdio (`f419f0c`)

- Add MCP server to docs sidebar (`058bb4a`)

- Fix list_tree dir entries, expand MCP docs (`f868ee3`)

- Add dependency expansion from selected files (`6e9110f`)

- Address site review: mobile nav sheet, syntax token colors, a11y, asset/manifest fixes (`137bb0f`)

- Render markdown inside mcp.md client-setup disclosures; serve site on port 3000 (`ef4647b`)

- Bind dev site server to 0.0.0.0 (`82900a6`)

- Improve context selection and picker experience (`1650f5f`)

- Polish picker and add clone clipboard workflows (`15fd329`)

- Harden core pipeline: async TUI jobs, fast ignore matching, scoring and docs updates (`2c1108e`)

## 1.2.0 - 2026-09-04

### Features

- Shell completions for bash/zsh/fish/powershell (`3451922`)

### Build and CI

- Stamp binary version from git tag via ldflags (`d3035d8`)

### Maintenance

- Ignore local eval harness (`1761cdd`)

### Other

- Promote .sift.toml to automation manifest (`c0652d6`)

- Abort propagation, bounded skip list, stat consistency (`7995d39`)

- Propagate write errors and avoid extra copies (`a17744d`)

- Handle root commit and rewrite fan-in as trie (`84cffb1`)

- Fix budget overrun and eliminate DP copy blowup (`d0d75df`)

- Mirror walker safety in ReadEntry, centralize render path (`71d2dbb`)

- Multi-module fan-in, broader import scanners, classifier fixes (`91cc55f`)

- Restyle footer, delta, help, preview and tree chrome (`cf1b67a`)

- Expand framework roles and local import scanners (`1f2904a`)

- Include go.work workspace members in module roots (`2902186`)

- Reserve signatures for large files, upgrade on slack (`9d7e13e`)

- Thread active prompt into smart selection (`6064775`)

- Drive preview highlighting from the active theme (`9f87589`)

- Rewrite installers with stepped UI/UX (`b94a19d`)

- Verify online downloads against checksums.txt (`519c663`)

- Anchor slack webhook URL, escape hostname dots (`961d8fe`)

## 1.1.2 - 2026-08-27

### Other

- Resolve latest release via web redirect, not the API (`68d92bc`)

- Fix syntax highlighter slice overflow on trailing escape (`1375916`)

- Bump version to 1.1.2 (`ab4903a`)

## 1.1.1 - 2026-08-12

### Other

- Fix no-cgo panic on unrecognized file extensions (`adeaece`)

- Replace minima site with plain-docs Jekyll rebuild (`ced6c5a`)

- Rewrite README and add picker screenshot (`752b6c4`)

- Bump version to 1.1.1 (`eb20118`)

## 1.1.0 - 2026-08-11

### Other

- Fix Go Reference badge link in README.md (`02340f9`)

- Fix ignore matching, flag precedence, and concurrent output safety (`4c0eec0`)

- Fix walker, printer, ignore, and app correctness bugs (`f82deae`)

- Add cobra CLI, pluggable format renderers, and TOML profiles (`d297522`)

- Add token counting, budget fitting, secret redaction, and clipboard copy (`a421c82`)

- Add tree-sitter signature compression and git-relevance ranking (`5e4482c`)

- Add interactive picker TUI and directory watch (`88f7e32`)

- Bare TUI launch, alt-screen picker, README, and justfile (`ba034ad`)

- Write output to codebase.md by default instead of stdout (`dea89dc`)

- Add foldable tree picker, per-file modes, and prompt directives (`443c17a`)

- Render tree guides and folder icons; pre-collapse directories (`cc14430`)

- Document tree guides and pre-collapsed directories in README (`3de33f2`)

- Pin footer to bottom and keep pane heights consistent (`b88d39b`)

- Cache tree aggregates and align box rendering (`984f7ee`)

- Add incremental delta dumps with baseline state tracking (`0e73d93`)

- Rebrand dir-dumper to sift (`0383d2c`)

- Add scrolling to the picker preview pane (`83998bb`)

- Split large files into focused per-concern modules (`5160216`)

- Fix review findings: mixed-mode tokens, dup check, git renames (`a7a1efd`)

- Add decluttered footer, help modal, live generate, and expand-all keys (`187129f`)

- Add smart filter for generated, lockfile, minified, and oversized files (`1844ffb`)

- Fix TUI layout shift, stderr bleed, and add transient timed notices (`69ebb08`)

- Add perf upgrades, gitleaks rules, default ignores, and render-time secret scanning (`931431e`)

- Add preview scrolling with pane focus, mouse support, and direct hotkeys (`16b0d2f`)

- Wave 1 perf: concurrent default, skip-before-read, parallel git, smarter pruning (`dad5a98`)

- Wave 2 perf: instant skeleton launch with background streaming picker (`202a16f`)

- Wave 3 review: unified relevance scoring and signature emitter V2 (`ff5646f`)

- Return constructor errors and harden path resolution (`d6332e7`)

- Extract per-file processing pipeline into internal/scan (`98faf02`)

- Simplify collection orchestration with a named mode (`b8a1060`)

- Isolate ranking behind an application-level adapter (`be3c6c4`)

- Extract the picker flow into internal/picker (`1f431a8`)

- Skip compressor construction for full-content scans (`e6927b8`)

- Make picker stream sends cancellation-aware (`31329b8`)

- Improve picker handling of large and binary files (`843f71a`)

- Add shared selection service and non-interactive select command (`5b46f2a`)

- Upgrade selection optimizer with sparse DP and language roles (`e6d038c`)

- Add walker stats, pre-read filters, and broaden language support (`22c4659`)

- Add terminal syntax highlighting with theme and config options (`67601e5`)

- Add TUI visibility toggles, scrollable help, and window title (`e94777d`)

- Harden TUI layout against overflow and surface mode shortcut (`2a9506b`)

- Add filter-scoped modes, picker title format, theme presets, and idle CPU tests (`ba31590`)

- Clear filters on Esc/q, persist theme selection, cap render FPS (`6cd5a13`)

- Add muted styling for hidden/gitignored rows and reorder footer actions (`d4f14e2`)

- Add prompt builder and persist interactive theme preference (`53e17d0`)

- Add GoReleaser release, docs site, and no-CGO compress fallback (`828f328`)

- Prettify install scripts with color, banner, and status output (`2796535`)

- Reduce release matrix to amd64/arm64, add Android, and write full docs (`27b2dad`)

- Consolidate language rules and signatures into internal/lang (`c437d78`)

- Split language registry into subpackages behind internal/lang facade (`86b17dd`)

- Treat hidden and Git-ignored files as opt-in in picker and CLI selection (`42a1f49`)

- Add config-driven scoring, retention-based selection, and import fan-in (`0a7f9d4`)

- Bump version to 1.1.0 (`ff7c089`)

## 1.0.4 - 2025-04-06

### Other

- Refactor application logic to use a new setup package for walker configuration and add summary display functions for scan results and skipped items. Update version number to 1.0.4. (`e6ca5cf`)

- Update README.md to enhance badge styles for GitHub release, license, Go reference, stars, issues, and version (`a9fbf54`)

## 1.0.3 - 2025-04-06

### Other

- Add MIT License file to the project (`c6e1a93`)

- Update README.md to enhance documentation with additional badges and notes on installation and usage (`8bdb030`)

## 1.0.2 - 2025-04-06

### Other

- Refactor release workflow to improve artifact handling and debugging output (`29767d8`)

- Disable tag-based trigger for release workflow (`30a8f6e`)

- Enhance release workflow by adding debugging output and optimizing archive creation for binaries and README (`b639724`)

- Enhance release workflow by adding output directory creation and improving debugging output for artifact packaging (`372c1cd`)

- Refactor release workflow to enable tag-based triggers and improve directory structure for artifact packaging (`865bf29`)

- Update checksum generation step to include detailed logging and improve artifact handling (`40551f2`)

- Refactor release workflow to process artifacts and generate checksums in a dedicated directory (`ce53d76`)

- Enhance release workflow to support manual dispatch with customizable tag and release names (`4f5d086`)

## 1.0.1 - 2025-04-06

### Other

- Enhance release workflow to package binaries with README in separate directory (`c9445ce`)

- Update artifact upload step to include ZIP files in release workflow (`dd03ad4`)

## 1.0.0 - 2025-04-06

### Other

- Add .gitignore file to exclude build artifacts and IDE files (`efc6a01`)

- Implement IgnoreMatcher for file/directory exclusion with customizable options (`d4d5ce3`)

- Add walker package for directory traversal and file processing with customizable options (`18548aa`)

- Add core application components including config, logger, printer, and app logic (`e7e50b1`)

- Add go.mod and go.sum files to manage module dependencies (`3aca0e8`)

- Add GitHub Actions workflow for releasing Go binaries (`9bde5b4`)

- Add README.md with project description, features, installation, usage, and flags (`1ad19f1`)

- Add main application entry point and update .gitignore for binary exclusion (`0e382e1`)
