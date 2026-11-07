# geist CLI reference

`bin/geist` is a shim: it builds `cli/` with Go when the sources are newer than
`.geist/bin/geist`, and otherwise runs a prebuilt binary. The shell root is found
from `$GEIST_SHELL`, then by walking up from the current folder to `geist.json`,
then from the binary's location.

Flags and arguments can be given in any order.

## persona

| Command | Does |
|---|---|
| `geist persona init <name> [--dir PATH] [--description TEXT] [--git] [--no-use]` | Copy `templates/persona`, write `persona.json` (including `templateCommit`, the shell commit it was copied from), generate the empty "Other Repos" block, optionally `git init` and commit, and make it active |
| `geist persona use <name>` | Point `persona` at `personas/<name>` (then run `geist install`) |
| `geist persona list` | List personas; `*` marks the active one |
| `geist persona path [name]` | Print a persona's absolute path |
| `geist persona diff [name] [--since COMMIT] [--name-only]` | List what changed in `templates/persona` since the persona's `templateCommit` (or `--since`), rendered with the persona's values, as added, clean update, needs merge or removed, with diffs |
| `geist persona upgrade [name] [--since COMMIT] [--dry-run] [--mark]` | Copy added files and apply clean updates (managed blocks such as the repo pointers are kept). Records the shell's HEAD as the new baseline once nothing needs merging. `--mark` only records the baseline |

`$GEIST_PERSONA` (a name or a path) overrides the active link for one command.

## install / uninstall

| Command | Does |
|---|---|
| `geist install [--dry-run] [--tools claude,codex,opencode] [--skip-mcp] [--no-bin]` | Link `geist` onto your PATH, render and link skills, subagents, instructions and MCP for each tool; prune what is no longer wanted |
| `geist uninstall [--dry-run]` | Remove every link, block and MCP entry recorded in `.geist/state.json` |

Safety: an existing file, or a symlink geist didn't create, is never replaced;
it is reported as "left alone". Edits to other files happen only between
`geist:<id>` markers. `opencode.json` is backed up once to `opencode.json.geist-backup`.

PATH: install links `bin/geist` as `geist` in `$GEIST_BIN_DIR`, else
`$XDG_BIN_HOME`, else `~/.local/bin`, and warns if that folder is not on
`PATH`. The shim follows the link back to the shell, so it works from
anywhere. `--no-bin` skips the link (and removes one made earlier).

## vendor (third-party skills)

| Command | Does |
|---|---|
| `geist vendor add <repo> --skill a,b [--all] [--list] [--ref REF] [--path DIR] [--as NAME] [--no-deps] [--force] [--persona]` | Fetch a repo (`owner/repo`, a GitHub URL including `/tree/<ref>/<path>`, any git URL, or a local path), copy the chosen skill folders and the skills they call into `agent/vendor/<source>/`, and pin them in `agent/vendor.lock.json` |
| `geist vendor update [source...] [--ref REF] [--force] [--persona]` | Re-fetch and replace vendored skills, adding new dependencies. Refuses on local edits unless `--force` |
| `geist vendor list [--persona]` | Sources, commits and licences. Each skill shows as ok, edited locally, or overridden |
| `geist vendor remove <source> [skill...] [--persona]` | Delete vendored skills and their lock entries |

## skills

| Command | Does |
|---|---|
| `geist skills list` | Every skill folder with its origin (`shell`, `shell vendor:<source>`, `persona`, `persona vendor:<source>`) and whether it's active or overridden |

## plugins (native)

| Command | Does |
|---|---|
| `geist plugins list` | Entries from `agent/plugins.json` (shell + persona), with each tool's availability |
| `geist plugins sync [--dry-run]` | Run the install commands of enabled entries whose tool is on PATH ("already" errors are ignored) |

See [third-party.md](third-party.md) for when to use which.

## repos

| Command | Does |
|---|---|
| `geist repos list` | Show pointers and whether each clone is present |
| `geist repos clone [name...]` | Clone missing repos that have a remote |
| `geist repos pointers [--dry-run]` | Rewrite the `geist:repos` block in the persona `AGENTS.md`. Past 20 repos, write `knowledge-base/repos/<area>.md` and link those instead |

## task

| Command | Does |
|---|---|
| `geist task new <slug> [-r repo]... [--branch B] [--base REF] [--title T] [--no-date] [--no-fetch]` | Create `work/<date>-<slug>/` from `templates/task`, with one worktree per repo under `code/` |
| `geist task add <task> -r repo [--branch B] [--base REF]` | Add a repo worktree to an existing task (same branch by default) |
| `geist task list` | List active and archived tasks |
| `geist task path <task>` | Print the task folder (`cd "$(geist task path x)"`) |
| `geist task done <task> [--force] [--no-sessions] [--delete-branches]` | Refuse on uncommitted or unpushed work (unless `--force`), copy session transcripts, remove worktrees, archive |

`<task>` is the full id or its slug. The default branch is the persona's
`branchPrefix` plus the slug. The default base is `origin/<defaultBranch>`
(or `origin/HEAD`, `main`, `master`).

## env / doctor

| Command | Does |
|---|---|
| `geist env` | Print `export` lines for `GEIST_SHELL`, `GEIST_PERSONA` and `persona.env`. Add `eval "$(geist env)"` to your shell profile |
| `geist doctor` | Check the shell, persona, tools, install state and MCP variables. Exits non-zero if something needs fixing |

## Files geist owns

| File | Purpose |
|---|---|
| `geist.json` | Root marker and settings (`personasDir`, `activePersonaLink`) |
| `agent/vendor.lock.json` | Pinned third-party skills (committed) |
| `agent/plugins.json` | Native plugins to install per tool (committed) |
| `.geist/state.json` | What the last install created (machine-local) |
| `.geist/generated/` | Rendered instructions, subagents and MCP snippets |
| `.geist/bin/` | Built and prebuilt binaries |
