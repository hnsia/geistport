package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Vendored skills are third-party skills copied into agent/vendor/<source>/
// at a pinned commit, recorded in agent/vendor.lock.json, and installed by
// 'geist install' like your own skills. Your own agent/skills/<name> overrides
// a vendored skill of the same name.

type VendorSkill struct {
	Path        string `json:"path"`                  // path inside the source repo
	Hash        string `json:"hash"`                  // sha256 of the folder as vendored
	RequestedBy string `json:"requestedBy,omitempty"` // "" = you asked for it; else the skill that needs it
}

type VendorSource struct {
	Repo    string                 `json:"repo"`
	Ref     string                 `json:"ref,omitempty"`     // requested ref; empty = default branch
	Subpath string                 `json:"subpath,omitempty"` // only search here
	Commit  string                 `json:"commit"`
	Fetched string                 `json:"fetched"`
	License string                 `json:"license,omitempty"`
	Skills  map[string]VendorSkill `json:"skills"`
}

type VendorLock struct {
	Sources map[string]*VendorSource `json:"sources"`
}

func vendorRoot(agentDir string) string { return filepath.Join(agentDir, "vendor") }
func lockPath(agentDir string) string   { return filepath.Join(agentDir, "vendor.lock.json") }

func loadLock(agentDir string) (*VendorLock, error) {
	l := &VendorLock{Sources: map[string]*VendorSource{}}
	if err := readJSON(lockPath(agentDir), l); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if l.Sources == nil {
		l.Sources = map[string]*VendorSource{}
	}
	return l, nil
}

func saveLock(agentDir string, l *VendorLock) error { return writeJSON(lockPath(agentDir), l) }

