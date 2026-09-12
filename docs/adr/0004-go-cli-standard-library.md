# 0004. A Go CLI using only the standard library, behind a shim

- Status: accepted
- Date: 2026-11-29

## Context

The tooling has to copy templates, manage symlinks and managed blocks,
render TOML/JSON/markdown, and drive git. It must run on macOS and Linux and
build offline.

## Decision

A single Go program (`cli/`) with no third-party modules. `bin/geist` is a shim
that rebuilds it when sources change, or falls back to a prebuilt binary in
`.geist/bin/`. Config formats are JSON (`geist.json`, `repos.json`, `servers.json`)
because the standard library parses them.

## Alternatives considered

- Bash: fine for copying, fragile for rendering and merging structured config.
- Python: usually present, but versions and dependencies vary.
- Node/TypeScript: needs a runtime and packages.
- YAML for config: friendlier, but needs a third-party parser.

## Consequences

Go is needed to rebuild (or a prebuilt binary). JSON has no comments, so the
READMEs document the schemas.
