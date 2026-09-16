# 0008. Route glossary terms and ADRs through GLOSSARY-MAP.md, defaulting to the persona

- Status: accepted
- Date: 2026-11-29

## Context

Skills like `grill-with-docs` and `domain-modeling` write a `GLOSSARY.md` and
ADRs as a design is discussed. When a session starts at the shell root, one
discussion can produce both universal items (about my workflow) and
employer items (about a company's systems). These belong in different layers.

`domain-modeling` already supports multiple contexts: a root
`GLOSSARY-MAP.md` lists them, and the skill infers the right one per topic
(or asks).

## Decision

- The shell root has a `GLOSSARY-MAP.md` with two contexts. **Workspace**
  (`knowledge-base/GLOSSARY.md`; ADRs in `docs/adr/` for this workspace's
  design, `knowledge-base/adr/` for cross-cutting decisions) and **Persona**
  (`persona/knowledge-base/GLOSSARY.md` and `adr/`, through the active-persona link).
- Each persona has its own `GLOSSARY-MAP.md` with the persona as the default context.
- The global instructions add a doc-routing rule: choose by *"would I take
  this to my next company?"*. **When unsure, use the persona.** State the path before writing.
- Glossaries are named `GLOSSARY.md` and follow the `domain-modeling` format.

## Why default to the persona

A universal item filed in the persona costs little: it can be promoted
later. A company item filed in the shell is a leak.

## Consequences

The decision is made per item, not per session. Sessions can start anywhere.
The map references `persona/` (the gitignored active link), so it contains
no employer names.
