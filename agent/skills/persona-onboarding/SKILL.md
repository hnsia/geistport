---
name: persona-onboarding
description: Set up a new persona on a new machine or job. Inventories the repos and agent material that exist, fills repos.json, and sorts skills, docs and instructions into shell, persona, repo-specific or installed. Use right after `geist persona init`, or when I ask to "bring my existing setup into the workspace".
---

# Persona onboarding

This is adapted from Matt Pocock's Home Repo setup prompt
(https://www.aihero.dev/the-home-repo-pattern, copy in `<shell>/references/`),
reshaped for the shell + persona layers.

## How to work

- Look facts up yourself (filesystem, git, `gh`). Bring me only decisions.
- Ask in rounds. Number each question, give your recommended answer, and
  word it so "yes" accepts it. Questions that depend on an open answer wait.
- **Read-only until I approve the plan** (step 3). Leave `.env` and other
  secret files unread.

## 1. Inventory repos

**Ask before searching.** Unless I already named the folders, the first
round asks only where to look. There is no default, and never scan `~`
unless I pick it. Offer these, in any combination:
- **Local folders:** suggest likely code roots that exist (for example
  `~/Code`, `~/repos`, `~/src`, `~/dev`, `~/projects`). Listing their top level is
  fine; searching inside them waits for my answer.
- **Remote only:** list the repos of my GitHub account or orgs (`gh repo
  list`) that have no local clone, as candidates to clone under
  `<persona>/repos/`. If `gh` isn't logged in, say so and suggest
  `! gh auth login`.

Then find git repos in what I chose, skipping dependency folders. Record
path, remote, visibility, default branch and last commit. For remote-only
candidates, record remote, visibility, default branch and last push.
Ask me:
- which repos this persona points at (recommend recently active ones),
- whether each stays where it is (sibling) or is cloned under `<persona>/repos/` (recommend leaving existing clones where they are),
- an `area` for grouping (frontend, backend, infra, internal…).

## 2. Inventory agent material

Across the chosen repos and user-level folders (`~/.claude/skills`,
`~/.agents/skills`, `~/.codex`, `~/.config/opencode`), list every skill,
`AGENTS.md`/`CLAUDE.md`, subagent, MCP config and agent-facing doc
(standards, glossary, ADRs). Sort each item into exactly one bucket:

| Bucket | Destination |
|---|---|
| universal: I'd take it to any job | shell (`agent/` or `knowledge-base/`). This is a promotion; follow promote-to-shell |
| persona: true across this employer's repos | `<persona>/agent/` or `<persona>/knowledge-base/` |
| repo-specific | stays in its repo |
| installed: from a marketplace or skills repo | stays installed |
| duplicate | diff the copies, keep the newest in its bucket |

## 3. Agree the plan

Show one table: item, current location, bucket, destination. Under it, show
the `repos.json` entries you'll write. Settle open items in more rounds.

## 4. Apply

1. Write `repos.json`, then run `geist repos pointers` to refresh the persona `AGENTS.md`.
2. Copy items into their destinations, keeping skill folders whole.
3. In each repo you changed, remove moved copies on a new local branch only. Never push.
4. Run `geist install --dry-run`, show me the result, then `geist install`.
5. Report each table row's outcome, branches created, and anything skipped (with the reason).
