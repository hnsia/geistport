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
  `templateCommit` is written by geist (see below).
- `agent/`: persona-only skills, subagents and MCP servers, plus
  `instructions/persona.md` (appended to the global instructions).
- `knowledge-base/`: domain knowledge, kept indexed like the shell's.

Re-run `geist install` after changes.

## Template upgrades

`geist persona init` copies `templates/persona` once. Later template
improvements reach an existing persona only through `geist persona diff`
and `geist persona upgrade`. Skills, subagents and instructions need none
of this: they come from the shell through `geist install`.

```bash
git pull                          # in the shell
geist doctor                      # notes when templates/persona changed since the persona's baseline
geist persona diff                # what changed, file by file, with diffs
geist persona upgrade --dry-run   # what upgrade would write
geist persona upgrade             # copy added files, apply clean updates
# merge any "needs merge" files by hand, then:
geist persona upgrade --mark      # record the shell's HEAD as the new baseline
```

Or run `/persona-upgrade` in an agent session. The skill runs the same
commands, finds the baseline for an older persona, and proposes merges for
"needs merge" files (keeping your edits, adding the template change) for
you to approve.

| Status | Meaning | `upgrade` does |
|---|---|---|
| added | New in the template, missing in the persona | Copies it |
| clean update | Changed in the template; the persona's copy is untouched | Replaces it, keeping managed blocks such as the repo pointers |
| needs merge | Changed in the template, and you edited the persona's copy (or deleted it) | Shows the template's diff; you merge by hand |
| removed | Gone from the template, still in the persona | Nothing; delete it if unused |

The baseline is a shell **commit** (`templateCommit` in `persona.json`), not a
date: commit dates can be set to anything, so a date can't say which
template changes a persona has seen. `upgrade` only moves the baseline once
nothing needs merging, so a pending merge keeps showing up until you
`--mark` it. If the persona is a git repo, commit the result there.

Personas created before `templateCommit` existed have no baseline. Pass
`--since <commit>` once. Don't pick it by date, since commit dates can be
anything: it's the commit in `git log -- templates/persona` whose template
the persona was copied from. The persona-upgrade skill works it out by
checking which candidate explains the persona's differences from today's
template. Without `--since`, `diff` compares the template with the persona
directly and can't tell your edits from template changes.
