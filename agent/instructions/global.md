# My agent workspace (installed by geist)

You are working inside my agent workspace. It has two layers:

- **Shell** (portable, mine, versioned): `{{SHELL_ROOT}}`
- **Persona "{{PERSONA_NAME}}"** (this machine or employer only): `{{PERSONA_ROOT}}`

## Where to look

Open only what the task needs. Each entry point links to more detail.

- How I work, and a map of the shell: `{{SHELL_ROOT}}/AGENTS.md`
- Universal knowledge (standards, wiki, glossary, ADRs): `{{SHELL_ROOT}}/knowledge-base/README.md`
- This persona's repos, domain knowledge and tasks: `{{PERSONA_ROOT}}/AGENTS.md`
- Skills are installed. Use them when their descriptions match (for example task-kickoff, verify-change, knowledge-capture, task-wrap-up).

## Rules

1. **Precedence.** A repo's own AGENTS.md/CLAUDE.md beats the persona knowledge base, which beats the shell knowledge base, which beats these defaults.
2. **One task per session.** In a task folder (`.../work/<task>/`), edit only that task's `code/<repo>` worktrees. Do not search or edit other tasks, the main clones in `repos/`, or the archive unless asked.
3. **Layers never mix.** Persona content (company code, names, domain facts, tokens) never goes into the shell. Move knowledge to the shell only through the promote-to-shell skill.
4. **Artifacts stay with the task.** Plans and notes go in the task folder. Durable learnings go in a knowledge base, via the knowledge-capture skill.
5. **Secrets.** Never read `persona.env` or `.env` files unless I ask, and never write tokens into any file.
6. **Doc routing.** Before any skill writes a glossary term or an ADR (for
   example grill-with-docs or domain-modeling), choose the context listed in
   the nearest `GLOSSARY-MAP.md`. If it's about an employer's systems, or
   you're unsure, use the persona. Only clearly universal items go in the
   shell. State the path before writing.
