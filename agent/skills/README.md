# Skills (shell layer)

Each folder is one skill (`<name>/SKILL.md`, open SKILL.md standard).
`geist install` links them into every tool. Persona skills with the same name
override these.

| Skill | Use it to |
|---|---|
| `task-kickoff` | Start a task: `geist task new`, then write the plan before any code |
| `verify-change` | Verify a change: the repo's own checks, then generic checks against the plan |
| `task-wrap-up` | Finish: links, task notes, capture flagged learnings, `geist task done`, suggest a retro |
| `retro` | User-invoked. Mine archived tasks (or interview me, `open` mode) for durable fixes to skills, instructions and knowledge bases |
| `knowledge-capture` | Put a learning in the right layer and folder |
| `promote-to-shell` | Generalise a persona learning into the shell, scrubbed |
| `persona-onboarding` | Set up a new persona (adapted from Matt Pocock's Home Repo setup prompt) |
| `persona-upgrade` | User-invoked. Bring template changes into the persona: `geist persona upgrade` for safe changes, then merge edited files with my approval |

Vendored third-party skills live in `../vendor/` (see `geist skills list`).
To customise one, copy it here under the same name.

Conventions: folder name equals `name` (lowercase-hyphenated). The
description says *when* to use the skill. Keep bodies short and link to
docs for detail.
