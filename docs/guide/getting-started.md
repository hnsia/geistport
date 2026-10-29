# Getting started on a new machine

Prerequisites: git, and at least one of `claude`, `codex`, `opencode`
installed and logged in. Go is recommended
(`brew install go`); without it the shim falls back to a prebuilt binary in
`.geist/bin/` if one is there.

## 1. Clone the shell

```bash
git clone <your shell remote> ~/Code/<any-name>
cd ~/Code/<any-name>
bin/geist install      # shell layer only for now; also links geist into ~/.local/bin
geist version
```

The first install puts `geist` on your PATH, so every later step uses plain
`geist`. The link goes in `~/.local/bin`, or `$GEIST_BIN_DIR` if you set it
(that folder must be on your PATH; install warns if it isn't). `geist
uninstall` removes the link again.

## 2. Create the persona for this machine

```bash
geist persona init company-a --description "Company A laptop" --git
```

This copies `templates/persona` to `personas/company-a/`, makes it active
(`persona` → `personas/company-a`) and, with `--git`, makes it a local git repo.
To keep the persona somewhere else, add `--dir ~/personas/company-a`.

## 3. Secrets

```bash
cp persona/persona.env.example persona/persona.env    # fill in tokens
echo 'eval "$(geist env)"' >> ~/.zshrc                   # exports GEIST_SHELL, GEIST_PERSONA and persona.env
```

## 4. Repos

Either let the `persona-onboarding` skill inventory your repos (start
`claude` in `persona/` and ask it to onboard the persona; it first asks
which folders to scan and whether to list remote repos you haven't cloned
yet), or edit
`persona/repos.json` by hand:

```json
{ "repos": [
  { "name": "api", "area": "backend", "description": "Payments API",
    "path": "repos/api", "remote": "git@github.com:acme/api.git",
    "defaultBranch": "main", "hint": "Read its AGENTS.md first." },
  { "name": "web", "area": "frontend", "path": "~/Code/web" }
]}
```

`path` is relative to the persona (a nested clone) or absolute or `~/` (a sibling). Then:

```bash
geist repos pointers     # writes the "Other Repos" block into persona/AGENTS.md
geist repos clone        # clones any repo that is missing and has a remote
```

## 5. Install into your tools

```bash
geist install --dry-run  # preview
geist install
geist doctor             # checks everything
```

Restart any running agent sessions. Next: [daily-workflow.md](daily-workflow.md).

## Moving or renaming the shell folder

Git doesn't care what the folder is called, and no file in the shell names
it. A few things on the machine do record the **absolute path**, so after
`mv` run:

```bash
cd <new path>
unset GEIST_SHELL GEIST_PERSONA   # if your profile runs `geist env`, these still hold the old path
bin/geist install                 # re-points skill/agent links, the geist PATH link and the instruction blocks
geist doctor
```

Then open a new terminal so `eval "$(geist env)"` picks up the new path.

Also:
- **Active task worktrees** record absolute paths. Finish tasks before moving, or
  run `git worktree repair <new worktree path>` in each main clone afterwards.
- Agent tools may ask you to trust the folder again. Old session transcripts
  stay keyed to the old path, so archive tasks (`geist task done`) before moving.
- The `persona` link is relative and keeps working. A persona created with
  `--dir` elsewhere is unaffected.
