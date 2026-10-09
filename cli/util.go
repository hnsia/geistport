package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// ---------- output ----------

var dryRun bool

func info(format string, a ...any) {
	prefix := ""
	if dryRun {
		prefix = "[dry-run] "
	}
	fmt.Printf(prefix+format+"\n", a...)
}

func warn(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "warning: "+format+"\n", a...)
}

// ---------- flags ----------

// parseArgs lets flags and positional arguments be mixed in any order.
func parseArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return pos, nil
		}
		if args[0] == "--" {
			return append(pos, args[1:]...), nil
		}
		pos = append(pos, args[0])
		args = args[1:]
	}
}

type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, splitList(v)...); return nil }

func splitList(v string) []string {
	var out []string
	for _, s := range strings.Split(v, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// ---------- paths ----------

func homeDir() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return os.Getenv("HOME")
	}
	return h
}

func expandHome(p string) string {
	if p == "~" {
		return homeDir()
	}
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(homeDir(), p[2:])
	}
	return p
}

// tildify shortens an absolute path under $HOME for display.
func tildify(p string) string {
	h := homeDir()
	if h != "" && (p == h || strings.HasPrefix(p, h+string(os.PathSeparator))) {
		return "~" + p[len(h):]
	}
	return p
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func realPath(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}

func today() string { return time.Now().Format("2006-01-02") }

// ---------- JSON ----------

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func writeJSON(path string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	return writeFile(path, buf.Bytes(), 0o644)
}

func writeFile(path string, b []byte, perm fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, b, perm)
}

// ---------- templates ----------

func renderVars(s string, vars map[string]string) string {
	keys := make([]string, 0, len(vars))
	for k := range vars {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		s = strings.ReplaceAll(s, "{{"+k+"}}", vars[k])
	}
	return s
}

// copyTemplate copies a template tree, substituting {{VARS}} in text files.
// It refuses to overwrite existing files.
func copyTemplate(src, dst string, vars map[string]string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		if d.Name() == ".DS_Store" {
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if exists(target) {
			return fmt.Errorf("refusing to overwrite %s", target)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Contains(b, []byte{0}) {
			b = []byte(renderVars(string(b), vars))
		}
		st, _ := d.Info()
		return writeFile(target, b, st.Mode().Perm())
	})
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	st, err := in.Stat()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, st.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		switch {
		case d.IsDir():
			return os.MkdirAll(target, 0o755)
		case d.Type()&fs.ModeSymlink != 0:
			l, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(l, target)
		default:
			return copyFile(path, target)
		}
	})
}

// ---------- managed blocks ----------

// Block styles: "md" uses HTML comments, "hash" uses # comments (TOML, shell).
func blockMarkers(id, style string) (string, string) {
	if style == "hash" {
		return "# >>> geist:" + id + " — managed by geist, edits inside are overwritten >>>",
			"# <<< geist:" + id + " <<<"
	}
	return "<!-- >>> geist:" + id + " — managed by geist, edits inside are overwritten >>> -->",
		"<!-- <<< geist:" + id + " <<< -->"
}

// splitBlock returns the text before, inside and after a managed block.
func splitBlock(text, id, style string) (before, inside, after string, found bool) {
	begin, end := blockMarkers(id, style)
	bi := strings.Index(text, begin)
	if bi < 0 {
		return text, "", "", false
	}
	ei := strings.Index(text[bi:], end)
	if ei < 0 {
		return text, "", "", false
	}
	ei += bi
	return text[:bi], text[bi+len(begin) : ei], text[ei+len(end):], true
}

// upsertBlock writes content into a managed block in path, creating the
// file if needed. Returns whether the file changed.
func upsertBlock(path, id, style, content string) (bool, error) {
	old := ""
	if b, err := os.ReadFile(path); err == nil {
		old = string(b)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	begin, end := blockMarkers(id, style)
	block := begin + "\n" + strings.TrimRight(content, "\n") + "\n" + end
	var next string
	if before, _, after, ok := splitBlock(old, id, style); ok {
		next = before + block + after
	} else {
		sep := ""
		switch {
		case old == "" || strings.HasSuffix(old, "\n\n"):
		case strings.HasSuffix(old, "\n"):
			sep = "\n"
		default:
			sep = "\n\n"
		}
		next = old + sep + block + "\n"
	}
	if next == old {
		return false, nil
	}
	if dryRun {
		return true, nil
	}
	return true, writeFile(path, []byte(next), 0o644)
}

func removeBlock(path, id, style string) (bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	before, _, after, ok := splitBlock(string(b), id, style)
	if !ok {
		return false, nil
	}
	next := strings.TrimRight(before, "\n") + "\n" + strings.TrimLeft(after, "\n")
	if strings.TrimSpace(next) == "" {
		next = ""
	}
	if dryRun {
		return true, nil
	}
	return true, os.WriteFile(path, []byte(next), 0o644)
}

// ---------- symlinks ----------

type linkResult int

const (
	linkCreated linkResult = iota
	linkUnchanged
	linkReplaced
	linkConflict
)

// ensureSymlink points link at target. A link is only replaced if it is
// already a symlink that geist owns (recorded in state); anything else the
// user put there is left alone and reported as a conflict.
func ensureSymlink(link, target string, owned bool) (linkResult, error) {
	fi, err := os.Lstat(link)
	if errors.Is(err, fs.ErrNotExist) {
		if dryRun {
			return linkCreated, nil
		}
		if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
			return linkConflict, err
		}
		return linkCreated, os.Symlink(target, link)
	}
	if err != nil {
		return linkConflict, err
	}
	if fi.Mode()&fs.ModeSymlink == 0 {
		return linkConflict, nil
	}
	cur, _ := os.Readlink(link)
	if cur == target {
		return linkUnchanged, nil
	}
	if !owned {
		return linkConflict, nil
	}
	if dryRun {
		return linkReplaced, nil
	}
	if err := os.Remove(link); err != nil {
		return linkConflict, err
	}
	return linkReplaced, os.Symlink(target, link)
}

// ---------- processes ----------

func run(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	s := strings.TrimSpace(string(out))
	if err != nil {
		if s != "" {
			return s, fmt.Errorf("%s %s: %v: %s", name, strings.Join(args, " "), err, s)
		}
		return s, fmt.Errorf("%s %s: %v", name, strings.Join(args, " "), err)
	}
	return s, nil
}

func git(dir string, args ...string) (string, error) { return run(dir, "git", args...) }

// ---------- misc ----------

var nameRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func slugify(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	dash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
