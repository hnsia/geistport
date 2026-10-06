# Claude Code

What `geist install` does (it respects `CLAUDE_CONFIG_DIR`, default `~/.claude`):

| Piece | Where |
|---|---|
| Instructions | managed block `geist:instructions` in `~/.claude/CLAUDE.md` (your other content is kept) |
| Skills | symlink per skill: `~/.claude/skills/<name>` → `agent/skills/<name>` |
| Subagents | generated `.geist/generated/claude/agents/<name>.md`, symlinked into `~/.claude/agents/` |
| MCP | `claude mcp add-json -s user <name> '<json>'` for each enabled server |

Not touched: `settings.json` (permissions, hooks, model) and plugins. Set
those by hand. Put permission rules you want everywhere in
`~/.claude/settings.json`.

## How it loads in this workspace

- A session started in a task folder (`<persona>/work/<task>/`) reads the
  task's `CLAUDE.md`, then the persona's `CLAUDE.md`, then the shell's
  `CLAUDE.md` if the persona folder sits inside the shell. Each is a one-line
  `@AGENTS.md` import. Claude reads parent folders' `CLAUDE.md` files.
- Since v2.1.277, Claude also reads `AGENTS.md` when a folder has no
  `CLAUDE.md`. We keep `CLAUDE.md` files as explicit imports so behaviour
  doesn't depend on that setting.
- `code/<repo>` worktrees bring the repo's own `CLAUDE.md`, which Claude
  loads when it reads files there.
- Gitignored files (`.env`, `.claude/settings.local.json`) are not in new
  worktrees. List them in the repo's `.worktreeinclude` and `geist task new`
  copies them, as Claude's own `--worktree` does.

## Optional extras

- A project-level `.claude/settings.json` in the persona root can hold
  persona-only permissions (for example, allowing edits to `knowledge-base/`).
- Claude's `--worktree` is fine for short parallel attempts *inside* one task worktree.
