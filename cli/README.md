# geist CLI source

Go, standard library only (no module downloads), so it builds offline:

```bash
cd cli && go build -o ../.geist/bin/geist .     # or just run ../bin/geist; the shim rebuilds when sources change
GOOS=darwin GOARCH=arm64 go build -o ../.geist/bin/geist-darwin-arm64 .   # prebuilt fallback for machines without Go
```

| File | Responsibility |
|---|---|
| `main.go` | Command dispatch and usage |
| `workspace.go` | Finding the shell root (`geist.json`), personas, install state |
| `persona.go` | `geist persona init/use/list/path` |
| `sources.go` | Reading canonical skills, subagents and MCP; rendering per-tool formats |
| `install.go` | `geist install/uninstall`: per-tool targets, symlinks, managed blocks, MCP |
| `repos.go` | `repos.json` pointers, cloning, generating the "Other Repos" block |
| `task.go` | Task folders, worktrees, `.worktreeinclude`, archive, session harvesting |
| `vendor.go` | `geist vendor add/update/list/remove`, `geist skills list`, dependency detection, lock and hashes |
| `plugins.go` | `geist plugins list/sync` from `agent/plugins.json` |
| `env.go`, `doctor.go` | `geist env` (exports) and `geist doctor` (checks) |
| `util.go` | Managed blocks, safe symlinks, template copying, helpers |

Command reference: [../docs/guide/cli.md](../docs/guide/cli.md).
