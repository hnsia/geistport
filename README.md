# Agent workspace shell

My portable AI-coding workflow in one repo. It holds the skills, subagents,
instructions, MCP definitions, universal knowledge and tooling I use with
Claude Code, Codex and OpenCode, on any machine and for any employer.

It is the **shell**. Each machine adds a **persona**: a local, never-committed
layer holding that employer's repos, knowledge, tasks and secrets. Clone the
shell, create a persona, install, and you're ready to work.

```bash
git clone <this repo> ~/<anywhere> && cd ~/<anywhere>
bin/geist persona init company-a --description "Company A laptop" --git
bin/geist install          # links everything into Claude Code / Codex / OpenCode, and puts geist on your PATH
geist task new my-feature -r some-repo   # then: cd "$(geist task path my-feature)" && claude
```

## Map

| Path | What | Start at |
|---|---|---|
| `AGENTS.md` / `CLAUDE.md` | Instructions for agents started in this folder | [AGENTS.md](AGENTS.md) |
| `GLOSSARY-MAP.md` | Where glossary terms and ADRs are written (workspace vs persona) | [GLOSSARY-MAP.md](GLOSSARY-MAP.md) |
| `docs/` | Philosophy, goals and requirements, architecture, guides, ADRs | [docs/README.md](docs/README.md) |
| `agent/` | Canonical, tool-neutral skills (own and vendored), subagents, instructions, MCP, native-plugin list | [agent/README.md](agent/README.md) |
| `knowledge-base/` | Universal knowledge: standards, glossary, ADRs, docs, wiki | [knowledge-base/README.md](knowledge-base/README.md) |
| `templates/` | Copied to create a persona (`persona/`) or a task (`task/`) | [docs/architecture.md](docs/architecture.md) |
| `cli/`, `bin/geist` | The `geist` CLI (Go, standard library only) and its shim | [docs/guide/cli.md](docs/guide/cli.md) |
| `references/` | Source material this design draws on | [references/README.md](references/README.md) |
| `personas/`, `persona` | **Gitignored.** Local personas, and a link to the active one | [docs/guide/personas.md](docs/guide/personas.md) |
| `.geist/` | **Gitignored.** Install state, generated tool configs, built binary | — |

New here? Follow [docs/onboarding.md](docs/onboarding.md). In short: read [docs/philosophy.md](docs/philosophy.md), then
[docs/guide/getting-started.md](docs/guide/getting-started.md).
