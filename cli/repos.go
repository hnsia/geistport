package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Repo is one pointer in the persona's repos.json — the machine-readable
// form of the "Other Repos" list in the persona's AGENTS.md.
type Repo struct {
	Name          string `json:"name"`
	Area          string `json:"area,omitempty"`
	Description   string `json:"description,omitempty"`
	Path          string `json:"path"` // relative to the persona root, or absolute / ~/ for siblings
	Remote        string `json:"remote,omitempty"`
	DefaultBranch string `json:"defaultBranch,omitempty"`
	Hint          string `json:"hint,omitempty"`
}

type ReposFile struct {
	Repos []Repo `json:"repos"`
}

// pointerThreshold: above this many repos, pointers move into one file per
// area under knowledge-base/repos/ (progressive disclosure).
const pointerThreshold = 20

func loadRepos(p *Persona) ([]Repo, error) {
	var f ReposFile
	if err := readJSON(p.Path("repos.json"), &f); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	return f.Repos, nil
}

func (p *Persona) repoDir(r Repo) string {
	path := expandHome(r.Path)
	if path == "" {
		path = filepath.Join("repos", r.Name)
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(p.Root, path)
	}
	return path
}

func findRepo(repos []Repo, name string) (Repo, bool) {
	for _, r := range repos {
		if r.Name == name {
			return r, true
		}
	}
	return Repo{}, false
}

// ensureClone clones a repo to its pointer path if it is not there yet.
func ensureClone(p *Persona, r Repo) (string, error) {
	dir := p.repoDir(r)
	if exists(filepath.Join(dir, ".git")) {
		return dir, nil
	}
	if r.Remote == "" {
		return "", fmt.Errorf("repo %q is not at %s and has no remote to clone from", r.Name, tildify(dir))
	}
	info("Cloning %s into %s", r.Remote, tildify(dir))
	if dryRun {
		return dir, nil
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return "", err
	}
	if _, err := git("", "clone", r.Remote, dir); err != nil {
		return "", err
	}
	return dir, nil
}

const reposUsage = `Usage:
  geist repos list
  geist repos clone [name...]      Clone repos missing from their pointer path
  geist repos pointers [--dry-run] Regenerate the "Other Repos" block in the persona AGENTS.md
`

func cmdRepos(args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Print(reposUsage)
		return nil
	}
	sh, err := loadShell()
	if err != nil {
		return err
	}
	p, err := sh.RequirePersona()
	if err != nil {
		return err
	}
	repos, err := loadRepos(p)
	if err != nil {
		return err
	}
	switch args[0] {
	case "list":
		if len(repos) == 0 {
			info("No repos in %s yet.", tildify(p.Path("repos.json")))
			return nil
		}
		for _, r := range repos {
			state := "missing"
			if exists(filepath.Join(p.repoDir(r), ".git")) {
				state = "present"
			}
			fmt.Printf("%-24s %-8s %-10s %s\n", r.Name, state, r.Area, tildify(p.repoDir(r)))
		}
		return nil
	case "clone":
		want := args[1:]
		for _, r := range repos {
			if len(want) > 0 && !contains(want, r.Name) {
				continue
			}
			if _, err := ensureClone(p, r); err != nil {
				warn("%v", err)
			}
		}
		return nil
	case "pointers":
		fs := flag.NewFlagSet("repos pointers", flag.ContinueOnError)
		fs.BoolVar(&dryRun, "dry-run", false, "print instead of writing")
		if _, err := parseArgs(fs, args[1:]); err != nil {
			return err
		}
		return writePointers(p, repos)
	}
	return fmt.Errorf("unknown repos subcommand %q\n\n%s", args[0], reposUsage)
}

func pointerLine(r Repo) string {
	var b strings.Builder
	fmt.Fprintf(&b, "- **%s**", r.Name)
	if r.Description != "" {
		fmt.Fprintf(&b, " (%s)", r.Description)
	}
	fmt.Fprintf(&b, ": `%s`.", r.Path)
	if r.Remote != "" {
		fmt.Fprintf(&b, " Clone from `%s` if missing.", r.Remote)
	}
	if r.Hint != "" {
		fmt.Fprintf(&b, " %s", r.Hint)
	}
	return b.String()
}

func groupByArea(repos []Repo) (map[string][]Repo, []string) {
	groups := map[string][]Repo{}
	for _, r := range repos {
		area := r.Area
		if area == "" {
			area = "other"
		}
		groups[area] = append(groups[area], r)
	}
	areas := make([]string, 0, len(groups))
	for a := range groups {
		areas = append(areas, a)
	}
	sort.Strings(areas)
	return groups, areas
}

func writePointers(p *Persona, repos []Repo) error {
	groups, areas := groupByArea(repos)
	var b strings.Builder
	b.WriteString("Paths are relative to this persona folder unless absolute. If a repo is missing, clone it to its path (or run `geist repos clone <name>`). Read a repo's own AGENTS.md before working in it.\n")
	if len(repos) == 0 {
		b.WriteString("\n_No repos yet: add them to repos.json, then run `geist repos pointers`._\n")
	} else if len(repos) <= pointerThreshold {
		for _, a := range areas {
			fmt.Fprintf(&b, "\n### %s\n\n", a)
			for _, r := range groups[a] {
				b.WriteString(pointerLine(r) + "\n")
			}
		}
	} else {
		b.WriteString("\nThere are many repos, so pointers are split by area. Open only the area you need:\n\n")
		for _, a := range areas {
			rel := filepath.Join("knowledge-base", "repos", a+".md")
			fmt.Fprintf(&b, "- **%s** (%d repos): `%s`\n", a, len(groups[a]), rel)
			var f strings.Builder
			fmt.Fprintf(&f, "# Repos: %s\n\n<!-- Generated by 'geist repos pointers' from repos.json; edit repos.json instead. -->\n\n", a)
			for _, r := range groups[a] {
				f.WriteString(pointerLine(r) + "\n")
			}
			if dryRun {
				fmt.Printf("--- %s ---\n%s\n", rel, f.String())
			} else if err := writeFile(p.Path(rel), []byte(f.String()), 0o644); err != nil {
				return err
			}
		}
	}
	if dryRun {
		fmt.Println(b.String())
		return nil
	}
	if _, err := upsertBlock(p.Path("AGENTS.md"), "repos", "md", b.String()); err != nil {
		return err
	}
	info("Updated the repo pointers in %s (%d repos).", tildify(p.Path("AGENTS.md")), len(repos))
	return nil
}
