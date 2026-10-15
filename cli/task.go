package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var datePrefixRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-`)

type TaskRepo struct {
	Name     string `json:"name"`
	Branch   string `json:"branch"`
	Base     string `json:"base"`
	Worktree string `json:"worktree"` // relative to the task folder
	Clone    string `json:"clone"`    // absolute path of the main clone
}

type Task struct {
	ID       string     `json:"id"`
	Title    string     `json:"title"`
	Created  string     `json:"created"`
	Status   string     `json:"status"` // active | archived
	Archived string     `json:"archived,omitempty"`
	Repos    []TaskRepo `json:"repos"`
}

const taskUsage = `Usage:
  geist task new <slug> [-r repo]... [--branch NAME] [--base REF] [--title TEXT] [--no-date] [--no-fetch]
  geist task add <task> -r repo [--branch NAME] [--base REF] [--no-fetch]
  geist task list
  geist task path <task>
  geist task done <task> [--force] [--no-sessions] [--delete-branches]

A task is a folder in the persona's work/ with plan/notes and one git
worktree per repo under code/. 'done' checks for unpushed work, copies the
agent session transcripts, removes the worktrees and moves the folder to
archive/. <task> can be the full id or its slug.
`

func cmdTask(args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Print(taskUsage)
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
	switch args[0] {
	case "new":
		return taskNew(sh, p, args[1:])
	case "add":
		return taskAdd(sh, p, args[1:])
	case "list":
		return taskList(p)
	case "path":
		if len(args) != 2 {
			return errors.New("usage: geist task path <task>")
		}
		dir, err := findTaskDir(p, args[1])
		if err != nil {
			return err
		}
		fmt.Println(dir)
		return nil
	case "done":
		return taskDone(sh, p, args[1:])
	}
	return fmt.Errorf("unknown task subcommand %q\n\n%s", args[0], taskUsage)
}

func loadTask(dir string) (*Task, error) {
	t := &Task{}
	if err := readJSON(filepath.Join(dir, "task.json"), t); err != nil {
		return nil, err
	}
	return t, nil
}

func saveTask(dir string, t *Task) error { return writeJSON(filepath.Join(dir, "task.json"), t) }

func findTaskDir(p *Persona, key string) (string, error) {
	work := p.Path("work")
	if isDir(filepath.Join(work, key)) {
		return filepath.Join(work, key), nil
	}
	entries, _ := os.ReadDir(work)
	var matches []string
	for _, e := range entries {
		if e.IsDir() && strings.HasSuffix(e.Name(), "-"+key) {
			matches = append(matches, e.Name())
		}
	}
	switch len(matches) {
	case 1:
		return filepath.Join(work, matches[0]), nil
	case 0:
		return "", fmt.Errorf("no task %q in %s", key, tildify(work))
	}
	return "", fmt.Errorf("task %q is ambiguous: %s", key, strings.Join(matches, ", "))
}

type repoFlags struct {
	repos   multiFlag
	branch  *string
	base    *string
	noFetch *bool
}

func addRepoFlags(fs *flag.FlagSet) *repoFlags {
	rf := &repoFlags{}
	fs.Var(&rf.repos, "r", "repo name from repos.json (repeatable or comma-separated)")
	rf.branch = fs.String("branch", "", "branch name (default: persona branchPrefix + slug)")
	rf.base = fs.String("base", "", "start point (default: origin/<default branch>)")
	rf.noFetch = fs.Bool("no-fetch", false, "do not 'git fetch' before creating worktrees")
	return rf
}

func taskNew(sh *Shell, p *Persona, args []string) error {
	fs := flag.NewFlagSet("task new", flag.ContinueOnError)
	rf := addRepoFlags(fs)
	title := fs.String("title", "", "human title (default: the slug)")
	noDate := fs.Bool("no-date", false, "do not prefix the folder with today's date")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return errors.New("usage: geist task new <slug> [-r repo]...")
	}
	slug := slugify(pos[0])
	if slug == "" {
		return errors.New("task slug must contain letters or digits")
	}
	id := slug
	if !*noDate {
		id = today() + "-" + slug
	}
	dir := p.Path("work", id)
	if exists(dir) {
		return fmt.Errorf("task folder already exists: %s", tildify(dir))
	}
	t := &Task{ID: id, Title: *title, Created: today(), Status: "active"}
	if t.Title == "" {
		t.Title = pos[0]
	}
	vars := map[string]string{"TASK_ID": id, "TITLE": t.Title, "DATE": today(), "PERSONA": p.Name}
	if err := copyTemplate(sh.Path("templates", "task"), dir, vars); err != nil {
		return err
	}
	branch := *rf.branch
	if branch == "" {
		branch = p.Cfg.BranchPrefix + slug
	}
	if err := addRepos(p, t, dir, rf.repos, branch, *rf.base, !*rf.noFetch); err != nil {
		_ = saveTask(dir, t)
		_ = writeTaskReposBlock(dir, t)
		return err
	}
	if err := saveTask(dir, t); err != nil {
		return err
	}
	if err := writeTaskReposBlock(dir, t); err != nil {
		return err
	}
	info("Created task %s at %s", id, tildify(dir))
	fmt.Printf("\nStart a session for this task:\n  cd %s && claude    # or: codex / opencode\n", shQuote(dir))
	return nil
}

func taskAdd(sh *Shell, p *Persona, args []string) error {
	fs := flag.NewFlagSet("task add", flag.ContinueOnError)
	rf := addRepoFlags(fs)
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 || len(rf.repos) == 0 {
		return errors.New("usage: geist task add <task> -r repo")
	}
	dir, err := findTaskDir(p, pos[0])
	if err != nil {
		return err
	}
	t, err := loadTask(dir)
	if err != nil {
		return err
	}
	branch := *rf.branch
	if branch == "" && len(t.Repos) > 0 {
		branch = t.Repos[0].Branch
	}
	if branch == "" {
		branch = p.Cfg.BranchPrefix + datePrefixRe.ReplaceAllString(t.ID, "")
	}
	err = addRepos(p, t, dir, rf.repos, branch, *rf.base, !*rf.noFetch)
	if e := saveTask(dir, t); e != nil {
		return e
	}
	if e := writeTaskReposBlock(dir, t); e != nil {
		return e
	}
	return err
}

func addRepos(p *Persona, t *Task, dir string, names []string, branch, base string, fetch bool) error {
	if len(names) == 0 {
		return nil
	}
	repos, err := loadRepos(p)
	if err != nil {
		return err
	}
	var failed []string
	for _, name := range names {
		r, ok := findRepo(repos, name)
		if !ok {
			warn("repo %q is not in %s; add a pointer first", name, tildify(p.Path("repos.json")))
			failed = append(failed, name)
			continue
		}
		tr, err := addWorktree(p, r, dir, branch, base, fetch)
		if err != nil {
			warn("%s: %v", name, err)
			failed = append(failed, name)
			continue
		}
		t.Repos = append(t.Repos, tr)
		info("  worktree %s on branch %s (from %s)", tr.Worktree, tr.Branch, tr.Base)
	}
	if len(failed) > 0 {
		return fmt.Errorf("could not add: %s", strings.Join(failed, ", "))
	}
	return nil
}

func addWorktree(p *Persona, r Repo, taskDir, branch, base string, fetch bool) (TaskRepo, error) {
	clone, err := ensureClone(p, r)
	if err != nil {
		return TaskRepo{}, err
	}
	rel := filepath.Join("code", r.Name)
	wt := filepath.Join(taskDir, rel)
	if exists(wt) {
		return TaskRepo{}, fmt.Errorf("%s already exists", tildify(wt))
	}
	hasOrigin := false
	if out, err := git(clone, "remote"); err == nil && contains(strings.Fields(out), "origin") {
		hasOrigin = true
	}
	if fetch && hasOrigin {
		if _, err := git(clone, "fetch", "--prune", "origin"); err != nil {
			warn("%s: fetch failed, using local refs: %v", r.Name, err)
		}
	}
	if base == "" {
		base = resolveBase(clone, r.DefaultBranch, hasOrigin)
	}
	if _, err := git(clone, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch); err == nil {
		_, err = git(clone, "worktree", "add", wt, branch)
		if err != nil {
			return TaskRepo{}, err
		}
	} else if _, err := git(clone, "worktree", "add", "-b", branch, wt, base); err != nil {
		return TaskRepo{}, err
	}
	if n, err := copyWorktreeIncludes(clone, wt); err != nil {
		warn("%s: .worktreeinclude: %v", r.Name, err)
	} else if n > 0 {
		info("  copied %d gitignored file(s) listed in .worktreeinclude", n)
	}
	return TaskRepo{Name: r.Name, Branch: branch, Base: base, Worktree: rel, Clone: clone}, nil
}

func resolveBase(clone, def string, hasOrigin bool) string {
	verify := func(ref string) bool {
		_, err := git(clone, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
		return err == nil
	}
	if def == "" && hasOrigin {
		if out, err := git(clone, "symbolic-ref", "--short", "refs/remotes/origin/HEAD"); err == nil && verify(out) {
			return out
		}
	}
	candidates := []string{def}
	if def == "" {
		candidates = []string{"main", "master"}
	}
	for _, c := range candidates {
		if hasOrigin && verify("origin/"+c) {
			return "origin/" + c
		}
		if verify(c) {
			return c
		}
	}
	return "HEAD"
}

// copyWorktreeIncludes copies gitignored files matching .worktreeinclude
// (a subset of gitignore syntax) from the main clone into a new worktree —
// the same convention Claude Code uses for worktrees it creates.
func copyWorktreeIncludes(clone, wt string) (int, error) {
	b, err := os.ReadFile(filepath.Join(clone, ".worktreeinclude"))
	if err != nil {
		return 0, nil
	}
	var patterns []string
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			patterns = append(patterns, strings.TrimPrefix(strings.TrimSuffix(line, "/"), "/"))
		}
	}
	out, err := git(clone, "ls-files", "--others", "--ignored", "--exclude-standard", "--directory")
	if err != nil {
		return 0, err
	}
	n := 0
	for _, entry := range strings.Split(out, "\n") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		clean := strings.TrimSuffix(entry, "/")
		matched := false
		for _, pat := range patterns {
			target := filepath.Base(clean)
			if strings.Contains(pat, "/") {
				target = clean
			}
			if ok, _ := filepath.Match(pat, target); ok {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		src, dst := filepath.Join(clone, clean), filepath.Join(wt, clean)
		if exists(dst) {
			continue
		}
		if isDir(src) {
			err = copyTree(src, dst)
		} else {
			err = copyFile(src, dst)
		}
		if err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

func writeTaskReposBlock(dir string, t *Task) error {
	var b strings.Builder
	if len(t.Repos) == 0 {
		b.WriteString("_No repos yet. Add one with `geist task add " + t.ID + " -r <repo>`._\n")
	}
	for _, r := range t.Repos {
		fmt.Fprintf(&b, "- **%s**: `%s` — branch `%s` from `%s`. Read `%s/AGENTS.md` (if present) before editing.\n",
			r.Name, r.Worktree, r.Branch, r.Base, r.Worktree)
	}
	_, err := upsertBlock(filepath.Join(dir, "AGENTS.md"), "task-repos", "md", b.String())
	return err
}

func taskList(p *Persona) error {
	for _, section := range []string{"work", "archive"} {
		entries, _ := os.ReadDir(p.Path(section))
		var rows []string
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			t, err := loadTask(p.Path(section, e.Name()))
			if err != nil {
				continue
			}
			names := make([]string, len(t.Repos))
			for i, r := range t.Repos {
				names[i] = r.Name
			}
			rows = append(rows, fmt.Sprintf("  %-40s %s  [%s]", t.ID, t.Title, strings.Join(names, ", ")))
		}
		sort.Strings(rows)
		fmt.Printf("%s (%d):\n", section, len(rows))
		for _, r := range rows {
			fmt.Println(r)
		}
	}
	return nil
}

func taskDone(sh *Shell, p *Persona, args []string) error {
	fs := flag.NewFlagSet("task done", flag.ContinueOnError)
	force := fs.Bool("force", false, "archive even with uncommitted or unpushed work (it will be lost from the worktree)")
	noSessions := fs.Bool("no-sessions", false, "do not copy agent session transcripts")
	delBranches := fs.Bool("delete-branches", false, "also delete the local task branches")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return errors.New("usage: geist task done <task>")
	}
	dir, err := findTaskDir(p, pos[0])
	if err != nil {
		return err
	}
	t, err := loadTask(dir)
	if err != nil {
		return err
	}

	var problems []string
	for _, r := range t.Repos {
		wt := filepath.Join(dir, r.Worktree)
		if !exists(wt) {
			continue
		}
		if out, err := git(wt, "status", "--porcelain"); err == nil && out != "" {
			problems = append(problems, fmt.Sprintf("%s has uncommitted changes", r.Name))
		}
		if out, err := git(wt, "rev-list", "--count", "HEAD", "--not", "--remotes"); err == nil && out != "0" {
			problems = append(problems, fmt.Sprintf("%s has %s commit(s) that are on no remote", r.Name, out))
		}
	}
	if len(problems) > 0 && !*force {
		return fmt.Errorf("not archiving %s:\n  - %s\npush or commit first, or pass --force", t.ID, strings.Join(problems, "\n  - "))
	}

	if !*noSessions {
		n, err := harvestSessions(sh, p, dir, filepath.Join(dir, "sessions"))
		if err != nil {
			warn("copying sessions: %v", err)
		}
		info("Copied %d session file(s) into sessions/", n)
	}

	for _, r := range t.Repos {
		wt := filepath.Join(dir, r.Worktree)
		if exists(wt) {
			rmArgs := []string{"worktree", "remove", wt}
			if *force {
				rmArgs = []string{"worktree", "remove", "--force", wt}
			}
			if _, err := git(r.Clone, rmArgs...); err != nil {
				if !*force {
					return err
				}
				warn("%s: %v; deleting the folder", r.Name, err)
				_ = os.RemoveAll(wt)
			}
		}
		_, _ = git(r.Clone, "worktree", "prune")
		if *delBranches {
			delFlag := "-d"
			if *force {
				delFlag = "-D"
			}
			if _, err := git(r.Clone, "branch", delFlag, r.Branch); err != nil {
				warn("%s: kept branch %s: %v", r.Name, r.Branch, err)
			}
		}
		info("  removed worktree %s", r.Worktree)
	}
	_ = os.Remove(filepath.Join(dir, "code")) // only if empty

	t.Status, t.Archived = "archived", today()
	var lines []string
	for _, r := range t.Repos {
		lines = append(lines, fmt.Sprintf("- **%s**: branch `%s` (worktree removed; see links.md for the PR)", r.Name, r.Branch))
	}
	_, _ = upsertBlock(filepath.Join(dir, "AGENTS.md"), "task-repos", "md",
		"_Archived "+today()+". This task is finished; its code lives in the branches/PRs below._\n"+strings.Join(lines, "\n"))
	if err := saveTask(dir, t); err != nil {
		return err
	}
	dest := p.Path("archive", t.ID)
	for i := 2; exists(dest); i++ {
		dest = p.Path("archive", fmt.Sprintf("%s-%d", t.ID, i))
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	if err := os.Rename(dir, dest); err != nil {
		return err
	}
	info("Archived %s to %s", t.ID, tildify(dest))
	info("Add PR links to links.md and run the retrospective skill if you want a write-up.")
	return nil
}

// ---------- session transcripts ----------

type sessionSource struct{ tool, dir string }

func sessionSources() []sessionSource {
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		data = filepath.Join(homeDir(), ".local", "share")
	}
	return []sessionSource{
		{"claude", filepath.Join(claudeDir(), "projects")},
		{"codex", filepath.Join(codexDir(), "sessions")},
		{"opencode", filepath.Join(expandHome(data), "opencode", "storage")},
	}
}

// harvestSessions copies transcript files that mention the task folder.
// Tools record the session's working directory near the top of each file.
func harvestSessions(sh *Shell, p *Persona, taskDir, dest string) (int, error) {
	id := filepath.Base(taskDir)
	needleSet := map[string]bool{}
	for _, n := range []string{
		taskDir, realPath(taskDir),
		filepath.Join(sh.ActiveLink(), "work", id),
		filepath.Join(sh.PersonasDir(), filepath.Base(p.Root), "work", id),
	} {
		needleSet[n] = true
	}
	var needles [][]byte
	for n := range needleSet {
		needles = append(needles, []byte(n))
	}
	count := 0
	for _, src := range sessionSources() {
		if !isDir(src.dir) {
			continue
		}
		err := filepath.WalkDir(src.dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			ext := filepath.Ext(path)
			if ext != ".jsonl" && ext != ".json" {
				return nil
			}
			if !fileMentions(path, needles) {
				return nil
			}
			rel, _ := filepath.Rel(src.dir, path)
			if err := copyFile(path, filepath.Join(dest, src.tool, rel)); err != nil {
				return err
			}
			count++
			return nil
		})
		if err != nil {
			return count, err
		}
	}
	return count, nil
}

func fileMentions(path string, needles [][]byte) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	buf := make([]byte, 256*1024)
	n, _ := io.ReadFull(f, buf)
	buf = buf[:n]
	for _, nd := range needles {
		if bytes.Contains(buf, nd) {
			return true
		}
	}
	return false
}
