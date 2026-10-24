# Promotion: persona → shell

Promotion is the **only** way content moves from a persona into the shell.
It is a rewrite, not a copy, and I review every item.

## When

- During **task-wrap-up**, when a learning would help at any company.
- When an item is marked `<!-- promote: candidate -->` (the knowledge-capture skill adds this marker).
- Periodically: ask the agent to "review promote candidates".

## How (the promote-to-shell skill follows this)

1. **Pick** one candidate. Small and specific beats big and vague.
2. **Generalise.** Keep the transferable lesson, and drop:
   - company, product, team, customer and people names
   - repo and service names, internal hostnames and URLs, ticket IDs
   - numbers, dates and incidents that identify the employer
   - code copied from employer repos. Write a fresh, minimal example instead
3. **Scrub check:** every box must be ticked.
   - [ ] No term from the persona `knowledge-base/GLOSSARY.md` appears
   - [ ] No repo name from `repos.json`, and not the persona name
   - [ ] No internal domain, host, IP, email address or ticket key
   - [ ] No code or config copied verbatim from employer repos
   - [ ] It would still make sense to someone at a different company
4. **Place** it in the shell: `knowledge-base/<folder>/`, or `agent/skills/` if
   it's a reusable procedure. Update that folder's index.
5. **Review** the diff yourself and commit it to the shell.
6. **Mark the source:** replace the marker with `<!-- promoted: <shell path> on <date> -->`.

## Examples

| Persona note | Promoted version |
|---|---|
| "payments-api's `/v2/charge` times out under Acme's Black Friday load; we added a queue in front" | `wiki/backpressure.md`: "Synchronous charge endpoints should queue under burst load; symptoms, trade-offs, a minimal pattern" |
| "At Acme, PR titles use `[JIRA-123]`" | Not promoted: it's a company convention. It stays in the persona standards |
| A persona skill that wraps Acme's deploy CLI | Promote only the *procedure* (for example "canary, then watch metrics, then roll back on threshold"), as a generic skill with the tool calls left as placeholders |

## What never moves

Secrets, transcripts, task archives, systems docs, glossaries, and anything
under an NDA or a confidentiality clause.
