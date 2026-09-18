# Agent workspace: shell

This repo is the **shell**: my portable workflow (skills, subagents,
instructions, MCP definitions, universal knowledge, the `geist` CLI). It never
holds employer-specific content. That lives in the active **persona**
(`persona/` → `personas/<name>/`, gitignored).

## Find things (open the index, then only what you need)

| Need | Look at |
|---|---|
| Why it is built this way | `docs/philosophy.md` |
| Goals, requirements, open questions | `docs/goals-and-requirements.md`, `docs/open-questions.md` |
| Layout, layers, what each tool loads | `docs/architecture.md` |
| How to do X (setup, tasks, personas, promotion, providers, CLI) | `docs/guide/README.md` |
| Universal standards, glossary, ADRs, wiki | `knowledge-base/README.md` |
| This persona's repos, domain knowledge, tasks | `persona/AGENTS.md` |
| Skills and subagents (canonical sources) | `agent/README.md` |
| Third-party skills and plugins | `docs/guide/third-party.md` |
| Where glossary terms and ADRs go | `GLOSSARY-MAP.md` |

## Kinds of session

- **Planning, triage, cross-repo questions:** start here or in `persona/`.
  Read across repos and file issues. Don't implement here.
- **Implementation:** start in a task folder (`persona/work/<task>/`). Use the
  task-kickoff skill to create one.
- **Curating knowledge or the workflow itself:** start here.

## Rules for changes in this repo

1. **Nothing employer-specific is committed here.** No company or repo
   names, internal URLs, domain terms or tokens. Persona knowledge reaches
   the shell only through the promote-to-shell skill (`docs/guide/promotion.md`).
2. **Edit sources, not installed copies.** Change `agent/…`, then run `geist install`.
3. **Progressive disclosure.** Keep entry files short. Put detail in linked
   pages, and add new pages to their folder's index.
4. **No hard-coded name for this repo** in any file. Refer to it as "the
   shell", or find it through `geist.json` or `$GEIST_SHELL`.
5. **Third-party packages** follow ADR 0007: vendor skills (`geist vendor add`),
   install harness mods natively and record them in `agent/plugins.json`, never
   both. Never edit `agent/vendor/`; override in `agent/skills/`.
6. **The CLI** is in `cli/` (Go, standard library only). Run `gofmt` and
   `go vet` before committing. Update `docs/guide/cli.md` when commands change.
