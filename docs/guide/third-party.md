# Third-party skills and plugins

How to bring in other people's skills and plugins so they work with this
workspace. The decision and its reasons are in [ADR 0007](../adr/0007-third-party-packages.md).

## 1. Choose the route

| The package is mostly… | Route | Why |
|---|---|---|
| Skills, or skills + MCP (e.g. Matt's skills) | **Vendor it** into the shell (`geist vendor add`), and `geist install` puts it in all three tools | Behaves the same everywhere, and every update is a reviewable diff |
| A harness mod (hooks, rules, commands, model routing, setup scripts), e.g. pstack | **Install natively** through each supported tool's plugin system, recorded in `agent/plugins.json` | Hooks and rules mean different things in each tool, so porting them by hand breaks easily |
| Company-specific | Either route, but recorded in the **persona** (`--persona`, persona `agent/plugins.json`) | Keeps employer material out of the shell |

Quick checks:

- Does the package's value come from SKILL.md folders? **Vendor.**
- Does it depend on hooks, rules, slash commands, model routing, or a setup
  script that edits tool config? **Native**, for the tools it supports.
- Do you want only a few skills from a big plugin? **Vendor just those skills**
  (`--skill a,b`) and skip the plugin. You lose its hooks and rules.
- **Never both** for the same package.

## 2. Vendoring skills

```bash
geist vendor add mattpocock/skills --list                         # see what's there
geist vendor add mattpocock/skills --skill grill-me,grill-with-docs
geist install
```

What happens:

- The repo is fetched (shallow) at its default branch, or `--ref <branch|tag|commit>`.
  GitHub URLs like `https://github.com/o/r/tree/main/some/dir` also work and set `--ref` and `--path`.
- Each selected skill folder is copied **whole** to
  `agent/vendor/<source>/<skill>/`. Source defaults to `owner-repo`; rename with `--as`.
- **Dependencies:** skills the selected ones call by name (for example
  `Call the Skill tool with "grilling"`) are added too, and marked "needed
  by …". Skip that with `--no-deps`.
- The repo's `LICENSE` is copied next to the skills, and a generated
  `README.md` lists what is vendored and why.
- `agent/vendor.lock.json` pins the repo, ref, commit, date, licence, and a
  content hash per skill.

Commit `agent/vendor/` and the lock file to the shell, like any other source.

### Update

```bash
geist vendor update                    # every source, at its recorded ref
geist vendor update mattpocock-skills --ref v2.0.0
git diff agent/vendor               # review what changed upstream
geist install
```

Update refuses to overwrite a vendored folder you edited by hand. See "customise" below.

### Customise without forking

Don't edit `agent/vendor/…`. Copy the skill to your own folder with the same name:

```bash
cp -R agent/vendor/mattpocock-skills/grilling agent/skills/grilling
# edit agent/skills/grilling/SKILL.md
geist install        # your copy now wins; vendor updates no longer overwrite it
```

Precedence, lowest first: shell vendored, shell own, persona vendored, persona own.

### Remove

```bash
geist vendor remove mattpocock-skills grill-me    # one skill (warns about dependencies)
geist vendor remove mattpocock-skills             # the whole source
geist install                                     # unlinks them from the tools
```

### Company-only skills

Add `--persona` to any `geist vendor` command. Files go to
`<persona>/agent/vendor/` with the persona's own lock file, and never touch the shell.

## 3. Native plugins

Install them with each tool's own commands, and record them so other machines can repeat the install. In `agent/plugins.json` (or `<persona>/agent/plugins.json`):

```json
{
  "plugins": [
    {
      "name": "some-plugin",
      "tool": "claude",
      "why": "Needs its hooks and model routing; skills alone aren't enough",
      "source": "https://github.com/owner/repo",
      "marketplace": "owner/repo",
      "plugin": "some-plugin@marketplace-name",
      "provides": ["skill-a", "skill-b"]
    },
    {
      "name": "some-plugin",
      "tool": "codex",
      "install": [["codex", "plugin", "install", "some-plugin"]],
      "enabled": false
    }
  ]
}
```

- `tool` is the tool whose plugin system installs it. Add one entry per tool.
- For Claude, `marketplace` + `plugin` expand to `claude plugin marketplace add …`
  and `claude plugin install …`. For other tools, give the exact commands in `install`.
- `provides` lists the skill names the plugin brings, so `geist doctor` can warn
  if the same skill also arrives through vendoring.
- `"enabled": false` keeps the record without installing.

```bash
geist plugins list
geist plugins sync --dry-run    # show the commands
geist plugins sync              # run them for tools on PATH
```

geist does not track or remove native plugins. Uninstall them with the tool
(for example `claude plugin uninstall <name>`), then delete or disable the entry.

## 4. Telling skills apart

```bash
geist skills list
```

```
SKILL                ORIGIN                            STATUS
grill-me             shell vendor:mattpocock-skills    active
grilling             shell vendor:mattpocock-skills    overridden
grilling             shell                             active
task-kickoff         shell                             active
```

Also:
- **The path is the label:** `agent/skills/` is yours, `agent/vendor/<source>/` is upstream.
- **Installed links show it:** `ls -l ~/.claude/skills` points vendored skills into `…/agent/vendor/<source>/…`.
- `geist vendor list` shows each skill as ok, edited locally, or overridden, and why it was added.
- Names stay as upstream wrote them. No prefixes, because skills call each other by name.

## 5. Example: Matt Pocock's grill skills

Vendored in this shell: `grill-me`, `grill-with-docs`, and their dependencies
`grilling` and `domain-modeling`. Also `writing-for-agents`, the style guide
for skills and steering files, which the retro skill calls before editing them.

- `/grill-me`: an interview that resolves every branch of a plan. No files are written.
- `/grill-with-docs`: the same interview, plus `domain-modeling`, which writes
  glossary terms and ADRs as decisions settle. Where they go is decided by
  `GLOSSARY-MAP.md` and the doc-routing rule ([ADR 0008](../adr/0008-doc-routing.md)):
  the workspace context for universal items, the persona for everything else
  (and when unsure).
- Both are user-invoked (`disable-model-invocation: true` for Claude, and
  `agents/openai.yaml` for Codex), so they run only when you call them.
- Matt's `setup-matt-pocock-skills` (issue tracker, labels, doc layout) is not
  vendored. This workspace's doc layout comes from `GLOSSARY-MAP.md`. Vendor
  it if you adopt more of his engineering skills.
