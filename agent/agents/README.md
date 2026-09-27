# Subagents (shell layer)

One markdown file per subagent, with flat frontmatter. `geist install` generates
each tool's format: Claude `~/.claude/agents/*.md`, Codex
`~/.codex/agents/*.toml`, OpenCode `~/.config/opencode/agents/*.md`.

| Agent | Purpose |
|---|---|
| `reviewer` | Read-only review of a diff against the plan and standards |
| `explorer` | Read-only research to keep the main context small |

Frontmatter keys: `name`, `description` (required: tells the parent when to
delegate), plus optional tool-specific keys prefixed `claude.`, `codex.` or
`opencode.`. For OpenCode, nested keys use dots (`opencode.permission.edit: deny`).
