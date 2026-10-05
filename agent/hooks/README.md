# Hooks (not installed yet)

Hook scripts would live here, written so any tool can call them (read JSON on
stdin, exit non-zero to block). Each tool wires hooks differently:

- Claude Code: `hooks` in `settings.json` (PreToolUse, PostToolUse, SessionStart, Stop, …)
- Codex: hooks and notify settings in `config.toml`
- OpenCode: JavaScript/TypeScript plugins in `~/.config/opencode/plugins/`

`geist install` does not wire hooks yet, because merging into each tool's
settings safely is the next piece of work (see `docs/open-questions.md`).
Until then, wire a hook by hand and keep the script here so it is versioned.
