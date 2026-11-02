---
name: task-wrap-up
description: Finish a task. Checks that everything is pushed, captures PR links and flagged learnings, writes task notes, and archives with `geist task done`. Use when I say a task is merged, done or abandoned.
---

# Task wrap-up

1. **State check.** For each `code/<repo>` worktree, run `git status` and
   check for unpushed commits. If anything is uncommitted or unpushed, stop
   and ask me what to do. Never pass `--force` without my explicit OK.
2. **Links.** Fill `links.md` with the PR, issue and design-doc URLs for each
   repo (`gh pr view --json url` helps if `gh` is available).
3. **Task notes.** Append a `## Retrospective` section to `notes.md`: what went
   well, what was slow or confusing, what the agent got wrong, and what to
   change in the workflow. Keep it short and concrete. The retro skill reads
   it later, so record what happened, not fixes.
4. **Capture.** Propose quick captures: learnings I flagged during the task
   ("remember this"), plus learnings from this task that will outlive it.
   Keep only small, self-contained knowledge-base entries that will still
   hold in six months and that the code can't answer: a process or SOP I
   explained, a confirmed gotcha, a term. Show the list and wait for my OK,
   then use the knowledge-capture skill to put each one in the right
   knowledge base. Note in `notes.md` where each one went, so the retro
   skips it.

   Leave to the retro (mention it in the task notes instead): changes to
   skills or instructions, anything that needs evidence from more than this
   task, and repeated corrections.
5. **Archive.** Run `geist task done <task>` from outside the task folder
   (for example from the persona root). It copies session transcripts into
   `sessions/`, removes the worktrees (branches are kept) and moves the
   folder to `archive/`.
6. **Report** where the archive is, and remind me to delete merged branches
   if I want to (`geist task done --delete-branches` does it next time).
7. **Suggest a retro.** Count archived tasks not listed under `Covered:` in
   any `<persona>/retros/*.md` log. Suggest `/retro` in one line with that
   count and anything notable from this task (for example, how often I
   corrected you). Don't run it. I decide when.
