---
name: persona-upgrade
description: Bring shell template changes into the active persona. Applies safe changes with the geist CLI and merges files I edited, with my approval.
disable-model-invocation: true
---

# Persona upgrade

`geist persona` does the mechanical part: finding what changed and applying
what is safe. This skill adds judgment where the CLI stops: merging files I
edited, and deciding about removed files. `geist persona diff -h` explains
the statuses.

## 1. Find the baseline

Run `geist persona diff --name-only`. If it reports a baseline, go to step 2.

Without one, find it. Commit dates in the shell can't be trusted, so don't
pick by date. The baseline is the template commit that explains the
persona's differences from today's template:

1. `geist persona diff --name-only` (no baseline) lists every file where the
   persona differs from today's template. Call that set D.
2. For each commit C in `git log --format=%h -- templates/persona` (run in
   the shell):
   - `git diff --name-only C -- templates/persona` lists the files the
     template changed since C. Files in D that are not in that list are
     **unexplained**: the template didn't change them, yet the persona differs.
   - `geist persona diff --since C --name-only`: each "needs merge" entry is
     also unexplained.
3. The baseline is the commit with the fewest unexplained files. On a tie,
   take the newest. A count above zero usually means files I edited.

Show me each candidate with its count, and use `--since <commit>` from here
on once I confirm.

## 2. Apply the safe changes

Run `geist persona upgrade --dry-run` (plus `--since` if needed) and show me
the plan. After my OK, run it without `--dry-run`. It copies added files and
applies clean updates. If nothing needs merging, it records the baseline and
you can skip to step 5.

## 3. Merge the edited files

For each "needs merge" file, read the template's diff (in the upgrade
output, or `geist persona diff`) and the persona's current file. Work out
what the template change is for and what my edits are for. Propose a merged
version that keeps my edits and adds the template change. When they
conflict, show both and ask me.

Leave content inside `geist:` managed blocks alone; geist regenerates it. A
file I deleted stays deleted unless I ask for it back.

Apply each merge only after I approve it.

## 4. Decide removed files

For each "removed" file, search the persona for references to it. Suggest
keeping or deleting it, with the reason. Delete only what I approve.

## 5. Finish

Done when no "needs merge" entry is left unresolved. Then:

1. Run `geist persona upgrade --mark` (it records the shell's HEAD as the baseline).
2. Run `geist doctor`; expect "persona is up to date with templates/persona".
3. If the persona is a git repo, show `git status` there and offer to commit
   (`chore: upgrade persona template`).

Report what was added, updated, merged and removed.
