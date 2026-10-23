# Personas

A persona is everything specific to one context: an employer's laptop, or
your personal machine. The shell is the same everywhere; the persona is not.

| Situation | Do |
|---|---|
| Personal laptop | `geist persona init personal --git`. Optionally push it to a private remote of your own |
| Company A laptop | `geist persona init company-a --git`, with no remote, or one the company allows |
| Two contexts on one machine | init both, then `geist persona use <name>` + `geist install` to switch |
| Persona outside the shell folder | `geist persona init x --dir ~/personas/x` (linked from `personas/x`) |
| Leaving Company A | Archive or delete that persona per company policy. Nothing in the shell needs changing |
| Joining Company B | New laptop: clone the shell, then `geist persona init company-b` |

## Why not fork the shell per persona, or keep all personas in one repo?

- **Fork per persona:** workflow improvements and company commits end up in
  one history, so pushing improvements upstream is exactly when company
  content leaks. Template-style copies lose the link to later improvements.
- **All personas in one repo:** company material would sit in a repo you own
  and travel to other employers' machines.
- **Shell + separate persona:** improvements are a `git pull` away, and
  company content never enters the shell. See [adr/0001](../adr/0001-shell-and-persona-layers.md).

## Shell or persona? The test

*Would I take this to my next company?*

| Shell `knowledge-base/` | Persona `knowledge-base/` |
|---|---|
| My standards for TS/Go, my review checklist | This employer's conventions where they differ |
| General terms ("idempotency key") | Domain terms, internal acronyms, service names |
| ADRs about how I work | ADRs about this employer's systems |
| Tool tips and techniques | Architecture, systems, runbooks |
| Templates | Filled-in plans, retros, archives |

On a single-persona machine they stack rather than duplicate. Instructions
say: read the shell, then the persona, and the persona wins.

## Should the persona be a git repo?

Optional. `--git` is cheap and gives you `git diff` and `git restore` over
the knowledge base, which agents edit. Its `.gitignore` already excludes
`persona.env`, `repos/` and `work/*/code/`. Push only where the employer
allows, or nowhere.

## Customising a persona

- `persona.json`: `description`, and `branchPrefix` (for example `"feat/"`) for task branches.
- `agent/`: persona-only skills, subagents and MCP servers, plus
  `instructions/persona.md` (appended to the global instructions).
- `knowledge-base/`: domain knowledge, kept indexed like the shell's.

Re-run `geist install` after changes.
