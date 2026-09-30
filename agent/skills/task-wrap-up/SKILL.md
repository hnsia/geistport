---
name: task-wrap-up
description: Finish a task. Checks that everything is pushed, captures PR links and learnings, archives with `geist task done`, and drafts a short retrospective. Use when I say a task is merged, done or abandoned.
---

# Task wrap-up

1. **State check.** For each `code/<repo>` worktree, run `git status` and
   check for unpushed commits. If anything is uncommitted or unpushed, stop
   and ask me what to do. Never pass `--force` without my explicit OK.
2. **Links.** Fill `links.md` with the PR, issue and design-doc URLs for each
   repo (`gh pr view --json url` helps if `gh` is available).
3. **Retro.** Append a `## Retrospective` section to `notes.md`: what went
   well, what was slow or confusing, what the agent got wrong, and what to
   change in the workflow. Keep it short and concrete.
4. **Capture.** For each learning that will outlive the task, use the
   knowledge-capture skill to put it in the right knowledge base. Note in
   `notes.md` where each one went.
5. **Archive.** Run `geist task done <task>` from outside the task folder
   (for example from the persona root). It copies session transcripts into
   `sessions/`, removes the worktrees (branches are kept) and moves the
   folder to `archive/`.
6. **Report** where the archive is, and remind me to delete merged branches
   if I want to (`geist task done --delete-branches` does it next time).
