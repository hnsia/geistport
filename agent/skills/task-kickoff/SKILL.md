---
name: task-kickoff
description: Start a new piece of work. Creates the task folder and worktrees with `geist task new` and writes the plan before any code changes. Use when I describe a feature, fix or investigation that will change code in one or more repos.
---

# Task kickoff

Goal: a task folder with a plan I've approved, and clean worktrees ready for implementation.

1. **Find the repos.** Read the persona's `AGENTS.md` "Other Repos" pointers
   (the global instructions give the persona path). For each likely repo,
   read its own `AGENTS.md` to confirm it is involved. Don't open code yet
   beyond what you need to decide.
2. **Name the task.** Propose a short kebab-case slug (for example
   `rate-limit-checkout`) and the repo list. Ask me to confirm.
3. **Create it:**
   `geist task new <slug> -r <repo> -r <repo>`
   This creates `work/<date>-<slug>/` with `plan.md`, `notes.md`,
   `links.md`, and a worktree per repo under `code/` on a new branch. If a
   repo is missing from `repos.json`, stop and ask me to add a pointer.
4. **Write `plan.md`** in the task folder: goal, non-goals, the change per
   repo, risks, and how each repo will be verified. Use the plan template
   already in the file. Check the shell and persona knowledge bases for
   standards and ADRs that apply, and link them rather than copying.
5. **Stop for approval.** Show me the plan summary. Don't edit code until I approve.
6. **Hand off.** Tell me to start the implementation session from the task folder:
   `cd <task folder> && claude` (or `codex` / `opencode`). The current
   session may be a planning session started elsewhere.

Rules: one task per folder. Never create worktrees by hand inside `repos/`.
Put scratch findings in `notes.md`, not in chat only.
