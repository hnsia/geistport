# OpenCode

What `geist install` does (it respects `XDG_CONFIG_HOME`, default `~/.config/opencode`):

| Piece | Where |
|---|---|
| Instructions | managed block `geist:instructions` in `~/.config/opencode/AGENTS.md` |
| Skills | `~/.agents/skills/<name>` (shared with Codex). OpenCode also scans `~/.claude/skills` |
| Subagents | generated `.geist/generated/opencode/agents/<name>.md` (`mode: subagent`), symlinked into `~/.config/opencode/agents/` |
| MCP | merged into `~/.config/opencode/opencode.json` under `mcp`, backed up once to `opencode.json.geist-backup` |

`provider.json` → `mcpLayout`: `"v2"` writes `mcp.servers.<name>` (current
docs). `"v1"` writes `mcp.<name>` (OpenCode 1.x). If your file already uses
one layout, geist detects it and follows it.

Not touched: permissions, models, plugins, `opencode.jsonc`. If you use
`opencode.jsonc`, geist writes `.geist/generated/opencode/mcp.json` for you to
merge by hand.

## Known quirks

- OpenCode reads skills from both `~/.claude/skills` and `~/.agents/skills`.
  With Claude and Codex both installed it finds each skill twice, logs a
  "duplicate skill" warning, and uses one. Both links point to the same
  folder, so the result is the same.
- OpenCode also reads `~/.claude/CLAUDE.md` for Claude compatibility. Its own
  `~/.config/opencode/AGENTS.md` comes first.
- Session transcripts: `geist task done` copies the session JSON files that
  mention the task folder. Message bodies may live elsewhere in OpenCode's
  storage. For a full transcript, run `opencode export <sessionID>` into the
  task's `sessions/` folder before archiving.