// hashDir hashes relative paths and contents of every file under dir.
func hashDir(dir string) (string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && d.Name() != ".DS_Store" {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(files)
	h := sha256.New()
	for _, f := range files {
		rel, _ := filepath.Rel(dir, f)
		b, err := os.ReadFile(f)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s\x00%d\x00", filepath.ToSlash(rel), len(b))
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// ---------- fetching ----------

var (
	ghShortRe = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	ghTreeRe  = regexp.MustCompile(`^https://github\.com/([^/]+)/([^/]+)/(?:tree|blob)/([^/]+)(?:/(.*))?$`)
	ghRepoRe  = regexp.MustCompile(`^https://github\.com/([^/]+)/([^/]+?)(?:\.git)?/?$`)
	shaRe     = regexp.MustCompile(`^[0-9a-f]{7,40}$`)
)

// parseRepo turns owner/repo, a GitHub URL (including /tree/<ref>/<path>),
// any git URL, or a local path into a clone URL, ref, subpath and a
// default source name.
func parseRepo(arg string) (url, ref, subpath, name string) {
	switch {
	case isDir(expandHome(arg)):
		abs, _ := filepath.Abs(expandHome(arg))
		return abs, "", "", slugify(filepath.Base(abs))
	case ghTreeRe.MatchString(arg):
		m := ghTreeRe.FindStringSubmatch(arg)
		return "https://github.com/" + m[1] + "/" + m[2] + ".git", m[3], strings.TrimSuffix(m[4], "/"), slugify(m[1] + "-" + m[2])
	case ghRepoRe.MatchString(arg):
		m := ghRepoRe.FindStringSubmatch(arg)
		return "https://github.com/" + m[1] + "/" + m[2] + ".git", "", "", slugify(m[1] + "-" + m[2])
	case ghShortRe.MatchString(arg) && !strings.HasPrefix(arg, "."):
		parts := strings.SplitN(arg, "/", 2)
		return "https://github.com/" + arg + ".git", "", "", slugify(parts[0] + "-" + parts[1])
	}
	base := strings.TrimSuffix(filepath.Base(strings.TrimRight(arg, "/")), ".git")
	return arg, "", "", slugify(base)
}

type fetched struct {
	dir    string
	commit string
}

func fetchRepo(url, ref string) (*fetched, error) {
	tmp, err := os.MkdirTemp("", "geist-vendor-")
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(tmp, "repo")
	info("Fetching %s%s", url, map[bool]string{true: " @ " + ref, false: ""}[ref != ""])
	if ref != "" && shaRe.MatchString(ref) {
		if _, err := git("", "clone", "--quiet", url, dir); err != nil {
			os.RemoveAll(tmp)
			return nil, err
		}
		if _, err := git(dir, "checkout", "--quiet", ref); err != nil {
			os.RemoveAll(tmp)
			return nil, err
		}
	} else {
		args := []string{"clone", "--quiet", "--depth", "1"}
		if ref != "" {
			args = append(args, "--branch", ref)
		}
		if _, err := git("", append(args, url, dir)...); err != nil {
			os.RemoveAll(tmp)
			return nil, err
		}
	}
	commit, err := git(dir, "rev-parse", "HEAD")
	if err != nil {
		os.RemoveAll(tmp)
		return nil, err
	}
	return &fetched{dir: dir, commit: commit}, nil
}

func (f *fetched) cleanup() { os.RemoveAll(filepath.Dir(f.dir)) }

// discoverSkills maps skill name -> path (relative to the repo root).
func discoverSkills(repoDir, subpath string) (map[string]string, error) {
	root := filepath.Join(repoDir, subpath)
	found := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if d.Name() == ".git" || d.Name() == "node_modules" {
			return filepath.SkipDir
		}
		if exists(filepath.Join(p, "SKILL.md")) {
			b, _ := os.ReadFile(filepath.Join(p, "SKILL.md"))
			fm, _, _ := parseFrontmatter(string(b))
			name := fm["name"]
			if name == "" {
				name = d.Name()
			}
			rel, _ := filepath.Rel(repoDir, p)
			if prev, dup := found[name]; dup {
				return fmt.Errorf("two skills named %q: %s and %s", name, prev, rel)
			}
			found[name] = rel
			return filepath.SkipDir
		}
		return nil
	})
	return found, err
}

func licenseOf(repoDir string) (string, string) {
	for _, n := range []string{"LICENSE", "LICENSE.md", "LICENSE.txt", "COPYING"} {
		p := filepath.Join(repoDir, n)
		if b, err := os.ReadFile(p); err == nil {
			first := strings.TrimSpace(strings.SplitN(strings.TrimSpace(string(b)), "\n", 2)[0])
			return p, first
		}
	}
	return "", ""
}

// skillDeps finds other skills a skill refers to by name, e.g.
// `Call the Skill tool with "grilling"`, `/grilling`, or "the grilling skill".
func skillDeps(dir string, all map[string]string, self string) []string {
	var text strings.Builder
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".md") {
			b, _ := os.ReadFile(p)
			text.Write(b)
			text.WriteByte('\n')
		}
		return nil
	})
	t := text.String()
	var deps []string
	for name := range all {
		if name == self {
			continue
		}
		q := regexp.QuoteMeta(name)
		re := regexp.MustCompile(`["'` + "`" + `]` + q + `["'` + "`" + `]|(?:^|[\s(])/` + q + `\b|\b` + q + ` skill\b|\bskill[:\s]+["'` + "`" + `]?` + q + `\b`)
		if re.MatchString(t) {
			deps = append(deps, name)
		}
	}
	sort.Strings(deps)
	return deps
}

// ---------- commands ----------

const vendorUsage = `Usage:
  geist vendor add <repo> [--skill a,b]... [--all] [--list] [--ref REF] [--path SUBDIR] [--as NAME] [--no-deps] [--force] [--persona]
  geist vendor update [source...] [--ref REF] [--force] [--persona]
  geist vendor list [--persona]
  geist vendor remove <source> [skill...] [--persona]

<repo> is owner/repo, a GitHub URL (…/tree/<ref>/<path> works), any git URL, or a local path.
Skills are copied to agent/vendor/<source>/<skill>/ and pinned in agent/vendor.lock.json.
Skills they call by name are added too (unless --no-deps). Run 'geist install' afterwards.
`

