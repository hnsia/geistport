# Providers (coding assistants)

`geist install` targets every supported tool it finds on PATH (or `--tools a,b`).
Turn a tool off permanently with `"enabled": false` in
`agent/providers/<tool>/provider.json`.

| | Claude Code | Codex | OpenCode |
|---|---|---|---|
| Always-on instructions | `~/.claude/CLAUDE.md` block | `~/.codex/AGENTS.md` block | `~/.config/opencode/AGENTS.md` block |
| Skills | `~/.claude/skills/` | `~/.agents/skills/` | `~/.agents/skills/` (also reads `~/.claude/skills/`) |
| Subagents | `~/.claude/agents/*.md` | `~/.codex/agents/*.toml` | `~/.config/opencode/agents/*.md` |
| MCP | `claude mcp add-json -s user` | `~/.codex/config.toml` block | `opencode.json` merge |
| Project files read | `CLAUDE.md` in the launch folder and its parents (and `AGENTS.md` when no `CLAUDE.md`) | `AGENTS.md` from the git root down to the launch folder | `AGENTS.md` (and `CLAUDE.md`) walking up to the git root |
| Not managed yet | settings, permissions, hooks, plugins | sandbox and approval, profiles, hooks | permissions, plugins, `opencode.jsonc` |

Details, quirks and how each tool loads this workspace:

- [Claude Code](../../agent/providers/claude/README.md)
- [Codex](../../agent/providers/codex/README.md)
- [OpenCode](../../agent/providers/opencode/README.md)

## Checking after install

```bash
claude mcp list        # MCP servers registered at user scope
codex mcp list
opencode mcp list
geist doctor
```

In a session, ask "list the instruction files and skills you have loaded" to
confirm what each tool picked up from the launch folder.

## Adding a tool

1. Add its paths, agent format and MCP format to `cli/install.go`
   (`targetFor`, plus a `<tool>MCP` function).
2. Add `agent/providers/<tool>/README.md` and `provider.json`.
3. Update the table above and `docs/architecture.md`.
