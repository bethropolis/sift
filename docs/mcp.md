# MCP server

`sift mcp [path]` starts a stateless [Model Context Protocol](https://modelcontextprotocol.io/)
server over stdio. It gives coding agents direct access to sift's ranking,
signature compression, and token-budget optimizer, instead of making them
read whole files through generic filesystem tools and burn context on
outlines or unrelated diffs.

The server is hand-rolled on the standard library (`encoding/json` +
`bufio.Scanner`) — no `mcp-go`, no extra dependencies — and speaks
newline-delimited JSON-RPC 2.0 over stdin/stdout.

## Setup: one global entry, or one per project?

**Short answer: for terminal/editor-based agents, set it up once, globally,
with no path — it just works per-project. For chat-first desktop apps, you
need one entry per repo.**

The `[path]` argument to `sift mcp` is optional. Omitted, sift serves the
process's current working directory at launch. Whether that's "dynamic"
comes down to how the client starts the subprocess:

- **Workspace-aware clients** (Claude Code, Cursor, Windsurf, Cline, Zed,
  VS Code, OpenCode) spawn the local MCP server as a child process of the
  session you have open, with **cwd already set to the project you're
  working in**. Point one **global/user-scoped** config entry at
  `sift mcp` (no path), and every project you open gets its own correctly-
  scoped server automatically — nothing to edit per-repo.
- **Chat-first apps with no open project** (Claude Desktop) don't have a
  "current project" to inherit — the subprocess launches from wherever the
  app starts subprocesses (typically your home directory), not your repo.
  For these you must pass an **absolute path** explicitly, which in
  practice means one config block per repo you want to serve.
- **The spec-correct mechanism** for this is the MCP `roots` capability,
  where the *client* tells the server its workspace roots over the
  protocol (`roots/list`) instead of the server inferring them from process
  cwd. Sift requests roots when the client advertises the capability and
  refreshes them on `notifications/roots/list_changed`. The startup `[path]`
  or cwd remains the fallback for clients that do not implement roots.
  This lets one long-lived server follow the folders the client has open.

## Requirements

- `sift` installed and resolvable as a binary (either on `PATH`, or an
  absolute path in the config).
- Nothing else — no network port, no config file, no touching
  `~/.config/sift/state.json` (see [Statelessness](#statelessness)).

> **stdio hygiene:** the protocol is framed over stdout. Anything sift or
> a shell wrapper prints to stdout that isn't a JSON-RPC message will
> break the client's parser. If you invoke sift through a wrapper script,
> make sure it doesn't echo anything.

## Client setup

Global config (no path — recommended) unless noted otherwise.

<details markdown="1">
<summary><strong>Claude Code</strong></summary>

CLI, one-time, user-scoped (applies to every project you open):

```bash
claude mcp add --scope user sift -- sift mcp
```

Or edit `~/.claude.json` / `~/.claude/settings.json` directly:

```json
{
  "mcpServers": {
    "sift": {
      "command": "sift",
      "args": ["mcp"]
    }
  }
}
```

Use `--scope local` (or a project-level `.mcp.json`) instead if you want
it scoped to one repo, or need a different `sift` build per project.

</details>

<details markdown="1">
<summary><strong>Claude Desktop</strong></summary>

Not project-scoped, so cwd can't move with you — pass the path explicitly.
Settings → Developer → Edit Config → `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "sift-myrepo": {
      "command": "sift",
      "args": ["mcp", "/absolute/path/to/myrepo"]
    }
  }
}
```

Add one entry per repo you want available (`sift-myrepo`, `sift-otherrepo`, …).

</details>

<details markdown="1">
<summary><strong>OpenAI Codex (CLI &amp; IDE extension — shared config)</strong></summary>

Codex uses TOML, not JSON. Either:

```bash
codex mcp add sift -- sift mcp
```

or edit `~/.codex/config.toml` directly:

```toml
[mcp_servers.sift]
command = "sift"
args = ["mcp"]
```

This applies globally across the Codex CLI and the VS Code/IDE extension.
Drop a project-scoped `.codex/config.toml` in a repo instead if you want
per-project overrides (only loaded for trusted directories).

</details>

<details markdown="1">
<summary><strong>OpenCode</strong></summary>

Global: `~/.config/opencode/opencode.json`. Project (overrides global):
`opencode.json` in the repo root.

```json
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "sift": {
      "type": "local",
      "command": ["sift", "mcp"],
      "enabled": true
    }
  }
}
```

OpenCode also exposes an explicit `cwd` field on local servers (relative
paths resolve from the workspace root, which is already the default), so
you rarely need it — it's there if you want to pin a server to a specific
subfolder.

</details>

<details markdown="1">
<summary><strong>Cursor</strong></summary>

Global: `~/.cursor/mcp.json`. Project: `.cursor/mcp.json` in the repo.

```json
{
  "mcpServers": {
    "sift": {
      "command": "sift",
      "args": ["mcp"]
    }
  }
}
```

</details>

<details markdown="1">
<summary><strong>Windsurf</strong></summary>

`~/.codeium/windsurf/mcp_config.json`:

```json
{
  "mcpServers": {
    "sift": {
      "command": "sift",
      "args": ["mcp"]
    }
  }
}
```

</details>

<details markdown="1">
<summary><strong>Cline (VS Code extension)</strong></summary>

Via Cline's MCP settings UI, or `cline_mcp_settings.json` directly:

```json
{
  "mcpServers": {
    "sift": {
      "command": "sift",
      "args": ["mcp"],
      "disabled": false
    }
  }
}
```

</details>

<details markdown="1">
<summary><strong>Zed</strong></summary>

`settings.json`, under `context_servers`:

```json
{
  "context_servers": {
    "sift": {
      "command": {
        "path": "sift",
        "args": ["mcp"]
      }
    }
  }
}
```

</details>

<details markdown="1">
<summary><strong>VS Code (GitHub Copilot MCP)</strong></summary>

`.vscode/mcp.json` (or the user-level MCP settings for a global entry):

```json
{
  "servers": {
    "sift": {
      "command": "sift",
      "args": ["mcp"]
    }
  }
}
```

</details>

> If a client can't find `sift` on `PATH` (common with GUI apps that don't
> inherit your shell's environment on macOS), replace `"sift"` with the
> absolute path from `which sift`.

## Tools

| Tool | Params | What it does |
| --- | --- | --- |
| `pack_context` | `budget` (int, tokens), `prompt` (string, optional relevance hint), `mode` (`"full"` \| `"signatures"`, default `"full"`), `style` (output style, e.g. `markdown`/`xml`), `ext` (comma-separated string, e.g. `"go,md"`), `ignore` (comma-separated string, gitignore syntax), `path` (subdirectory scope) | Packs the directory into one ranked, token-budgeted context document, ending with a manifest of included/omitted files. This is the primary tool — most sessions only need this one. |
| `pack_diff` | `from` (git ref; omit/empty for uncommitted working-tree changes), `patch` (bool, default `false`), `with_context` (bool, default `false`), `context_depth` (int, default `1`) | Packs only what changed since `from`: full contents, a raw unified patch (`patch: true`), or the patch plus import-graph neighbors in signatures mode (`with_context: true`). |
| `pack_follow` | `file` (seed file, required), `direction` (`"deps"` \| `"dependents"` \| `"both"`, default `"dependents"`), `depth` (int, default `2`, `-1` unlimited), `full_depth` (int, default `1`), `budget` (int, tokens), `mode` (`"full"` \| `"signatures"`), `path` (subdirectory scope) | Packs one file plus its import-graph neighbors: dependents show what could break, deps show what the file needs. Ends with an omission manifest. |
| `list_tree` | `ext` (comma-separated string), `ignore` (comma-separated string), `path` (subdirectory scope), `with_tokens` (bool) | Lists the repository structure — paths only, no content. With `with_tokens`, adds role tags, approximate token counts, and directory totals. |
| `pack_files` | `files` (array of `{path, mode?, symbol?, lines?}`), `style`, `prompt`, `path` | Packs an explicit file list with per-file density (`full`, `signatures`, `outline`) and optional symbol or line-range focus. Every path is jailed. |
| `get_skill` | `name` (string, optional, default `"sift-project-dotfile"`) | Retrieves instructions and guidelines for an embedded Sift agent skill (e.g. for authoring `.sift.toml`). |

There is no separate `get_file_signatures` tool — call `pack_context` with
`mode: "signatures"` and narrow with `ext` if you only want, say, Go or
TypeScript outlines.

### Example: `tools/call` request/response

Request:

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "pack_context",
    "arguments": { "budget": 8000, "mode": "signatures", "ext": "go" }
  }
}
```

Response (truncated — a tree, then one fenced block per file):

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "content": [
      { "type": "text", "text": "```\n.\n└── main.go\n```\n\nfile: main.go\n\n```go\n...\n```\n" }
    ]
  }
}
```

## Protocol surface

These methods are implemented:

- `initialize` (advertises `tools`, `prompts`, and `resources` capabilities)
- `ping`
- `notifications/initialized`
- `roots/list` requests when the client advertises the roots capability, refreshed on `notifications/roots/list_changed`
- `tools/list` & `tools/call`
- `prompts/list` & `prompts/get` (exposes embedded skills like `sift-project-dotfile`)
- `resources/list` & `resources/read` (exposes readable skills via `skill://<name>`)

## Statelessness

The server never reads or writes the shared delta baseline
(`~/.config/sift/state.json`):

- Every tool accepts an optional `path` scope, jailed to the active roots
  (startup `[path]`/cwd or the client's `roots/list`).
- `pack_diff` requires an explicit `from` ref (or defaults to uncommitted
  changes) — it never falls back to a recorded baseline.

Render history is separate from the delta baseline: pack tools persist each
rendered document under `<temp-dir>/sift/web/` and record it in local dump
history when enabled (the default; `[history] enabled = false` or
`--no-history` opts out, unredacted configs are never persisted). Returned
text is unchanged. No tool ever writes into the scanned tree.

An agent hammering these tools in a tight loop can't perturb what a
human's next interactive `sift pick` session considers "the last dump."
The MCP surface and the interactive CLI share history by design, but never
the delta baseline.

## Troubleshooting

| Symptom | Likely cause |
| --- | --- |
| Client shows "server disconnected" immediately | `sift` isn't on `PATH` for that process — use an absolute path. |
| `pack_context` returns the wrong repo's content | The client launched the subprocess with a stale/wrong cwd (rare, but happens with some plugin/user-scope combinations) — pass an explicit path as a workaround, or check the client's scope settings. |
| Works in one client, not another, with identical config | The other client may not set cwd to the open project (see [Setup](#setup-one-global-entry-or-one-per-project) — Claude Desktop is the common case) — pass an explicit path. |
| `pack_context` returns far more than `budget` | `budget` omitted or zero means *unlimited*, not "a small default" — always pass an explicit token budget. |
| Client repeatedly retries `resources/list` | The server advertises and serves resources; a client that ignores the capability may retry harmlessly. |
| JSON parse errors in the client log | Something else (a wrapper script, a shell rc file) is writing to stdout before the JSON-RPC handshake. |
