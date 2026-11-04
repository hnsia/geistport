package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

const personaUsage = `Usage:
  geist persona init <name> [--dir PATH] [--description TEXT] [--git] [--no-use]
  geist persona use <name>
  geist persona list
  geist persona path [name]
  geist persona diff [name] [--since COMMIT] [--name-only]
  geist persona upgrade [name] [--since COMMIT] [--dry-run] [--mark]

init copies templates/persona into personas/<name> (or --dir PATH, linked
from personas/<name>), records persona.json and makes it the active persona.
--git turns the persona into its own local git repo (no remote is added).
diff and upgrade bring later template changes into an existing persona
('geist persona diff -h' for details).
`

func cmdPersona(args []string) error {
	if len(args) == 0 {
		fmt.Print(personaUsage)
		return nil
	}
	sh, err := loadShell()
	if err != nil {
		return err
	}
	switch args[0] {
	case "init":
		return personaInit(sh, args[1:])
	case "use":
		if len(args) != 2 {
			return errors.New("usage: geist persona use <name>")
		}
		if _, err := sh.PersonaByName(args[1]); err != nil {
			return err
		}
		if err := setActivePersona(sh, args[1]); err != nil {
			return err
		}
		info("Active persona: %s", args[1])
		info("Run 'geist install' to re-render tool configs for this persona.")
		return nil
	case "list":
		active, _ := sh.ActivePersona()
		names := sh.ListPersonas()
		if len(names) == 0 {
			info("No personas yet. Create one with: geist persona init <name>")
			return nil
		}
		for _, n := range names {
			root := realPath(filepath.Join(sh.PersonasDir(), n))
			mark := "  "
			if active != nil && active.Root == root {
				mark = "* "
			}
			fmt.Printf("%s%s\t%s\n", mark, n, tildify(root))
		}
		return nil
	case "path":
		var p *Persona
		if len(args) > 1 {
			p, err = sh.PersonaByName(args[1])
		} else {
			p, err = sh.RequirePersona()
		}
		if err != nil {
			return err
		}
		fmt.Println(p.Root)
		return nil
	case "diff":
		return personaDiff(sh, args[1:], false)
	case "upgrade":
		return personaDiff(sh, args[1:], true)
	case "-h", "--help", "help":
		fmt.Print(personaUsage)
		return nil
	}
	return fmt.Errorf("unknown persona subcommand %q\n\n%s", args[0], personaUsage)
}

func personaInit(sh *Shell, args []string) error {
	fs := flag.NewFlagSet("persona init", flag.ContinueOnError)
	dir := fs.String("dir", "", "create the persona at this path and link it from personas/<name>")
	desc := fs.String("description", "", "one-line description, e.g. 'Company A work laptop'")
	useGit := fs.Bool("git", false, "make the persona its own local git repo")
	noUse := fs.Bool("no-use", false, "do not make it the active persona")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return errors.New("usage: geist persona init <name> [flags]")
	}
	name := pos[0]
	if !nameRe.MatchString(name) {
		return fmt.Errorf("persona name %q must be lowercase letters, digits and single hyphens", name)
	}
	link := filepath.Join(sh.PersonasDir(), name)
	target := link
	if *dir != "" {
		target, _ = filepath.Abs(expandHome(*dir))
	}
	if exists(link) || (target != link && exists(target)) {
		return fmt.Errorf("persona %q already exists", name)
	}
	tmpl := sh.Path("templates", "persona")
	if !isDir(tmpl) {
		return fmt.Errorf("template not found: %s", tmpl)
	}
	vars := map[string]string{"PERSONA": name, "DATE": today(), "DESCRIPTION": *desc}
	if err := copyTemplate(tmpl, target, vars); err != nil {
		return err
	}
	cfg := PersonaConfig{Name: name, Description: *desc, Created: today(), TemplateCommit: shellCommit(sh)}
	if err := writeJSON(filepath.Join(target, "persona.json"), cfg); err != nil {
		return err
	}
	if target != link {
		if err := os.MkdirAll(sh.PersonasDir(), 0o755); err != nil {
			return err
		}
		if err := os.Symlink(target, link); err != nil {
			return err
		}
	}
	info("Created persona %q at %s", name, tildify(target))
	if p, err := sh.loadPersonaAt(name, target); err == nil {
		if err := writePointers(p, nil); err != nil {
			warn("repo pointers: %v", err)
		}
	}

	if *useGit {
		if _, err := git(target, "init", "-q"); err != nil {
			warn("git init failed: %v", err)
		} else if _, err := git(target, "add", "-A"); err == nil {
			if _, err := git(target, "commit", "-q", "-m", "Initialize persona "+name); err != nil {
				warn("persona is a git repo, but the first commit failed (is git user.name/email set?): %v", err)
			} else {
				info("Initialized a local git repo in the persona (no remote).")
			}
		}
	}
	if !*noUse {
		if err := setActivePersona(sh, name); err != nil {
			return err
		}
		info("Active persona: %s", name)
	}
	fmt.Printf(`
Next steps:
  1. cp %[1]s/persona.env.example %[1]s/persona.env   # then fill in tokens
  2. Describe your repos in %[1]s/repos.json, then: geist repos pointers
  3. geist install            # links skills/agents/instructions/MCP into your tools
  4. Add to your shell profile:  eval "$(%[2]s env)"
`, tildify(target), "geist")
	return nil
}

func setActivePersona(sh *Shell, name string) error {
	link := sh.ActiveLink()
	if fi, err := os.Lstat(link); err == nil {
		if fi.Mode()&os.ModeSymlink == 0 {
			return fmt.Errorf("%s exists and is not a symlink; move it away first", link)
		}
		if err := os.Remove(link); err != nil {
			return err
		}
	}
	rel, err := filepath.Rel(filepath.Dir(link), filepath.Join(sh.PersonasDir(), name))
	if err != nil {
		return err
	}
	return os.Symlink(rel, link)
}
