# Persona: {{PERSONA}}

{{DESCRIPTION}}

This folder is the **persona layer**: everything specific to this machine or
employer. It is never committed to the shell repo. If you ran
`geist persona init --git`, it is its own local git repo. Push it only to a
remote this employer allows, or nowhere.

| Path | Holds | Versioned here? |
|---|---|---|
| `AGENTS.md` | Persona instructions and the "Other Repos" pointers (generated from `repos.json`) | yes |
| `repos.json` | Repo pointers: name, area, path, remote, default branch | yes |
| `persona.env` | Tokens and env vars for MCP and tools (copy from `persona.env.example`) | **no** |
| `agent/` | Persona-only skills, subagents, MCP servers and extra instructions; overrides the shell | yes |
| `knowledge-base/` | This employer's glossary, systems, standards, ADRs and docs | yes |
| `repos/` | Main clones of repos (storage; stays on the default branch) | **no** |
| `work/<task>/` | Active tasks: plan, notes, links, and `code/<repo>` worktrees | plan and notes yes, `code/` no |
| `archive/<task>/` | Finished tasks: plan, notes, links, session transcripts | yes |
| `retros/` | Retro logs, watchlist and backlog (written by the retro skill) | yes |

Created {{DATE}} from the shell's `templates/persona`.
