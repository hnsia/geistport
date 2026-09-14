# 0006. `work/` and the archive live in the persona, never the shell

- Status: accepted
- Date: 2026-11-29

## Context

Plans, notes and transcripts describe employer work. They matter on that
machine, not on others, and may be confidential.

## Decision

`work/` and `archive/` exist only in the persona. Task plans, notes, links
and transcripts can be versioned in the persona's own repo. Worktree code is
never versioned there; it lives in the repos' remotes.

## Consequences

The shell stays clean and portable. Retrospectives work per persona. A
cross-persona retro would need promotion of the learnings, not the archives.
