package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// NativePlugin is a third-party package installed through a tool's own
// plugin system (not vendored). agent/plugins.json records it so a new
// machine can reproduce it with 'geist plugins sync'.
type NativePlugin struct {
	Name        string     `json:"name"`
	Tool        string     `json:"tool"` // claude | codex | opencode | …
	Enabled     *bool      `json:"enabled,omitempty"`
	Why         string     `json:"why,omitempty"`         // what it gives that vendoring can't
	Source      string     `json:"source,omitempty"`      // homepage or repo, for humans
	Marketplace string     `json:"marketplace,omitempty"` // claude: 'claude plugin marketplace add <this>'
	Plugin      string     `json:"plugin,omitempty"`      // claude: 'claude plugin install <this>'
	Install     [][]string `json:"install,omitempty"`     // explicit commands; overrides the claude shorthand
	Provides    []string   `json:"provides,omitempty"`    // skill names it brings (for duplicate checks)
	Layer       string     `json:"-"`
}

type PluginsFile struct {
	Plugins []NativePlugin `json:"plugins"`
}

func (n NativePlugin) enabled() bool { return n.Enabled == nil || *n.Enabled }

func (n NativePlugin) commands() [][]string {
	if len(n.Install) > 0 {
		return n.Install
	}
	if n.Tool == "claude" && n.Plugin != "" {
		var cmds [][]string
		if n.Marketplace != "" {
			cmds = append(cmds, []string{"claude", "plugin", "marketplace", "add", n.Marketplace})
		}
		return append(cmds, []string{"claude", "plugin", "install", n.Plugin})
	}
	return nil
}

// loadPlugins merges agent/plugins.json from the shell and persona.
// A persona entry with the same name and tool replaces the shell entry.
func loadPlugins(ls []Layer) ([]NativePlugin, error) {
	var out []NativePlugin
	idx := map[string]int{}
	for _, l := range ls {
		var f PluginsFile
		if err := readJSON(filepath.Join(l.Dir, "plugins.json"), &f); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, err
		}
		for _, p := range f.Plugins {
			p.Layer = l.Name
			key := p.Tool + "/" + p.Name
			if i, ok := idx[key]; ok {
				out[i] = p
				continue
			}
			idx[key] = len(out)
			out = append(out, p)
		}
	}
	return out, nil
}

const pluginsUsage = `Usage:
  geist plugins list               Native plugins recorded in agent/plugins.json (shell + persona)
  geist plugins sync [--dry-run]   Run the install commands for enabled plugins whose tool is on PATH

Native plugins are installed by each tool's own plugin system; geist only
records and replays the install commands. Remove one with the tool itself
(e.g. 'claude plugin uninstall <name>') and delete or disable its entry.
`

func cmdPlugins(args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Print(pluginsUsage)
		return nil
	}
	sh, err := loadShell()
	if err != nil {
		return err
	}
	p, err := sh.ActivePersona()
	if err != nil {
		return err
	}
	plugins, err := loadPlugins(layers(sh, p))
	if err != nil {
		return err
	}
	switch args[0] {
	case "list":
		if len(plugins) == 0 {
			info("No native plugins recorded (agent/plugins.json).")
			return nil
		}
		for _, pl := range plugins {
			state := "enabled"
			if !pl.enabled() {
				state = "disabled"
			}
			if _, err := exec.LookPath(pl.Tool); err != nil {
				state += ", " + pl.Tool + " not on PATH"
			}
			fmt.Printf("%-24s %-9s %-8s %s\n", pl.Name, pl.Tool, pl.Layer, state)
			if pl.Why != "" {
				fmt.Printf("  why: %s\n", pl.Why)
			}
		}
		return nil
	case "sync":
		fs := flag.NewFlagSet("plugins sync", flag.ContinueOnError)
		fs.BoolVar(&dryRun, "dry-run", false, "print the commands without running them")
		if _, err := parseArgs(fs, args[1:]); err != nil {
			return err
		}
		failed := 0
		for _, pl := range plugins {
			if !pl.enabled() {
				continue
			}
			if _, err := exec.LookPath(pl.Tool); err != nil {
				info("skip %s: %s is not on PATH", pl.Name, pl.Tool)
				continue
			}
			cmds := pl.commands()
			if len(cmds) == 0 {
				warn("%s: no install commands (set \"install\", or \"plugin\" for claude)", pl.Name)
				continue
			}
			info("%s (%s):", pl.Name, pl.Tool)
			for _, c := range cmds {
				info("  $ %s", strings.Join(c, " "))
				if dryRun {
					continue
				}
				out, err := run("", c[0], c[1:]...)
				if err != nil {
					if strings.Contains(strings.ToLower(out), "already") {
						continue // already added / installed
					}
					warn("%v", err)
					failed++
				}
			}
		}
		if failed > 0 {
			return fmt.Errorf("%d command(s) failed", failed)
		}
		return nil
	}
	return fmt.Errorf("unknown plugins subcommand %q\n\n%s", args[0], pluginsUsage)
}

// pluginOverlaps reports skills that both a native plugin and geist provide.
func pluginOverlaps(plugins []NativePlugin, skills []Skill) []string {
	have := map[string]string{}
	for _, s := range skills {
		have[s.Name] = s.Origin
	}
	var out []string
	for _, pl := range plugins {
		if !pl.enabled() {
			continue
		}
		for _, n := range pl.Provides {
			if origin, ok := have[n]; ok {
				out = append(out, fmt.Sprintf("%s comes from both plugin %s (%s) and %s", n, pl.Name, pl.Tool, origin))
			}
		}
	}
	return out
}