func cmdVendor(args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Print(vendorUsage)
		return nil
	}
	switch args[0] {
	case "add":
		return vendorAdd(args[1:])
	case "update":
		return vendorUpdate(args[1:])
	case "list":
		return vendorList(args[1:])
	case "remove":
		return vendorRemove(args[1:])
	}
	return fmt.Errorf("unknown vendor subcommand %q\n\n%s", args[0], vendorUsage)
}

// vendorTarget resolves the agent/ directory to vendor into.
func vendorTarget(usePersona bool) (string, string, error) {
	sh, err := loadShell()
	if err != nil {
		return "", "", err
	}
	if !usePersona {
		return sh.Path("agent"), "shell", nil
	}
	p, err := sh.RequirePersona()
	if err != nil {
		return "", "", err
	}
	return p.Path("agent"), "persona " + p.Name, nil
}

// placeSkills copies the named skills from a fetched repo into the vendor
// folder, refusing to overwrite local edits unless force is set.
func placeSkills(agentDir, source string, src *VendorSource, f *fetched, all map[string]string, want map[string]string, force bool) error {
	edited := map[string]bool{}
	for _, name := range sortedKeys(want) {
		dest := filepath.Join(vendorRoot(agentDir), source, name)
		if old, ok := src.Skills[name]; ok && exists(dest) {
			if h, _ := hashDir(dest); h != old.Hash {
				edited[name] = true
			}
			if edited[name] && !force {
				return fmt.Errorf("%s has local edits (hash differs from the lock); copy it to agent/skills/%s to customise it, or pass --force to discard the edits", tildify(dest), name)
			}
		}
	}
	for _, name := range sortedKeys(want) {
		rel := all[name]
		dest := filepath.Join(vendorRoot(agentDir), source, name)
		if err := os.RemoveAll(dest); err != nil {
			return err
		}
		if err := copyTree(filepath.Join(f.dir, rel), dest); err != nil {
			return err
		}
		h, err := hashDir(dest)
		if err != nil {
			return err
		}
		prev := src.Skills[name]
		status := "added"
		switch {
		case prev.Hash == h && edited[name]:
			status = "restored"
		case prev.Hash == h:
			status = "unchanged"
		case prev.Hash != "":
			status = "updated"
		}
		reqBy := want[name]
		if prev.Path != "" && prev.RequestedBy == "" {
			reqBy = "" // once asked for directly, it stays direct
		}
		src.Skills[name] = VendorSkill{Path: filepath.ToSlash(rel), Hash: h, RequestedBy: reqBy}
		note := ""
		if reqBy != "" {
			note = " (needed by " + reqBy + ")"
		}
		info("  %-9s %s%s", status, name, note)
	}
	if licFile, lic := licenseOf(f.dir); licFile != "" {
		src.License = lic
		_ = copyFile(licFile, filepath.Join(vendorRoot(agentDir), source, filepath.Base(licFile)))
	}
	return writeVendorReadme(agentDir, source, src)
}

func writeVendorReadme(agentDir, source string, src *VendorSource) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# Vendored: %s\n\n", source)
	fmt.Fprintf(&b, "<!-- Generated by 'geist vendor'. Do not edit files in this folder: 'geist vendor update' replaces them. -->\n\n")
	fmt.Fprintf(&b, "- Repo: %s\n- Commit: `%s` (fetched %s)\n", src.Repo, src.Commit, src.Fetched)
	if src.Ref != "" {
		fmt.Fprintf(&b, "- Ref: `%s`\n", src.Ref)
	}
	if src.License != "" {
		fmt.Fprintf(&b, "- License: %s (see the LICENSE file here)\n", src.License)
	}
	b.WriteString("\n| Skill | Path in repo | Why it's here |\n|---|---|---|\n")
	for _, n := range sortedSkillNames(src.Skills) {
		s := src.Skills[n]
		why := "requested"
		if s.RequestedBy != "" {
			why = "needed by " + s.RequestedBy
		}
		fmt.Fprintf(&b, "| `%s` | `%s` | %s |\n", n, s.Path, why)
	}
	b.WriteString("\nTo customise a skill, copy its folder to `agent/skills/<name>/` (same name): your copy overrides this one and survives updates.\n")
	return writeFile(filepath.Join(vendorRoot(agentDir), source, "README.md"), []byte(b.String()), 0o644)
}

