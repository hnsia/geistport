# Persona agent overrides

Same layout as the shell's `agent/`. Entries here **override the shell's by
name**. Run `geist install` after changes.

- `skills/<name>/SKILL.md`: skills only useful for this employer (for example, using its deploy tool).
- `vendor/` + `vendor.lock.json`: company-only third-party skills (`geist vendor add … --persona`).
- `plugins.json`: company-only native plugins (`geist plugins sync`).
- `agents/<name>.md`: persona-specific subagents.
- `mcp/servers.json`: this employer's MCP servers (Jira, Sentry…), or a switch
  for a shell server: `{ "servers": { "github": { "enabled": true } } }`.
- `instructions/persona.md`: appended to the global instructions on install.
  Keep it to a few lines that must be in every session.
