# 0007. Route each third-party package by what it contains: vendor it, or install it natively

- Status: accepted
- Date: 2026-11-29

## Context

Open-source agent packages arrive in two forms. Some are plain skill
collections (for example Matt Pocock's `mattpocock/skills`). Others are
*plugins*: bundles with a tool-specific manifest that can add hooks, rules,
commands, model settings and MCP servers (for example Cursor's `pstack`).

Plugins are not portable. Cursor, Claude Code and Codex each have their own
plugin format and marketplace. OpenCode's "plugins" are JS/TS code modules,
a different concept. Cursor's open "Agent Plugins" standard carries only
skills and MCP servers. Rules, commands and hooks stay tool-specific. Only
the SKILL.md parts travel between tools as they are.

I use Claude Code, Codex and OpenCode, and want one workflow across all three.

## Decision

Route each package by what it mostly contains:

| The package is mostly… | Route | Why |
|---|---|---|
| Skills, or skills + MCP (e.g. Matt's skills) | **Vendor it** into the shell (`geist vendor add`), and `geist install` puts it in all three tools | Behaves the same everywhere, and every update is a reviewable diff |
| A harness mod (hooks, rules, commands, model routing, setup scripts), e.g. pstack | **Install natively** through each supported tool's plugin system, recorded in `agent/plugins.json` | Hooks and rules mean different things in each tool, so porting them by hand breaks easily |
| Company-specific | Either route, but recorded in the **persona** (`geist vendor add --persona`, persona `agent/plugins.json`) | Keeps employer material out of the shell |

Rules that go with it:

1. **One route per package.** Never vendor a package *and* install its plugin.
   That gives every skill twice. `geist doctor` flags overlaps using `provides` in `plugins.json`.
2. **Every third-party package is recorded in the shell or persona**,
   including native ones: vendored ones in `agent/vendor.lock.json`, native
   ones in `agent/plugins.json`. A new machine is reproduced with
   `geist install` and `geist plugins sync`.
3. **Convention:** anything that can be expressed as skills, subagents,
   instructions or MCP goes through `agent/` and `geist install`. Native
   plugins are the declared exception, for packages whose value lies in
   tool-specific parts.
4. **A subset is fine.** Vendor only the skills you want (`--skill a,b`).
   Skills they call by name come along automatically.
5. **Never edit vendored files.** Customise by copying a skill to
   `agent/skills/<name>/` (same name). Precedence is shell vendored < shell
   own < persona vendored < persona own.
6. **Keep upstream names.** No prefixes: skills call each other by name
   (`grill-with-docs` calls `grilling` and `domain-modeling`).
7. **Read before you install.** Plugins and skills can run code. Vendoring
   puts every upstream change in a diff you review before `geist install`.

## Alternatives considered

- **Only native plugins:** one install per tool, nothing in Codex or
  OpenCode for Claude-only plugins, and invisible to the shell.
- **Port everything into `agent/`:** hooks, rules and model routing have no
  shared format. A hand-port breaks on every upstream change.
- **Tools like `npx skills add`:** they copy per project or per tool, not into one central source.

## Consequences

Vendored skills are pinned and need `geist vendor update` to move forward.
Native plugins update through their tool, outside the shell's history.
Package origin is visible from the path (`agent/vendor/<source>/`), from
`geist skills list`, and from where each installed symlink points.