func sortedSkillNames(m map[string]VendorSkill) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// resolveDeps expands a selection with the skills it calls, transitively.
// Returns name -> who needs it ("" for directly requested).
func resolveDeps(f *fetched, all map[string]string, selected []string, withDeps bool) map[string]string {
	want := map[string]string{}
	queue := append([]string(nil), selected...)
	for _, s := range selected {
		want[s] = ""
	}
	for withDeps && len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range skillDeps(filepath.Join(f.dir, all[cur]), all, cur) {
			if _, ok := want[d]; !ok {
				want[d] = cur
				queue = append(queue, d)
			}
		}
	}
	return want
}

func vendorAdd(args []string) error {
	fs := flag.NewFlagSet("vendor add", flag.ContinueOnError)
	var skills multiFlag
	fs.Var(&skills, "skill", "skill name(s) to vendor (repeatable or comma-separated)")
	all := fs.Bool("all", false, "vendor every skill in the repo")
	list := fs.Bool("list", false, "only list the skills the repo has")
	ref := fs.String("ref", "", "branch, tag or commit (default: the repo's default branch)")
	sub := fs.String("path", "", "only look for skills under this folder of the repo")
	as := fs.String("as", "", "source name (default: owner-repo)")
	noDeps := fs.Bool("no-deps", false, "do not add skills that the selected skills call")
	force := fs.Bool("force", false, "overwrite local edits in vendored folders")
	usePersona := fs.Bool("persona", false, "vendor into the active persona instead of the shell")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return errors.New("usage: geist vendor add <repo> --skill a,b")
	}
	url, urlRef, urlPath, defName := parseRepo(pos[0])
	if *ref == "" {
		*ref = urlRef
	}
	if *sub == "" {
		*sub = urlPath
	}
	source := defName
	if *as != "" {
		source = slugify(*as)
	}
	agentDir, where, err := vendorTarget(*usePersona)
	if err != nil {
		return err
	}
	lock, err := loadLock(agentDir)
	if err != nil {
		return err
	}
	src := lock.Sources[source]
	if src != nil && src.Repo != url {
		return fmt.Errorf("source %q already vendors %s; pick another name with --as", source, src.Repo)
	}
	f, err := fetchRepo(url, *ref)
	if err != nil {
		return err
	}
	defer f.cleanup()
	found, err := discoverSkills(f.dir, *sub)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return fmt.Errorf("no SKILL.md folders found in %s%s", url, map[bool]string{true: "/" + *sub, false: ""}[*sub != ""])
	}
	if *list || (len(skills) == 0 && !*all) {
		fmt.Printf("Skills in %s (commit %s):\n", url, f.commit[:7])
		for _, n := range sortedKeys(found) {
			fmt.Printf("  %-32s %s\n", n, found[n])
		}
		if !*list {
			return errors.New("choose skills with --skill a,b (or --all)")
		}
		return nil
	}
	selected := []string(skills)
	if *all {
		selected = sortedKeys(found)
	}
	for _, s := range selected {
		if _, ok := found[s]; !ok {
			return fmt.Errorf("no skill %q in %s (use --list to see what's there)", s, url)
		}
	}
	want := resolveDeps(f, found, selected, !*noDeps)

	if src == nil {
		src = &VendorSource{Repo: url, Skills: map[string]VendorSkill{}}
		lock.Sources[source] = src
	} else if src.Commit != f.commit && len(src.Skills) > 0 {
		// one commit per source: bring the already-vendored skills along
		info("Source %s moves from %s to %s; refreshing its existing skills too", source, src.Commit[:7], f.commit[:7])
		for n, s := range src.Skills {
			if _, ok := want[n]; ok {
				continue
			}
			if _, ok := found[n]; ok {
				want[n] = s.RequestedBy
			} else {
				warn("%s is no longer in the repo; keeping the old copy", n)
			}
		}
	}
	src.Ref, src.Subpath, src.Commit, src.Fetched = *ref, *sub, f.commit, today()
	info("Vendoring into %s (%s) as %s:", tildify(filepath.Join(vendorRoot(agentDir), source)), where, source)
	if err := placeSkills(agentDir, source, src, f, found, want, *force); err != nil {
		return err
	}
	if err := saveLock(agentDir, lock); err != nil {
		return err
	}
	warnShadowed(agentDir, source, want)
	info("Done. Review the files, then run 'geist install'.")
	return nil
}

