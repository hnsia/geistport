# Architecture decision records (this workspace's design)

| # | Decision | Status |
|---|---|---|
| [0001](0001-shell-and-persona-layers.md) | A portable shell plus one local persona per context | accepted |
| [0002](0002-worktrees-grouped-by-task.md) | Group worktrees by task, outside the main clones | accepted |
| [0003](0003-canonical-sources-and-installer.md) | Tool-neutral sources plus an installer, not committed tool dotfolders | accepted |
| [0004](0004-go-cli-standard-library.md) | A Go CLI using only the standard library, behind a shim | accepted |
| [0005](0005-copy-templates.md) | Create personas and tasks by copying templates | accepted |
| [0006](0006-work-lives-in-persona.md) | `work/` and the archive live in the persona, never the shell | accepted |
| [0007](0007-third-party-packages.md) | Route third-party packages by contents: vendor skills, install harness mods natively | accepted |
| [0008](0008-doc-routing.md) | Route glossary terms and ADRs through `GLOSSARY-MAP.md`, defaulting to the persona | accepted |

New records: copy `knowledge-base/adr/0000-template.md` here as `NNNN-short-title.md` and add a row above.
