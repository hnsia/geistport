# Architecture

## Layers and precedence

```
repo's own AGENTS.md / CLAUDE.md        ← highest: the repo owns its truth
persona  (personas/<name>/)             ← this employer / machine
shell    (this repo)                    ← my portable defaults
tool defaults
```

Content flows **down** to sessions through loading rules and installs.
Content flows **up** (persona → shell) only by promotion ([guide/promotion.md](guide/promotion.md)).

## Layout

```
<shell>/                                  versioned, portable
├── AGENTS.md, CLAUDE.md                  agent entry point (CLAUDE.md = "@AGENTS.md")
├── GLOSSARY-MAP.md                       where glossary terms and ADRs go (workspace vs persona)
├── geist.json                            root marker + settings (personasDir, activePersonaLink)
├── agent/                                canonical, tool-neutral sources
│   ├── instructions/global.md            always-on instructions (template)
│   ├── skills/<name>/SKILL.md            my own skills
│   ├── vendor/<source>/<name>/           third-party skills, pinned (geist vendor)
│   ├── vendor.lock.json                  repo, commit, licence and hash per vendored skill
│   ├── plugins.json                      native plugins to install per tool (geist plugins sync)
│   ├── agents/<name>.md                  subagents
│   ├── mcp/servers.json
│   ├── hooks/                            (not installed yet)
│   └── providers/<tool>/                 per-tool notes + provider.json
├── knowledge-base/                       universal: standards/ GLOSSARY.md adr/ docs/ wiki/
├── templates/persona/                    copied by `geist persona init`
├── templates/task/                       copied by `geist task new`
├── docs/                                 this documentation
├── cli/, bin/geist                       the CLI and its shim
├── references/                           source material
├── personas/<name>/                      GITIGNORED: one folder (or link) per persona
├── persona -> personas/<active>          GITIGNORED: the active persona
└── .geist/                               GITIGNORED: state.json, generated/, bin/
```

```
<persona>/                                local; optionally its own git repo
├── AGENTS.md, CLAUDE.md                  persona instructions + generated "Other Repos" block
├── GLOSSARY-MAP.md                       persona is the default doc context
├── persona.json                          name, description, branchPrefix, templateCommit
├── repos.json                            repo pointers
├── persona.env                           secrets (never committed)
├── agent/                                overrides: skills/ vendor/ agents/ mcp/ plugins.json instructions/persona.md
├── knowledge-base/                       GLOSSARY.md systems/ standards/ adr/ docs/ wiki/ [repos/]
├── repos/<repo>/                         main clones (not committed)
├── work/<date>-<slug>/                   active tasks
│   ├── AGENTS.md, CLAUDE.md              task scope + generated repo list
│   ├── plan.md notes.md links.md task.json
│   └── code/<repo>/                      git worktrees (not committed)
├── archive/<date>-<slug>/                finished tasks (+ sessions/<tool>/…)
└── retros/                               retro logs, watchlist.md, backlog.md (retro skill)
```

Sibling repos (outside the persona) are just pointers with an absolute or
`~/` path. Their task worktrees are still created under `work/<task>/code/`,
so in day-to-day work siblings behave exactly like nested repos.

## Install: what goes where

`geist install` links the `geist` command into `~/.local/bin` (or
`$GEIST_BIN_DIR`), then reads the shell and active persona `agent/` folders (the
persona overrides by name) and, for each tool on PATH:

| Source | Claude Code | Codex | OpenCode |
|---|---|---|---|
| `instructions/global.md` (+ persona `instructions/persona.md`) | block in `~/.claude/CLAUDE.md` | block in `~/.codex/AGENTS.md` | block in `~/.config/opencode/AGENTS.md` |
| `skills/<name>/` | link `~/.claude/skills/<name>` | link `~/.agents/skills/<name>` | (reads `~/.agents/skills` and `~/.claude/skills`) |
| `agents/<name>.md` | generated `.md` → `~/.claude/agents/` | generated `.toml` → `~/.codex/agents/` | generated `.md` → `~/.config/opencode/agents/` |
| `mcp/servers.json` | `claude mcp add-json -s user` | block in `~/.codex/config.toml` | merged into `opencode.json` |

Skills resolve in this order (later wins): shell vendored, shell own,
persona vendored, persona own. Native plugins (`agent/plugins.json`) are not
rendered; `geist plugins sync` replays their install commands ([guide/third-party.md](guide/third-party.md)).

Each tool's own location variables are respected (`CLAUDE_CONFIG_DIR`,
`CODEX_HOME`, `XDG_CONFIG_HOME`). Every link, block and MCP entry is
recorded in `.geist/state.json`. A re-install removes what is no longer
wanted, and `geist uninstall` removes everything. Per-tool detail is in
[guide/providers.md](guide/providers.md).

## What a session sees, by launch location

| Launch in | Claude Code | Codex | OpenCode |
|---|---|---|---|
| `<shell>/` | shell `CLAUDE.md` + global block | global + shell `AGENTS.md` | global + shell `AGENTS.md` |
| `<persona>/` | persona + shell (as parent, if nested) + global | global + files from the git root down | similar to Codex |
| `<persona>/work/<task>/` (**implementation**) | task + persona + shell + global; repo `CLAUDE.md` when it reads files in `code/<repo>` | global + git-root-down chain (task, persona, and shell if it's the root) | similar |
| `<task>/code/<repo>/` | repo + task + persona + shell + global | global + repo only (the worktree is its own git root) | global + repo |

Prefer launching in the task folder: every tool then gets the task scope,
and Codex's `workspace-write` sandbox confines edits to that task.

## Flows

**New machine:** clone shell → `geist persona init` → fill `repos.json` → `geist repos pointers`
→ `geist install` → `eval "$(geist env)"` in your shell profile.

**Task:** `geist task new <slug> -r a -r b` → plan in `plan.md` → implement in
`code/*` from a session in the task folder → verify-change → PRs →
task-wrap-up → `geist task done` (checks pushed, copies sessions, removes
worktrees, archives).

**Promotion:** mark a persona item `promote: candidate` → promote-to-shell
skill rewrites it without employer details → scrub check → my review →
commit to the shell.

**Job change:** new laptop → clone the shell → `geist persona init company-b`.
The old persona stays with the old company, archived or deleted per policy.