func warnShadowed(agentDir, source string, want map[string]string) {
	for n := range want {
		if exists(filepath.Join(agentDir, "skills", n, "SKILL.md")) {
			info("note: agent/skills/%s exists and overrides the vendored %s/%s", n, source, n)
		}
	}
}

func vendorUpdate(args []string) error {
	fs := flag.NewFlagSet("vendor update", flag.ContinueOnError)
	ref := fs.String("ref", "", "move to this branch, tag or commit (default: the recorded ref)")
	force := fs.Bool("force", false, "overwrite local edits in vendored folders")
	usePersona := fs.Bool("persona", false, "update the active persona's vendored skills")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	agentDir, _, err := vendorTarget(*usePersona)
	if err != nil {
		return err
	}
	lock, err := loadLock(agentDir)
	if err != nil {
		return err
	}
	names := pos
	if len(names) == 0 {
		names = make([]string, 0, len(lock.Sources))
		for n := range lock.Sources {
			names = append(names, n)
		}
		sort.Strings(names)
	}
	if len(names) == 0 {
		info("Nothing vendored yet.")
		return nil
	}
	for _, name := range names {
		src, ok := lock.Sources[name]
		if !ok {
			return fmt.Errorf("no vendored source %q", name)
		}
		r := src.Ref
		if *ref != "" {
			r = *ref
		}
		f, err := fetchRepo(src.Repo, r)
		if err != nil {
			return err
		}
		found, err := discoverSkills(f.dir, src.Subpath)
		if err != nil {
			f.cleanup()
			return err
		}
		want := map[string]string{}
		var direct []string
		for n, s := range src.Skills {
			if _, ok := found[n]; !ok {
				warn("%s/%s is no longer in the repo; keeping the old copy", name, n)
				continue
			}
			want[n] = s.RequestedBy
			if s.RequestedBy == "" {
				direct = append(direct, n)
			}
		}
		for n, by := range resolveDeps(f, found, direct, true) {
			if _, ok := want[n]; !ok {
				want[n] = by
				info("  new dependency: %s (needed by %s)", n, by)
			}
		}
		if src.Commit == f.commit {
			info("%s: already at %s", name, f.commit[:7])
		} else {
			info("%s: %s → %s", name, src.Commit[:7], f.commit[:7])
		}
		src.Ref, src.Commit, src.Fetched = r, f.commit, today()
		err = placeSkills(agentDir, name, src, f, found, want, *force)
		f.cleanup()
		if err != nil {
			return err
		}
	}
	if err := saveLock(agentDir, lock); err != nil {
		return err
	}
	info("Done. Review the changes (git diff), then run 'geist install'.")
	return nil
}

