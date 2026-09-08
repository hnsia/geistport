# Goals and requirements

Everything I've decided so far about what this workspace should be. Use this
page to restart a brainstorming session: it lists what is settled, what is
built, and (in [open-questions.md](open-questions.md)) what is not.

## Goals

- **G1. One personal workflow, everywhere.** Skills, subagents, instructions,
  MCP and knowledge are defined once and work on every machine I use.
- **G2. Works across coding assistants.** Claude Code, Codex and OpenCode
  today. Adding another should mean writing one adapter, not rewriting the workflow.
- **G3. Multi-repo work is natural.** I can plan across many repos (microservices,
  team repos), and implement a change that spans several of them as one task.
- **G4. Employer boundaries are respected.** Company content never ends up
  in my personal repo or on another employer's machine. When I change jobs,
  my workflow comes with me and the old company's material stays behind.
- **G5. Clone and go.** On a new machine: clone the shell, create a persona,
  install, and start working.
- **G6. Learning compounds.** Plans, notes, decisions and session transcripts
  are kept for retrospectives. Generalisable lessons can be promoted into
  the shell safely.
- **G7. Agents stay focused.** Each session gets the context its job needs,
  and no more.

## Non-goals

- Replacing repo-owned docs. Each repo keeps its own AGENTS.md, build/test docs and verification.
- Syncing personas between machines automatically (a persona remote is optional and manual).
- Team distribution. The shell is personal. A team could build its own on the same ideas.
- Managing tool installation or authentication. The tools are assumed installed and logged in.

## Characteristics

| Characteristic | Means |
|---|---|
| Layered | Shell (portable) + persona (local). Persona overrides shell. Repos override both. |
| One-directional | Persona → shell only through reviewed promotion |
| Tool-neutral at the source | `agent/` uses open formats (SKILL.md, markdown, JSON) |
| Progressive disclosure | Short entry points → indexes → pages. Skills load on demand. Pointers split by area past 20 repos. |
| Task-isolated | One folder per task. Implementation sessions launch there. |
| Disposable code, durable record | Worktrees are removed at the end; plans, notes and transcripts are archived |
| Non-destructive | Symlinks and managed blocks only, recorded, reversible |
| Name-agnostic | No hard-coded repo name. Root found via `geist.json` / `$GEIST_SHELL`. |
| Offline-buildable | Go standard library only |

## Requirements and status

✅ built · 🟡 partly · ⬜ not yet

### Layout and layers

| ID | Requirement | Status |
|---|---|---|
| R1 | Shell holds the workflow (`agent/`), universal knowledge (`knowledge-base/`), docs, templates and the CLI | ✅ |
| R2 | Persona holds repos, persona knowledge base, persona agent overrides, `work/`, `archive/`, `persona.env`; gitignored in the shell | ✅ |
| R3 | Personas are created by copying `templates/persona` | ✅ `geist persona init` |
| R4 | Several personas can exist on one machine; one is active (`persona` symlink) | ✅ `geist persona use` |
| R5 | A persona may live outside the shell (`--dir`) and may be its own local git repo (`--git`) | ✅ |
| R6 | Knowledge base split: universal (shell) vs persona; persona wins on conflict | ✅ documented, enforced by instructions |
| R7 | Planning artifacts and steering files have a home that isn't called "specs" | ✅ `work/<task>/` (plan, notes, links) + `knowledge-base/` |
| R8 | Place for MCP configuration | ✅ `agent/mcp/servers.json` (shell) + persona override |

### Multi-tool install

