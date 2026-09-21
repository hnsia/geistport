# Workspace

The vocabulary of my portable workflow and how I talk about engineering.
Employer-specific terms belong in the persona's `knowledge-base/GLOSSARY.md`.
The format follows Matt Pocock's `domain-modeling` skill (`GLOSSARY-FORMAT.md`,
vendored under `agent/vendor/`): tight definitions, cross-terms in **bold**,
synonyms to avoid listed under _Avoid_.

## Language

**Shell**:
The portable layer of the workspace: my workflow, universal knowledge and tooling, versioned in its own repo.
_Avoid_: home repo (ambiguous with Matt Pocock's single-layer pattern), dotfiles

**Persona**:
The layer for one machine or employer: its repos, domain knowledge, tasks, archives and secrets. Never committed to the **Shell**.
_Avoid_: profile, workspace

**Task folder**:
A folder in a **Persona**'s `work/` holding one piece of work: its plan, notes, links, and one worktree per repo.
_Avoid_: spec folder, ticket folder

**Promotion**:
Rewriting a **Persona** learning without employer details so it can live in the **Shell**.
_Avoid_: sync, copy, export

**Vendored skill**:
A third-party skill copied into the **Shell** (or a **Persona**) at a pinned commit and installed like my own.
_Avoid_: installed skill (that means a tool's own plugin install)

**Native plugin**:
A third-party package installed through a tool's own plugin system and recorded in `agent/plugins.json`.
_Avoid_: extension
