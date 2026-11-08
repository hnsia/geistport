# Open questions and gaps

Things that are uncertain, unbuilt, or worth deciding next. Each item says why it matters.

## Uncertain: needs checking on a real machine

1. **Symlinked skill folders in OpenCode.** Codex documents that it follows
   symlinks, and Claude Code generally does. OpenCode's skill scan probably
   does too, but this hasn't been confirmed. If skills don't show up, add a
   copy mode to `geist install`.
2. **OpenCode MCP layout.** The current docs use `mcp.servers.<name>`, while 1.x
   used `mcp.<name>`. geist detects an existing layout, and otherwise uses
   `agent/providers/opencode/provider.json` (`"v2"`). Confirm against your version.
3. **Claude Code `${VAR}` expansion for user-scope MCP** added through
   `claude mcp add-json`. It is documented for `.mcp.json`. Check with
   `claude mcp get <name>` and a real token.
4. **Codex MCP keys** (`env_vars`, `bearer_token_env_var`, `env_http_headers`).
   Run `codex mcp list` after install.
5. **Session transcript locations.** Claude: `~/.claude/projects/`. Codex:
   `~/.codex/sessions/`. OpenCode: `~/.local/share/opencode/storage/`. All
   are internal formats and may change. Claude deletes old transcripts after
   `cleanupPeriodDays` (30 by default), so archive tasks promptly or raise it.

## Not built yet

6. **Permissions and settings per tool (R16).** Claude `permissions` in
   `settings.json`, Codex sandbox and approval profiles, OpenCode
   `permission`. Each format is different, and merging JSON arrays safely
   needs care. Idea: `agent/providers/<tool>/settings.*` fragments merged
   into a managed key.
7. **Hooks (R17).** Same problem. Claude hooks live in `settings.json`,
   Codex in `config.toml`, OpenCode as JS plugins.
8. **Leak check (R32).** `geist check-leaks` (or a pre-commit hook in the shell)
   that greps staged changes for persona glossary terms, repo names,
   internal hostnames and the persona name.
9. **Persona template upgrades.** Built: `geist persona diff` and
   `geist persona upgrade` ([guide/personas.md](guide/personas.md#template-upgrades)).
   Open: `templates/task` changes don't reach active tasks (they are short-lived),
   and needs-merge files are merged by hand rather than three-way merged.
10. **Claude Code plugin output.** Optionally package `agent/` as a local
    Claude plugin as well (namespaced skills, plugin MCP), for sharing.
11. **Gemini CLI and others.** Add a target (paths, `GEMINI.md`, settings
    format). The architecture already allows it.
12. **Retrospective tooling.** Partly built: the retro skill mines archived
    tasks and keeps a ledger in `persona/retros/`. Not built: copying
    planning sessions started in the persona folder, which `geist task done`
    only picks up when they mention the task path early on.
13. **Wiki generation and upkeep** (Karpathy-style LLM wiki, as Matt describes).
    Where its tooling lives, and how it splits between shell and persona.

## Third-party packages

20. **Dependency detection is heuristic.** It looks for skill names in quotes,
    backticks, `/name` or "name skill". It can miss a dependency written in prose,
    or pull in an extra skill. Check the "needed by" lines after `geist vendor add`.
21. **Native plugin commands for Codex and OpenCode.** Only Claude has a shorthand
    (`marketplace` + `plugin`). For the others, write the exact commands in `install`
    and check them against each tool's current docs.
22. **pstack (later).** Vendor a chosen subset of its skills (`geist vendor add
    https://github.com/cursor/plugins/tree/main/pstack --skill …`) and decide
    whether anything in its rules belongs in `agent/instructions/`.
23. **ADR format.** `domain-modeling` writes minimal one-paragraph ADRs. The
    knowledge-base template has optional sections. Both are allowed. Decide whether to standardise.

## Open design questions

14. **Repo rename.** The shell has no hard-coded name, but the clone path
    shows up in installed blocks. Re-run `geist install` after moving it.
15. **Persona remotes.** Where may a company persona be backed up? This is
    per-employer policy. Document the answer in that persona's README.
16. **Pushing shell changes from a work laptop.** Some employers forbid pushing
    to personal remotes. If so, keep the shell pull-only there and commit
    improvements from a personal machine.
17. **Planning sessions at the shell root.** These can see every persona if
    several are on one machine. Should planning sessions be limited to the
    active persona (for example with a deny rule for `personas/` except the active one)?
18. **Main clones vs bare repos.** Main clones sit on the default branch.
    Bare clones (`repos/<repo>.git`) would rule out accidental edits there, at
    the cost of a less familiar layout.
19. **Task branch naming.** `persona.json` `branchPrefix` (for example `feat/`) is
    supported. Should a ticket ID be part of the slug?
