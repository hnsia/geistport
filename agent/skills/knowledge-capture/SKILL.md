---
name: knowledge-capture
description: Save a durable learning (a convention, a gotcha, a domain term, a decision, a how-it-works note) into the right knowledge base and folder. Use when I say "remember this", "write this down", or when a task produced knowledge worth keeping.
---

# Knowledge capture

## 1. Pick the layer (one question)

> **Would I take this with me to my next company?**

The contexts are listed in `GLOSSARY-MAP.md` (at the shell root and the persona root).

- **No, or unsure:** the **persona**, at `<persona>/knowledge-base/`. This
  covers anything mentioning this employer's systems, repos, people,
  customers or domain terms, or anything confidential.
- **Yes, and it came from persona work:** still the **persona**, marked
  `promote: candidate` (see below). It reaches the shell only through promote-to-shell.
- **Yes, and written outside any employer context** (my own standards, tool
  tips, this workspace's design): the shell's `knowledge-base/`, or
  `docs/adr/` for decisions about this workspace.
- **Only true for one repo** (how to build, test or run it, or its
  architecture): suggest putting it in **that repo's own docs/AGENTS.md** so
  the team benefits. If that isn't possible, use `<persona>/knowledge-base/systems/<repo>.md`.

Always say which file you are writing to before writing it.

## 2. Pick the folder

Read the layer's `knowledge-base/README.md` for the current layout. The defaults are:

| Kind | Folder |
|---|---|
| Rule we follow ("always X") | `standards/` |
| A term and its meaning | `GLOSSARY.md` (format: `**Term**:` definition, `_Avoid_:` synonyms) |
| A decision with context and alternatives | `adr/NNNN-title.md`, from `adr/0000-template.md` |
| How a system works (persona only) | `systems/<name>.md` |
| Explanation, guide, how-to | `docs/` (shell) or `systems/`/`docs/` (persona) |
| Anything else worth keeping | `wiki/<topic>.md` |

## 3. Write it

- Put it in an existing page if one fits. Don't create near-duplicates.
- Lead with the one-sentence takeaway, then detail.
- Add a link from the folder's README index if you created a page
  (progressive disclosure: indexes stay short, pages hold the detail).
- For persona items that could be generalised, add this as the first line:
  `<!-- promote: candidate -->`. The promote-to-shell skill looks for it.

## 4. Confirm

Tell me the path you wrote, and show a short diff.
