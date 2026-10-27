# Onboarding: how to learn this repo

About 30 minutes of reading, then about 15 minutes of hands-on setup.

## How it works, in five lines

1. **Shell** (this repo) = my portable workflow: `agent/` (skills, subagents,
   instructions, MCP, vendored skills), `knowledge-base/`, `templates/`, the `geist` CLI.
2. **Persona** (`personas/<name>/`, gitignored, linked as `persona`) = one
   machine or employer: repos, domain knowledge, tasks, archive, secrets.
3. **`geist install`** renders `agent/` (shell + persona) into Claude Code, Codex
   and OpenCode: symlinks, managed blocks, MCP. It's reversible with `geist uninstall`.
4. **Tasks:** `geist task new` makes `persona/work/<task>/` with a plan and one
   worktree per repo. Start the agent *in that folder*. `geist task done` archives it.
5. **Knowledge flows one way:** persona → shell only through promotion. Doc
   writes are routed by `GLOSSARY-MAP.md` (when unsure, persona).

## Reading order

| # | Read | You'll know |
|---|---|---|
| 1 | [README.md](../README.md) | What's where (the map) |
| 2 | [philosophy.md](philosophy.md) | Why: the principles, and how this differs from Matt's Home Repo |
| 3 | [architecture.md](architecture.md) | Layouts, precedence, what each tool loads from where |
| 4 | [guide/getting-started.md](guide/getting-started.md) | Setting up a machine (then do it, see below) |
| 5 | [guide/daily-workflow.md](guide/daily-workflow.md) | Design (grill), plan, task, verify, finish |
| 6 | [guide/personas.md](guide/personas.md) | Personas, and job changes |
| 7 | [guide/third-party.md](guide/third-party.md) | Vendoring skills vs native plugins |
| 8 | [guide/promotion.md](guide/promotion.md) | Moving a learning from persona to shell safely |
| — | [guide/cli.md](guide/cli.md), [guide/providers.md](guide/providers.md) | Reference: look things up as needed |
| — | [adr/](adr/README.md) | The reasoning behind each decision |
| — | [goals-and-requirements.md](goals-and-requirements.md), [open-questions.md](open-questions.md) | What's built, what isn't: start here when brainstorming |

Agents don't follow this order. They start at `AGENTS.md`, which points to indexes, which point to pages.

## Hands-on (in this order)

```bash
bin/geist doctor                                # what's missing
bin/geist persona init personal --git           # or company-a on a work laptop
cp persona/persona.env.example persona/persona.env
bin/geist skills list                           # own vs vendored skills
bin/geist install --dry-run && bin/geist install   # also links geist onto your PATH
geist doctor                                    # from here on, plain `geist` works
cd persona && claude                            # then ask it to run the persona-onboarding skill
```

Then try a real task: `geist task new try-it -r <repo>`, `cd` into it, start
your agent, and use task-kickoff → verify-change → task-wrap-up.
