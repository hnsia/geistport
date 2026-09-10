# 0002. Group worktrees by task, outside the main clones

- Status: accepted
- Date: 2026-11-29

## Context

Tasks often span several repos. Sessions started high up (at the home repo
root) can search across other tasks' worktrees of the same repo and edit
the wrong copy. Repos are either nested clones or siblings elsewhere on disk.

## Decision

Main clones (`repos/<repo>` or a sibling path) are storage on the default
branch. Each task gets `work/<task>/code/<repo>` worktrees, wherever the
clone lives. Implementation sessions launch in the task folder.

## Alternatives considered

- Worktrees inside each clone (the Home Repo article's approach): no
  per-task boundary, and multi-repo tasks are scattered.
- Worktrees grouped per repo (`worktrees/<repo>/<branch>`): isolation per
  repo, not per task.
- Git submodules: git's own docs say submodule support with multiple
  worktrees is incomplete.

## Consequences

One folder is one task, and the agent's scope. Siblings behave like nested
repos. Gitignored files must be copied in (`.worktreeinclude`). A branch can
only be checked out in one worktree at a time.
