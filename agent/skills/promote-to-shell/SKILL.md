---
name: promote-to-shell
description: Move a generalisable learning from the persona (company/machine-specific) layer into the portable shell, rewritten without any employer details. Use when I ask to promote, generalise or "take this with me", or to review promote candidates.
---

# Promote persona knowledge to the shell

Promotion is the only path from persona to shell. It is deliberate,
one item at a time, and always a **rewrite**, never a copy. The full
procedure and examples are in `<shell>/docs/guide/promotion.md`. Read it the
first time you use this skill in a session.

## Steps

1. **Collect candidates.** Search the persona knowledge base and archived
   task notes for `promote: candidate`, or take the item I named. List them
   with one line each. I pick which to promote.
2. **Generalise.** For each item, write a new version that keeps the
   transferable lesson and drops the context:
   - Remove company, product, team, customer and people names, internal
     URLs and hostnames, repo and service names, ticket IDs, metrics and
     dates that identify the employer.
   - Replace specifics with neutral examples (`service A`, `orders`, `example.com`).
   - Keep it if it would still make sense at a different company.
3. **Scrub check.** Run the checklist in `docs/guide/promotion.md`. Also grep
   the draft for every term in the persona `GLOSSARY.md`, every repo name in
   `repos.json`, and the persona name. Any hit blocks the promotion until
   it's removed.
4. **Place it.** Put it in the shell's `knowledge-base/` using the
   knowledge-capture folder rules, or in `agent/skills/` if it's a reusable
   procedure. Update the folder index.
5. **Show me the diff and wait for approval.** I review every promotion
   myself. Never commit to the shell without my approval.
6. **Mark the source.** Change the persona marker to
   `<!-- promoted: <shell path> on <date> -->` so the item isn't proposed again.

Never move files, and never let a symlink or include point from the shell into the persona.
