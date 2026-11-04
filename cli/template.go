package main

import (
	"archive/tar"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Persona template upgrades. A persona is a copy of templates/persona made at
// one shell commit (persona.json templateCommit). 'persona diff' compares the
// template at that commit with the template now, both rendered with the
// persona's own values, and checks each changed file against the persona's
// copy. 'persona upgrade' applies the changes that are safe to apply.

const templateDir = "templates/persona"

// personaBlocks are geist-managed blocks written into persona files after
// they were copied from the template. They are ignored when comparing and
// kept when a file is replaced.
var personaBlocks = []string{"repos"}

type tmplFile struct {
	data []byte
	mode fs.FileMode
}

type changeKind int

const (
	changeAdded changeKind = iota
	changeClean
	changeMerge
	changeRemoved
)

var changeLabels = map[changeKind]string{
	changeAdded:   "added",
	changeClean:   "clean update",
	changeMerge:   "needs merge",
	changeRemoved: "removed",
}

type templateChange struct {
	rel    string
	kind   changeKind
	reason string
	old    *tmplFile // template at the baseline; nil if none
	new    *tmplFile // template now; nil if removed
}

const personaDiffUsage = `Usage:
  geist persona diff [name] [--since COMMIT] [--name-only]
  geist persona upgrade [name] [--since COMMIT] [--dry-run] [--mark]

diff lists what changed in templates/persona since the persona was created
(persona.json templateCommit, or --since), rendered with the persona's values:
  added         new in the template, missing in the persona
  clean update  changed in the template; the persona's copy is untouched
  needs merge   changed in the template; the persona's copy was edited
  removed       gone from the template; still in the persona

upgrade copies added files and applies clean updates. It records the shell's
current commit as the new baseline only when nothing needs merging; merge by
hand, then run 'geist persona upgrade --mark'. --mark records the baseline
without applying anything.
`

func personaDiff(sh *Shell, args []string, upgrade bool) error {
	name := "persona diff"
	if upgrade {
		name = "persona upgrade"
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	since := fs.String("since", "", "baseline shell commit (default: persona.json templateCommit)")
	nameOnly := fs.Bool("name-only", false, "list changed files without diffs")
	mark := fs.Bool("mark", false, "only record the current shell commit as the baseline")
	fs.BoolVar(&dryRun, "dry-run", false, "show what would change")
	fs.Usage = func() { fmt.Fprint(os.Stderr, personaDiffUsage) }
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 1 {
		return errors.New(strings.TrimSpace(personaDiffUsage))
	}
	var p *Persona
	if len(pos) == 1 {
		p, err = sh.PersonaByName(pos[0])
	} else {
		p, err = sh.RequirePersona()
	}
	if err != nil {
		return err
	}

	if upgrade && *mark {
		return recordBaseline(sh, p)
	}

	base := *since
	if base == "" {
		base = p.Cfg.TemplateCommit
	}
	if base != "" {
		full, err := git(sh.Root, "rev-parse", "--verify", "--quiet", base+"^{commit}")
		if err != nil {
			return fmt.Errorf("baseline %q is not a commit in the shell repo", base)
		}
		base = full
	}

	changes, err := templateChanges(sh, p, base)
	if err != nil {
		return err
	}
	from := "(no baseline: comparing the template with the persona directly)"
	if base != "" {
		from = "since " + describeCommit(sh, base)
	}
	if len(changes) == 0 {
		info("Persona %q: no template changes %s.", p.Name, from)
		if upgrade && base != p.Cfg.TemplateCommit {
			return recordBaseline(sh, p)
		}
		return nil
	}
	fmt.Printf("Persona %q: template changes %s\n\n", p.Name, from)
	pending := 0
	for _, c := range changes {
		line := fmt.Sprintf("  %-13s %s", changeLabels[c.kind], c.rel)
		if c.reason != "" {
			line += " (" + c.reason + ")"
		}
		fmt.Println(line)
		if c.kind == changeMerge {
			pending++
		}
	}
	fmt.Println()
	if base == "" {
		info("Without a baseline, your own edits look like template changes. For a precise diff, pass")
		info("--since <commit>: the shell commit this persona was created from (git log -- %s).\n", templateDir)
	}

	if !upgrade {
		if !*nameOnly {
			if err := printTemplateDiffs(p, changes, base != ""); err != nil {
				return err
			}
		}
		if pending < len(changes) {
			info("Apply the added files and clean updates with: geist persona upgrade %s", p.Name)
		}
		if pending > 0 {
			info("Merge 'needs merge' files by hand. When none are left: geist persona upgrade %s --mark", p.Name)
		}
		return nil
	}

	for _, c := range changes {
		switch c.kind {
		case changeAdded, changeClean:
			if err := applyTemplateFile(p, c); err != nil {
				return err
			}
			info("%-13s %s", "wrote", c.rel)
		}
	}
	if pending > 0 {
		fmt.Println()
		if err := printTemplateDiffs(p, onlyKind(changes, changeMerge), base != ""); err != nil {
			return err
		}
		info("%d file(s) need merging by hand (diffs above). Then run: geist persona upgrade %s --mark", pending, p.Name)
		return nil
	}
	return recordBaseline(sh, p)
}

// templateChanges classifies every file that differs between the template at
// base (empty: no baseline) and the template in the working tree.
func templateChanges(sh *Shell, p *Persona, base string) ([]templateChange, error) {
	vars := map[string]string{"PERSONA": p.Name, "DATE": p.Cfg.Created, "DESCRIPTION": p.Cfg.Description}
	var old map[string]*tmplFile
	if base != "" {
		var err error
		if old, err = templateAt(sh, base); err != nil {
			return nil, err
		}
	}
	cur, err := templateNow(sh)
	if err != nil {
		return nil, err
	}
	for _, m := range []map[string]*tmplFile{old, cur} {
		for _, f := range m {
			if !bytes.Contains(f.data, []byte{0}) {
				f.data = []byte(renderVars(string(f.data), vars))
			}
		}
	}

	paths := map[string]bool{}
	for rel := range old {
		paths[rel] = true
	}
	for rel := range cur {
		paths[rel] = true
	}
	sorted := make([]string, 0, len(paths))
	for rel := range paths {
		sorted = append(sorted, rel)
	}
	sort.Strings(sorted)

	var out []templateChange
	for _, rel := range sorted {
		o, n := old[rel], cur[rel]
		mine, err := os.ReadFile(filepath.Join(p.Root, rel))
		have := err == nil
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		c := templateChange{rel: rel, old: o, new: n}
		switch {
		case n == nil: // removed from the template
			if !have {
				continue
			}
			c.kind = changeRemoved
			c.reason = "still in the persona; delete it if you don't use it"
		case o != nil && bytes.Equal(o.data, n.data): // unchanged
			continue
		case have && sameContent(mine, n.data): // already applied
			continue
		case !have && o == nil:
			c.kind = changeAdded
		case !have:
			c.kind = changeMerge
			c.reason = "deleted in the persona"
		case o == nil && base == "":
			c.kind = changeMerge
			c.reason = "differs from the template; may include your own edits"
		case o == nil:
			c.kind = changeMerge
			c.reason = "new in the template, but the persona already has its own file"
		case sameContent(mine, o.data):
			c.kind = changeClean
		default:
			c.kind = changeMerge
			c.reason = "you edited it"
		}
		out = append(out, c)
	}
	return out, nil
}

// templateAt reads templates/persona as it was at commit.
func templateAt(sh *Shell, commit string) (map[string]*tmplFile, error) {
	files := map[string]*tmplFile{}
	if _, err := git(sh.Root, "cat-file", "-e", commit+":"+templateDir); err != nil {
		return files, nil // no template at that commit
	}
	cmd := exec.Command("git", "archive", "--format=tar", commit, templateDir)
	cmd.Dir = sh.Root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git archive %s: %v: %s", commit, err, strings.TrimSpace(stderr.String()))
	}
	tr := tar.NewReader(bytes.NewReader(raw))
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		rel, err := filepath.Rel(templateDir, filepath.FromSlash(h.Name))
		if err != nil || filepath.Base(rel) == ".DS_Store" {
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		files[rel] = &tmplFile{data: b, mode: fs.FileMode(h.Mode).Perm()}
	}
	return files, nil
}

// templateNow reads templates/persona from the shell's working tree, which
// is what 'persona init' would copy today.
func templateNow(sh *Shell) (map[string]*tmplFile, error) {
	root := sh.Path(templateDir)
	files := map[string]*tmplFile{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() == ".DS_Store" {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		st, _ := d.Info()
		rel, _ := filepath.Rel(root, path)
		files[rel] = &tmplFile{data: b, mode: st.Mode().Perm()}
		return nil
	})
	return files, err
}

// stripBlocks removes geist-managed blocks so a persona file can be compared
// with the template it was copied from.
func stripBlocks(s string) (string, bool) {
	found := false
	for _, id := range personaBlocks {
		if before, _, after, ok := splitBlock(s, id, "md"); ok {
			s, found = before+after, true
		}
	}
	return s, found
}

func sameContent(persona, tmpl []byte) bool {
	s, found := stripBlocks(string(persona))
	if !found {
		return bytes.Equal(persona, tmpl)
	}
	return strings.TrimRight(s, "\n") == strings.TrimRight(string(tmpl), "\n")
}

// applyTemplateFile writes the new template version, keeping any managed
// blocks the persona's copy had.
func applyTemplateFile(p *Persona, c templateChange) error {
	path := filepath.Join(p.Root, c.rel)
	keep := map[string]string{}
	if b, err := os.ReadFile(path); err == nil {
		for _, id := range personaBlocks {
			if _, inside, _, ok := splitBlock(string(b), id, "md"); ok {
				keep[id] = strings.TrimPrefix(inside, "\n")
			}
		}
	}
	if dryRun {
		return nil
	}
	if err := writeFile(path, c.new.data, c.new.mode); err != nil {
		return err
	}
	for _, id := range personaBlocks {
		if content, ok := keep[id]; ok {
			if _, err := upsertBlock(path, id, "md", content); err != nil {
				return err
			}
		}
	}
	return nil
}

// printTemplateDiffs shows, per change, what the template changed (old to
// new). Without a baseline it shows the persona's copy against the template.
func printTemplateDiffs(p *Persona, changes []templateChange, haveBase bool) error {
	tmp, err := os.MkdirTemp("", "geist-persona-diff-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	left, right := "template@baseline", "template@now"
	if !haveBase {
		left = "persona"
	}
	for _, c := range changes {
		if c.kind == changeAdded || c.kind == changeRemoved || c.new == nil {
			continue
		}
		var a []byte
		switch {
		case c.old != nil:
			a = c.old.data
		case !haveBase:
			a, _ = os.ReadFile(filepath.Join(p.Root, c.rel))
		}
		for dir, b := range map[string][]byte{left: a, right: c.new.data} {
			if err := writeFile(filepath.Join(tmp, dir, c.rel), b, 0o644); err != nil {
				return err
			}
		}
		cmd := exec.Command("git", "--no-pager", "diff", "--no-index", "--no-prefix",
			filepath.Join(left, c.rel), filepath.Join(right, c.rel))
		cmd.Dir = tmp
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 { // 1 means "files differ"
				return err
			}
		}
		fmt.Println()
	}
	return nil
}

func onlyKind(changes []templateChange, k changeKind) []templateChange {
	var out []templateChange
	for _, c := range changes {
		if c.kind == k {
			out = append(out, c)
		}
	}
	return out
}

// shellCommit returns the shell's HEAD, warning when templates/persona has
// uncommitted changes (they are not part of the recorded commit).
func shellCommit(sh *Shell) string {
	head, err := git(sh.Root, "rev-parse", "HEAD")
	if err != nil {
		warn("the shell is not a git repo with commits; no template baseline recorded")
		return ""
	}
	if out, err := git(sh.Root, "status", "--porcelain", "--", templateDir); err == nil && out != "" {
		warn("%s has uncommitted changes; the recorded baseline is HEAD (%s)", templateDir, head[:7])
	}
	return head
}

func recordBaseline(sh *Shell, p *Persona) error {
	head := shellCommit(sh)
	if head == "" {
		return nil
	}
	info("Baseline for persona %q: %s", p.Name, describeCommit(sh, head))
	if dryRun {
		return nil
	}
	p.Cfg.TemplateCommit = head
	return writeJSON(p.Path("persona.json"), p.Cfg)
}

func describeCommit(sh *Shell, commit string) string {
	if out, err := git(sh.Root, "log", "-1", "--format=%h %ad %s", "--date=short", commit); err == nil {
		return out
	}
	return commit
}
