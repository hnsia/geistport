# Daily workflow

## Plan (wide view)

Start a session in the persona (`cd persona && claude`) or the shell root for:
triage, "where does X live", cross-repo design, filing issues. These sessions
can read every repo pointer. They don't implement.

## Design sessions (grill)

Before planning something non-trivial, stress-test it with `/grill-me` (no
files written), or `/grill-with-docs` to capture glossary terms and ADRs as
you go. Terms and ADRs are routed by `GLOSSARY-MAP.md`: universal items go
to the shell, employer items (the default when unsure) to the persona.

## Start a task

Ask the agent to use **task-kickoff**, or do it yourself:

```bash
geist task new rate-limit-checkout -r api -r gateway
cd "$(geist task path rate-limit-checkout)"
```

That creates `persona/work/<date>-rate-limit-checkout/`:

- `plan.md`, `notes.md`, `links.md`, `task.json`
- `AGENTS.md`/`CLAUDE.md` scoping the session to this task, with the repo list
- `code/api`, `code/gateway`: worktrees on branch `rate-limit-checkout`
  (plus your `branchPrefix`), from `origin/<default>`, with `.worktreeinclude`
  files copied

Add a repo later with `geist task add rate-limit-checkout -r web`.

## Implement (narrow view)

Start the agent **in the task folder** (`claude`, `codex` or `opencode`).
It sees the plan and only this task's code. Write the plan first and get it
approved, then implement. Keep `notes.md` current. Use the `reviewer` and
`explorer` subagents to keep the main context small.

Parallel attempts inside one repo: Claude's `--worktree` or subagent
worktrees are fine for short experiments. The task worktree stays the main line.

## Verify

Use **verify-change**. It runs each repo's own verification (its skill or
AGENTS.md section), then generic checks against the plan. When a repo's
verification was hard to work out, write it into that repo's docs.

## Finish

Use **task-wrap-up**: links into `links.md`, retro into `notes.md`,
learnings through **knowledge-capture**, then:

```bash
geist task done rate-limit-checkout          # refuses if anything is uncommitted or unpushed
geist task done rate-limit-checkout --delete-branches   # also delete local task branches
```

The worktrees are removed, branches are kept (unless you asked otherwise),
session transcripts are copied into `sessions/`, and the folder moves to
`persona/archive/`. If the persona is a git repo, commit the archive there.

## Housekeeping

- `geist task list`: active and archived tasks.
- `geist doctor` after pulling shell changes; `geist install` after changing `agent/`.
- Commit shell changes (workflow, universal knowledge) to the shell. Commit
  persona changes to the persona. Never cross them.
