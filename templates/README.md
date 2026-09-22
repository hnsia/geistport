# Templates

Copied (with `{{VAR}}` substitution) by the CLI. Edit them to change what new personas and tasks start with.

| Template | Copied by | Variables |
|---|---|---|
| `persona/` | `geist persona init <name>` → `personas/<name>/` | `PERSONA`, `DATE`, `DESCRIPTION` |
| `task/` | `geist task new <slug>` → `<persona>/work/<date>-<slug>/` | `TASK_ID`, `TITLE`, `DATE`, `PERSONA` |

Existing personas and tasks are not updated when a template changes.
