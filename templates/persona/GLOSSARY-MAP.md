# Glossary Map

## Contexts

- [{{PERSONA}}](./knowledge-base/GLOSSARY.md): this persona's domain (systems,
  services, customers, internal terms). ADRs go in `./knowledge-base/adr/`.
  **This is the default** for anything written from a session in this persona.
- Workspace (universal): the shell's `knowledge-base/GLOSSARY.md` (the shell
  path is in the global instructions). Read it for shared vocabulary. Don't
  write to it from here. Use the promote-to-shell skill instead.
- A repo's own `GLOSSARY.md` and `docs/adr/` (in a task's `code/<repo>/`) belong to that repo's team.

## Relationships

- **{{PERSONA}} → Workspace**: persona terms may specialise workspace terms. Here, the persona wins.
