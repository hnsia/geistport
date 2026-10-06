# Providers

One folder per coding assistant. `provider.json` holds settings `geist install`
reads. Set `"enabled": false` to skip a tool even if it is installed. Each
`README.md` says exactly what `geist install` touches for that tool, and what
it does not touch yet.

- [claude/](claude/README.md): Claude Code
- [codex/](codex/README.md): OpenAI Codex CLI
- [opencode/](opencode/README.md): OpenCode

Adding another tool means adding a target in `cli/install.go` (paths,
agent format, MCP format) and a folder here. Gemini CLI, for example, would
use `~/.gemini/skills`, `GEMINI.md` and `settings.json`.
