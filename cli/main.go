// Command geist manages a shell + persona agent workspace: it creates personas
// from templates, installs the canonical agent setup into each coding
// assistant (Claude Code, Codex, OpenCode), and runs the task/worktree
// lifecycle. It uses only the Go standard library.
package main

import (
	"fmt"
	"os"
)

const version = "0.1.0"

const usageText = `geist — shell + persona agent workspace

Usage:
  geist <command> [subcommand] [flags]

Commands:
  persona   init|use|list|path   Create and switch personas (from templates/persona)
  install   [--dry-run]          Install skills, agents, instructions and MCP into each tool
  vendor    add|update|list|remove  Copy third-party skills in at a pinned commit
  skills    list                 Every skill with its origin (own, vendored, persona)
  plugins   list|sync            Native plugins recorded in agent/plugins.json
  uninstall [--dry-run]          Remove everything 'geist install' created
  repos     list|clone|pointers  Work with the active persona's repos.json
  task      new|add|list|path|done  Task folders with per-repo git worktrees
  env                            Print export lines (GEIST_SHELL, GEIST_PERSONA, persona.env)
  doctor                         Check the setup and report problems
  version                        Print the geist version

Run 'geist <command> -h' for flags. Full reference: docs/guide/cli.md
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usageText)
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	var err error
	switch cmd {
	case "persona":
		err = cmdPersona(args)
	case "install":
		err = cmdInstall(args)
	case "uninstall":
		err = cmdUninstall(args)
	case "vendor":
		err = cmdVendor(args)
	case "skills":
		err = cmdSkills(args)
	case "plugins":
		err = cmdPlugins(args)
	case "repos":
		err = cmdRepos(args)
	case "task":
		err = cmdTask(args)
	case "env":
		err = cmdEnv(args)
	case "doctor":
		err = cmdDoctor(args)
	case "version", "--version", "-v":
		fmt.Println(version)
	case "help", "-h", "--help":
		fmt.Print(usageText)
	default:
		fmt.Fprintf(os.Stderr, "geist: unknown command %q\n\n%s", cmd, usageText)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "geist:", err)
		os.Exit(1)
	}
}
