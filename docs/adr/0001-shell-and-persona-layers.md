# 0001. A portable shell plus one local persona per context

- Status: accepted
- Date: 2026-11-29

## Context

I use the same workflow on a personal machine and on employer laptops, and I
will change employers. Employer material (code knowledge, domain terms,
plans, transcripts) must not end up in my personal repo or on another
employer's machine. Workflow improvements must reach every machine.

## Decision

The **shell** repo holds only portable material. Each machine has one or more
**personas** (`personas/<name>/`, gitignored in the shell, optionally its own
local repo) created from `templates/persona`. The persona overrides the shell.
Content moves from persona to shell only by reviewed promotion.

## Alternatives considered

- **Fork the shell per persona:** company and workflow commits share one
  history, so pushing improvements upstream leaks company content.
- **All personas in one repo:** company material in a personal repo, and on every machine.
- **One shared team Home Repo:** good for a team, but not portable across employers.

## Consequences

Shell improvements are a `git pull`. Personas are isolated by construction.
There are two knowledge bases with a precedence rule. Promotion needs discipline,
which is helped by the skill and a future leak check.
