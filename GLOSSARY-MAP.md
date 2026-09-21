# Glossary Map

This workspace has two knowledge layers, and each has its own glossary and
ADRs. Before writing a term or a decision, pick the context with one
question: **would I take this to my next company?**

- **No**, or **unsure**: use the **Persona** context. A misplaced universal
  item can be promoted later. A misplaced company item in the Shell is a leak.
- **Yes**, and it doesn't mention an employer's systems, repos, people or domain: use the **Workspace** context.

Say which file you are about to write before writing it.

## Contexts

- [Workspace](./knowledge-base/GLOSSARY.md): my portable workflow and engineering
  vocabulary. ADRs about this workspace's own design go in `./docs/adr/`.
  Cross-cutting engineering decisions go in `./knowledge-base/adr/`.
- [Persona](./persona/knowledge-base/GLOSSARY.md): the active persona's domain:
  the employer's systems, services, customers and internal terms. ADRs go in
  `./persona/knowledge-base/adr/`.
- A repo's own `GLOSSARY.md` and `docs/adr/` (inside a task's `code/<repo>/`)
  are for terms and decisions the repo's team owns. Only write there as part of work on that repo.

## Relationships

- **Persona → Workspace**: persona terms may specialise workspace terms. Inside persona work, the persona wins.
- **Workspace ← Persona**: only through promotion (`docs/guide/promotion.md`), never by writing directly.