| ID | Requirement | Status |
|---|---|---|
| R10 | One canonical source rendered per tool | ✅ `geist install` |
| R11 | Skills installed for Claude (`~/.claude/skills`), Codex and OpenCode (`~/.agents/skills`) | ✅ symlinks |
| R12 | Subagents rendered to Claude `.md`, Codex `.toml`, OpenCode `.md` | ✅ |
| R13 | Always-on instructions installed as managed blocks (`CLAUDE.md`, `AGENTS.md`) | ✅ |
| R14 | MCP rendered per tool, secrets by `${VAR}` reference only | ✅ Claude via CLI, Codex block, OpenCode JSON merge |
| R15 | Only installs for tools present; never clobbers; reversible | ✅ detection, state file, `geist uninstall` |
| R16 | Permissions and settings per tool | ⬜ manual for now (see open questions) |
| R17 | Hooks per tool | ⬜ |

### Repos and tasks

| ID | Requirement | Status |
|---|---|---|
| R20 | Repo pointers (name, area, path, remote, hint) like the Home Repo "Other Repos" list | ✅ `repos.json` → `geist repos pointers` |
| R21 | Repos can be nested clones (`persona/repos/`) or siblings anywhere on disk | ✅ |
| R22 | Missing repos are cloned on demand | ✅ `geist repos clone`, `geist task new` |
| R23 | Tasks group one worktree per repo under `work/<task>/code/` | ✅ `geist task new/add` |
| R24 | Gitignored files a worktree needs are copied (`.worktreeinclude`) | ✅ |
| R25 | Finishing a task refuses if work is unpushed, removes worktrees, keeps branches, archives artifacts | ✅ `geist task done` |
| R26 | Session transcripts copied into the archive | 🟡 Claude and Codex by content match; OpenCode best-effort |
| R27 | Archive is versioned in the persona (if it's a repo); worktree code is not | ✅ persona `.gitignore` |

### Knowledge and promotion

| ID | Requirement | Status |
|---|---|---|
| R30 | Documented promotion process from persona to shell, with a scrub checklist | ✅ `docs/guide/promotion.md` |
| R31 | Skills for capturing and promoting knowledge | ✅ `knowledge-capture`, `promote-to-shell` |
| R32 | Automated leak check (persona terms in shell diffs) | ⬜ idea: `geist check-leaks` / a pre-commit hook |

### Third-party packages

| ID | Requirement | Status |
|---|---|---|
| R50 | A rule for routing each package: vendor skills, install harness mods natively, persona for company ones | ✅ ADR 0007 |
| R51 | Vendor a subset of a repo's skills at a pinned commit, with dependencies, licence and hashes | ✅ `geist vendor add` |
| R52 | Update vendored skills with a reviewable diff, protecting local edits | ✅ `geist vendor update` |
| R53 | Customise a vendored skill without forking | ✅ an own copy with the same name overrides it |
| R54 | Tell vendored skills from my own | ✅ path, `geist skills list`, `geist vendor list`, symlink targets |
| R55 | Record native plugins so a new machine can reproduce them | ✅ `agent/plugins.json` + `geist plugins sync` (Claude shorthand; explicit commands elsewhere) |
| R56 | Detect a skill arriving by two routes | ✅ `geist doctor` (`provides`) |
| R57 | Glossary/ADR writes go to the right layer, persona by default | ✅ `GLOSSARY-MAP.md` + doc-routing rule (ADR 0008) |

### Docs

| ID | Requirement | Status |
|---|---|---|
| R40 | Philosophy, goals and requirements, architecture, usage guides | ✅ |
| R41 | Each folder has an index README (progressive disclosure) | ✅ |

## Decisions so far

See [adr/](adr/README.md) for context and alternatives. In short:

1. Shell + one persona per context, not a fork per persona and not all personas in one repo.
2. Worktrees grouped per task, outside the main clones.
3. Tool-neutral sources plus an installer, not `.claude/` etc. folders committed as the source.
4. A Go CLI using only the standard library, with a shim that builds on demand.
5. Personas and tasks are created by copying templates.
6. `work/` lives in the persona, never in the shell.
7. Third-party packages: vendor skills, install harness mods natively, never both.
8. Glossary terms and ADRs are routed through `GLOSSARY-MAP.md`, defaulting to the persona.