func vendorList(args []string) error {
	fs := flag.NewFlagSet("vendor list", flag.ContinueOnError)
	usePersona := fs.Bool("persona", false, "list the active persona's vendored skills")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	agentDir, where, err := vendorTarget(*usePersona)
	if err != nil {
		return err
	}
	lock, err := loadLock(agentDir)
	if err != nil {
		return err
	}
	if len(lock.Sources) == 0 {
		info("Nothing vendored in the %s yet.", where)
		return nil
	}
	names := make([]string, 0, len(lock.Sources))
	for n := range lock.Sources {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		src := lock.Sources[n]
		fmt.Printf("%s  %s @ %s (fetched %s)  %s\n", n, src.Repo, src.Commit[:7], src.Fetched, src.License)
		for _, sn := range sortedSkillNames(src.Skills) {
			s := src.Skills[sn]
			dir := filepath.Join(vendorRoot(agentDir), n, sn)
			status := "ok"
			if !exists(dir) {
				status = "MISSING"
			} else if h, _ := hashDir(dir); h != s.Hash {
				status = "EDITED locally"
			}
			if exists(filepath.Join(agentDir, "skills", sn, "SKILL.md")) {
				status += ", overridden by agent/skills/" + sn
			}
			why := ""
			if s.RequestedBy != "" {
				why = "  (needed by " + s.RequestedBy + ")"
			}
			fmt.Printf("  %-28s %s%s\n", sn, status, why)
		}
	}
	return nil
}

func vendorRemove(args []string) error {
	fs := flag.NewFlagSet("vendor remove", flag.ContinueOnError)
	usePersona := fs.Bool("persona", false, "remove from the active persona")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) == 0 {
		return errors.New("usage: geist vendor remove <source> [skill...]")
	}
	agentDir, _, err := vendorTarget(*usePersona)
	if err != nil {
		return err
	}
	lock, err := loadLock(agentDir)
	if err != nil {
		return err
	}
	name := pos[0]
	src, ok := lock.Sources[name]
	if !ok {
		return fmt.Errorf("no vendored source %q", name)
	}
	targets := pos[1:]
	if len(targets) == 0 {
		targets = sortedSkillNames(src.Skills)
	}
	for _, t := range targets {
		if _, ok := src.Skills[t]; !ok {
			return fmt.Errorf("%s does not vendor %q", name, t)
		}
		if by := src.Skills[t].RequestedBy; by != "" && !contains(targets, by) {
			warn("%s needs %s; it may stop working without it", by, t)
		}
		for other, s := range src.Skills {
			if s.RequestedBy == t && !contains(targets, other) {
				warn("%s was added because %s needs it; it stays (remove it too if unused)", other, t)
			}
		}
		if err := os.RemoveAll(filepath.Join(vendorRoot(agentDir), name, t)); err != nil {
			return err
		}
		delete(src.Skills, t)
		info("  removed %s/%s", name, t)
	}
	if len(src.Skills) == 0 {
		delete(lock.Sources, name)
		if err := os.RemoveAll(filepath.Join(vendorRoot(agentDir), name)); err != nil {
			return err
		}
	} else if err := writeVendorReadme(agentDir, name, src); err != nil {
		return err
	}
	if err := saveLock(agentDir, lock); err != nil {
		return err
	}
	info("Done. Run 'geist install' to unlink removed skills.")
	return nil
}

// ---------- geist skills ----------

func cmdSkills(args []string) error {
	if len(args) == 0 || args[0] != "list" {
		fmt.Print("Usage:\n  geist skills list    Every skill with its origin (own, vendored, persona) and what overrides what\n")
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
	cands := skillCandidates(layers(sh, p))
	winner := map[string]string{}
	for _, s := range cands {
		winner[s.Name] = s.Dir
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].Name < cands[j].Name })
	fmt.Printf("%-28s %-34s %s\n", "SKILL", "ORIGIN", "STATUS")
	for _, s := range cands {
		status := "active"
		if winner[s.Name] != s.Dir {
			status = "overridden"
		}
		fmt.Printf("%-28s %-34s %s\n", s.Name, s.Origin, status)
	}
	return nil
}
