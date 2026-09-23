# Knowledge base (persona layer: {{PERSONA}})

Knowledge that only makes sense for this employer or machine. It **overrides**
the shell's universal knowledge base where they conflict.

| Folder | Holds | Index |
|---|---|---|
| `GLOSSARY.md` | Domain terms, internal acronyms, service names | [GLOSSARY.md](GLOSSARY.md) |
| `systems/` | How this employer's systems and repos work, plus per-repo notes not yet upstreamed | [systems/README.md](systems/README.md) |
| `standards/` | This employer's conventions where they differ from mine | [standards/README.md](standards/README.md) |
| `adr/` | Decisions about this employer's systems | [adr/README.md](adr/README.md) |
| `docs/` | Runbooks, onboarding notes, guides | [docs/README.md](docs/README.md) |
| `wiki/` | Everything else | [wiki/README.md](wiki/README.md) |
| `repos/` | Generated per-area repo pointers once there are more than 20 repos (`geist repos pointers`) | — |

Mark anything that could be generalised with `<!-- promote: candidate -->` as
its first line. The promote-to-shell skill will propose it later.
