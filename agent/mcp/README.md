# MCP servers

`servers.json` is the single, tool-neutral definition. `geist install` writes
each tool's own format, and only for servers that are enabled:

| Tool | Written to | Secrets |
|---|---|---|
| Claude Code | `claude mcp add-json -s user <name> <json>` | `${VAR}` kept; Claude expands it at runtime |
| Codex | managed block in `~/.codex/config.toml` (`[mcp_servers.<name>]`) | passed by name: `env_vars`, `bearer_token_env_var`, `env_http_headers` |
| OpenCode | merged into `~/.config/opencode/opencode.json` (`mcp`) | rewritten to `{env:VAR}` |

## Schema

```json
{
  "servers": {
    "<name>": {
      "description": "what it is for",
      "enabled": true,
      "tools": ["claude", "codex", "opencode"],
      "transport": "stdio | http",
      "command": "npx", "args": ["-y", "pkg"], "env": { "API_KEY": "${API_KEY}" },
      "url": "https://...", "headers": { "Authorization": "Bearer ${TOKEN}" }
    }
  }
}
```

- `enabled` defaults to true. `tools` defaults to all tools.
- **Never put a secret value here.** Reference `${VAR}` and set the variable
  in the persona's `persona.env`, loaded by `eval "$(geist env)"` in your shell profile.
- Codex can only forward a variable under its own name. Write
  `"API_KEY": "${API_KEY}"`, not `"API_KEY": "${OTHER}"`. A header must be
  `Bearer ${VAR}` or exactly `${VAR}`.

## Persona overrides

A persona's `agent/mcp/servers.json` is merged on top:

- A full entry adds a server or replaces the shell's server with that name.
- An entry with only `enabled` and/or `tools` switches a shell server on or
  off for this persona, for example `{ "servers": { "github": { "enabled": true } } }`.

Company-only servers (for example the company's Jira or Sentry) belong in the persona, not here.
