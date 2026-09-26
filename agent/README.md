# agent/ — the canonical workflow source

Everything here is **tool-neutral source**. `geist install` turns it into what each
coding assistant expects (Claude Code, Codex, OpenCode). Don't edit the
installed copies in `~/.claude`, `~/.codex`, `~/.config/opencode` or
`~/.agents`. Edit here and run `geist install` again.

| Folder | Holds | Installed as |
|---|---|---|
| `instructions/global.md` | Short always-on instructions, a template with `{{SHELL_ROOT}}` etc. | A managed block in `~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, `~/.config/opencode/AGENTS.md` |
| `skills/<name>/SKILL.md` | My own skills, using the open SKILL.md standard | Symlinks in `~/.claude/skills/` and `~/.agents/skills/` (Codex and OpenCode) |
| `vendor/<source>/<name>/` + `vendor.lock.json` | Third-party skills, pinned by `geist vendor` (don't edit; override via `skills/`) | Same as skills. Own skills of the same name win |
| `plugins.json` | Native plugins (installed by each tool's plugin system) | Not rendered; `geist plugins sync` runs their install commands |
| `agents/<name>.md` | Subagents: markdown with flat frontmatter | Generated per tool: Claude `.md`, Codex `.toml`, OpenCode `.md` |
| `mcp/servers.json` | MCP servers, secrets as `${VAR}` | `claude mcp add-json -s user`, a managed block in `~/.codex/config.toml`, a merge into `opencode.json` |
| `hooks/` | Hook scripts | **Not installed yet.** See `hooks/README.md` |
| `providers/<tool>/` | Per-tool notes and settings (`provider.json`) | Read by `geist install` |

A persona has the same `agent/` layout. Persona entries override shell entries
with the same name. Persona MCP entries can also just switch a shell server on
or off.

## Add things

- **Skill:** create `skills/<kebab-name>/SKILL.md` with `name` and `description`
  frontmatter. The name must match the folder. Keep the body short and put
  detail in sibling files the skill links to (progressive disclosure).
- **Subagent:** create `agents/<name>.md`:
  ```markdown
  ---
  name: reviewer
  description: When to delegate to this agent (the parent reads this).
  claude.tools: Read, Grep, Glob, Bash
  codex.sandbox_mode: read-only
  opencode.permission.edit: deny
  ---
  Instructions for the subagent.
  ```
  Keys prefixed `claude.`, `codex.` or `opencode.` go to that tool only.
- **MCP server:** see `mcp/README.md`.
- **Third-party skill or plugin:** see [docs/guide/third-party.md](../docs/guide/third-party.md).

Then run `geist install --dry-run` to preview and `geist install` to apply.
