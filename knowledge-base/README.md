# Knowledge base (shell layer: universal)

Knowledge I'd take to any job. Company-specific knowledge lives in the
persona's own `knowledge-base/` (same layout plus `systems/`). Where the two
conflict in a persona context, **the persona wins**.

> Test for this folder: *would I take this to my next company?* If not, it
> belongs in the persona. Anything moving from persona to shell goes through
> the promotion process ([docs/guide/promotion.md](../docs/guide/promotion.md)).

| Folder | Holds | Index |
|---|---|---|
| `standards/` | Rules I follow by default: coding, review, git, testing | [standards/README.md](standards/README.md) |
| `GLOSSARY.md` | The vocabulary of my workflow and engineering, in domain-modeling format | [GLOSSARY.md](GLOSSARY.md) |
| `adr/` | My cross-cutting engineering decisions (not about this repo's own design; those are in `docs/adr/`) | [adr/README.md](adr/README.md) |
| `docs/` | Guides and explanations I wrote | [docs/README.md](docs/README.md) |
| `wiki/` | Everything else worth keeping: notes, tool tips, patterns | [wiki/README.md](wiki/README.md) |

Which glossary and ADR folder to write to is decided by [../GLOSSARY-MAP.md](../GLOSSARY-MAP.md). When unsure, use the persona.

Rules for agents: read an index before opening pages. Add new pages to the
index. Prefer updating a page over creating a near-duplicate.
