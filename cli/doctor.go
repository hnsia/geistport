package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func cmdDoctor(args []string) error {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	problems := 0
	ok := func(f string, a ...any) { fmt.Printf("  ok    "+f+"\n", a...) }
	bad := func(f string, a ...any) { problems++; fmt.Printf("  FIX   "+f+"\n", a...) }
	note := func(f string, a ...any) { fmt.Printf("  note  "+f+"\n", a...) }

	sh, err := loadShell()
	if err != nil {
		return err
	}
	fmt.Println("Shell")
	ok("root %s", tildify(sh.Root))
	if exists(sh.Path(".git")) {
		ok("shell is a git repo")
	} else {
		note("shell is not a git repo yet (git init, then push to your private remote)")
	}
	for _, d := range []string{"agent/skills", "agent/instructions/global.md", "templates/persona", "templates/task", "knowledge-base"} {
		if !exists(sh.Path(d)) {
			bad("missing %s", d)
		}
	}
	if b, err := os.ReadFile(sh.Path(".gitignore")); err != nil || !strings.Contains(string(b), sh.Cfg.PersonasDir) {
		bad(".gitignore does not ignore %s/ — persona content could be committed to the shell", sh.Cfg.PersonasDir)
	} else {
		ok("%s/ is gitignored", sh.Cfg.PersonasDir)
	}

	shim := sh.Path("bin", "geist")
	if path, err := exec.LookPath("geist"); err != nil {
		note("geist is not on PATH (geist install links it into %s)", tildify(cliBinDir()))
	} else if realPath(path) != realPath(shim) {
		bad("geist on PATH is %s, not this shell's bin/geist", tildify(path))
	} else {
		ok("geist on PATH at %s", tildify(path))
	}

	fmt.Println("Persona")
	p, err := sh.ActivePersona()
	switch {
	case err != nil:
		bad("%v", err)
	case p == nil:
		bad("no active persona (geist persona init <name>)")
	default:
		ok("active: %s (%s)", p.Name, tildify(p.Root))
		if !exists(p.Path("persona.env")) {
			note("no persona.env (copy persona.env.example if MCP servers need tokens)")
		}
		if exists(p.Path(".git")) {
			ok("persona is its own git repo")
		}
		if p.Cfg.TemplateCommit == "" {
			note("no template baseline in persona.json (run 'geist persona diff --since <commit>' once, then upgrade)")
		} else if out, err := git(sh.Root, "diff", "--name-only", p.Cfg.TemplateCommit, "--", templateDir); err != nil {
			note("template baseline %.7s is not in the shell repo: %v", p.Cfg.TemplateCommit, err)
		} else if out != "" {
			note("templates/persona changed since this persona's baseline (geist persona diff)")
		} else {
			ok("persona is up to date with templates/persona")
		}
		if repos, err := loadRepos(p); err != nil {
			bad("repos.json: %v", err)
		} else {
			missing := 0
			for _, r := range repos {
				if !exists(filepath.Join(p.repoDir(r), ".git")) {
					missing++
				}
			}
			ok("%d repo pointer(s), %d not cloned yet", len(repos), missing)
		}
	}

	fmt.Println("Tools")
	for _, t := range allTools {
		if path, err := exec.LookPath(t); err == nil {
			ok("%s found at %s", t, tildify(path))
		} else {
			note("%s not on PATH", t)
		}
	}

	fmt.Println("Install")
	st := sh.LoadState()
	if st.InstalledAt == "" {
		note("not installed yet (geist install)")
	} else {
		ok("last install %s for %s (persona %s)", st.InstalledAt, strings.Join(st.Tools, ", "), st.Persona)
		if p != nil && st.Persona != p.Name {
			bad("installed for persona %q but %q is active; run geist install", st.Persona, p.Name)
		}
		broken := 0
		for _, l := range st.Links {
			if _, err := os.Stat(l); err != nil {
				broken++
				bad("broken link %s", tildify(l))
			}
		}
		if broken == 0 {
			ok("%d link(s) intact", len(st.Links))
		}
	}
	if p != nil {
		if servers, err := loadMCP(layers(sh, p)); err == nil {
			envFile, _ := readDotenv(p.Path("persona.env"))
			for _, r := range envRefs(servers) {
				if os.Getenv(r) == "" && envFile[r] == "" {
					bad("MCP needs %s: set it in persona.env and load with eval \"$(geist env)\"", r)
				} else if os.Getenv(r) == "" {
					note("%s is in persona.env but not exported in this shell (eval \"$(geist env)\")", r)
				}
			}
		}
	}
	fmt.Println("Third-party")
	ls := layers(sh, p)
	if lock, err := loadLock(sh.Path("agent")); err == nil {
		edited := 0
		for name, src := range lock.Sources {
			for sn, s := range src.Skills {
				if h, _ := hashDir(filepath.Join(vendorRoot(sh.Path("agent")), name, sn)); h != s.Hash {
					edited++
					bad("vendored %s/%s differs from the lock (edit it via an override in agent/skills/, or 'geist vendor update --force')", name, sn)
				}
			}
		}
		ok("%d vendored source(s) in the shell, %d edited", len(lock.Sources), edited)
	}
	if plugins, err := loadPlugins(ls); err != nil {
		bad("plugins.json: %v", err)
	} else {
		for _, o := range pluginOverlaps(plugins, collectSkills(ls)) {
			bad("duplicate skill: %s; keep one route per package", o)
		}
		ok("%d native plugin(s) recorded", len(plugins))
	}
	if problems > 0 {
		return fmt.Errorf("%d problem(s) found", problems)
	}
	fmt.Println("All good.")
	return nil
}
