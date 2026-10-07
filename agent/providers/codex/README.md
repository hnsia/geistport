# OpenAI Codex CLI

What `geist install` does (it respects `CODEX_HOME`, default `~/.codex`):

| Piece | Where |
|---|---|
| Instructions | managed block `geist:instructions` in `~/.codex/AGENTS.md` |
| Skills | symlink per skill in `~/.agents/skills/<name>` (Codex's user skills folder, also read by OpenCode) |
| Subagents | generated `.geist/generated/codex/agents/<name>.toml` (name, description, developer_instructions, plus `codex.*` keys), symlinked into `~/.codex/agents/` |
| MCP | managed block `geist:mcp` at the end of `~/.codex/config.toml` |

Not touched: sandbox and approval settings, profiles, `AGENTS.override.md`.
If you have `~/.codex/AGENTS.override.md`, Codex uses it *instead of*
`AGENTS.md`, so the geist block would be ignored.

## How it loads in this workspace

- Codex reads `~/.codex/AGENTS.md`, then walks from the **git root** down to
  the folder you launched in, reading one `AGENTS.md` per folder.
  - Launched in a task folder: the git root is the persona repo (if you
    used `--git`) or the shell repo. Either way it picks up the persona and
    task `AGENTS.md`, and the shell's too when the shell is the root.
  - Launched inside `code/<repo>`: that worktree is its own git root, so
    Codex sees only the repo's `AGENTS.md` plus the global block. This is why
    the global block exists.
- Sandbox: `workspace-write` lets Codex write only inside the launch folder.
  Launching in the task folder keeps edits inside that task. `.git` is
  read-only in the sandbox, so commits need approval.
- Secrets in MCP config are passed by variable name (`env_vars`,
  `bearer_token_env_var`, `env_http_headers`). Export them with `eval "$(geist env)"`.
