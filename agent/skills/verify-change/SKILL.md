---
name: verify-change
description: Verify a code change before calling it done. Runs the repo's own verification first, then generic checks against the plan. Use after implementing a change, before committing or opening a PR, or when I ask whether something works.
---

# Verify a change

This skill is the *protocol*. Each repo defines the *commands*.

## 1. Repo-specific verification (the repo decides)

For each repo touched (`code/<repo>` in a task folder), look in this order and use the first that exists:

1. A verification skill in the repo (`.claude/skills/*verify*`, `.agents/skills/*verify*`).
2. A "Verify", "Testing" or "Development" section in the repo's `AGENTS.md` or `CLAUDE.md`.
3. Persona notes for the repo: `<persona>/knowledge-base/systems/<repo>.md`.
4. Conventional entry points: `make test`, the `package.json` scripts, `go test ./...`, `pytest`, and so on. Say that you are guessing.

Run what you found: build, lint and typecheck, unit tests, and anything
end-to-end the repo documents. Report each command and its result. If
something can't run here (missing service, credentials), say so plainly.
Don't skip it silently.

## 2. Generic checks (always)

- **Against the plan:** reread `plan.md`. Is every planned change done, and
  is there nothing unplanned? List any deviation.
- **Diff review:** `git diff <base>...HEAD` in each worktree. Look for debug
  output, commented-out code, stray files, secrets, and unrelated formatting churn.
- **Tests:** new behaviour has a test, or there's a stated reason it doesn't.
- **Standards:** check the persona's standards, then the shell's (`knowledge-base/standards/`).
- **Docs:** update the repo docs or ADRs if behaviour or decisions changed.

## 3. Report

Give a short pass/fail table per repo. Then list open issues, and write
anything worth keeping into the task's `notes.md`.

If verification for a repo was hard to work out, offer to write it into
that repo's own `AGENTS.md` (or a persona systems note), so next time is
quicker.
