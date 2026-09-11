# 0003. Tool-neutral sources plus an installer, not committed tool dotfolders

- Status: accepted
- Date: 2026-11-29

## Context

Claude Code, Codex and OpenCode each use different folders and formats.
Committing `.claude/`, `.codex/` and `.opencode/` to the shell root would make
them live project config for sessions started there (duplicates and
shadowing), and some tools read each other's folders.

## Decision

Keep canonical sources in plain folders (`agent/skills`, `agent/agents`,
`agent/mcp`, `agent/instructions`). `geist install` renders and links them into
each tool's *user-level* locations, through symlinks it records and
managed blocks, and removes what is no longer wanted.

## Alternatives considered

- Per-tool dotfolders as the source: duplicated content, drift.
- Only project-level files in the shell (the Home Repo approach): breaks for
  sessions inside worktrees, which are their own git roots for Codex and OpenCode.
- A dotfiles manager (chezmoi, stow): fine for files, but doesn't render
  formats (subagent TOML, MCP per tool).

## Consequences

`geist install` must run after source changes (skills are symlinked, so their
edits are live). The installer knows each tool's paths and formats, so adding
a tool means writing an adapter.
