# 0005. Create personas and tasks by copying templates

- Status: accepted
- Date: 2026-11-29

## Context

Personas and tasks need a known starting structure that I can read and edit,
and that agents can rely on.

## Decision

`templates/persona/` and `templates/task/` are plain folders that are copied,
with `{{VAR}}` substitution (`PERSONA`, `DATE`, `DESCRIPTION`, `TASK_ID`,
`TITLE`). Generated sections (repo pointers, task repo list) live in managed
blocks the CLI rewrites.

## Alternatives considered

- Generate the structure in code: harder to see and tweak.
- A scaffolding framework (cookiecutter, etc.): an extra dependency for little gain.
- Symlink persona files back to the template: couples the persona to the shell and breaks layer isolation.

## Consequences

Existing personas don't pick up later template changes automatically (see
`docs/open-questions.md`, "persona template upgrades").
