package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var allTools = []string{"claude", "codex", "opencode"}

// ---------- where each tool looks (respecting each tool's own env vars) ----------

func claudeDir() string {
	if v := os.Getenv("CLAUDE_CONFIG_DIR"); v != "" {
		return expandHome(v)
	}
	return filepath.Join(homeDir(), ".claude")
}

func codexDir() string {
	if v := os.Getenv("CODEX_HOME"); v != "" {
		return expandHome(v)
	}
	return filepath.Join(homeDir(), ".codex")
}

func opencodeDir() string {
	if v := os.Getenv("XDG_CONFIG_HOME"); v != "" {
		return filepath.Join(expandHome(v), "opencode")
	}
	return filepath.Join(homeDir(), ".config", "opencode")
}

// ~/.agents/skills is the cross-tool user skills folder (Codex, OpenCode).
func agentsSkillsDir() string { return filepath.Join(homeDir(), ".agents", "skills") }

// cliBinDir is where install links the geist command so it is on PATH:
// $GEIST_BIN_DIR, else $XDG_BIN_HOME, else ~/.local/bin.
func cliBinDir() string {
	for _, k := range []string{"GEIST_BIN_DIR", "XDG_BIN_HOME"} {
		if v := os.Getenv(k); v != "" {
			return expandHome(v)
		}
	}
	return filepath.Join(homeDir(), ".local", "bin")
}

func onPath(dir string) bool {
	want := realPath(dir)
	for _, d := range filepath.SplitList(os.Getenv("PATH")) {
		if d != "" && realPath(expandHome(d)) == want {
			return true
		}
	}
	return false
}

type toolTarget struct {
	skillsDir    string
	agentsDir    string
	agentExt     string
	instructions string
	render       func(Agent) string
}

func targetFor(tool string) toolTarget {
	switch tool {
	case "claude":
		return toolTarget{filepath.Join(claudeDir(), "skills"), filepath.Join(claudeDir(), "agents"), ".md",
			filepath.Join(claudeDir(), "CLAUDE.md"), renderClaudeAgent}
	case "codex":
		return toolTarget{agentsSkillsDir(), filepath.Join(codexDir(), "agents"), ".toml",
			filepath.Join(codexDir(), "AGENTS.md"), renderCodexAgent}
	default: // opencode
		return toolTarget{agentsSkillsDir(), filepath.Join(opencodeDir(), "agents"), ".md",
			filepath.Join(opencodeDir(), "AGENTS.md"), renderOpenCodeAgent}
	}
}

// providerConfig is agent/providers/<tool>/provider.json.
type providerConfig struct {
	Enabled   *bool  `json:"enabled,omitempty"`
	MCPLayout string `json:"mcpLayout,omitempty"` // opencode only: "v2" (mcp.servers) or "v1" (mcp)
}

func loadProvider(sh *Shell, tool string) providerConfig {
	var pc providerConfig
	_ = readJSON(sh.Path("agent", "providers", tool, "provider.json"), &pc)
	return pc
}

func selectTools(sh *Shell, flagVal string) ([]string, error) {
	if flagVal != "" {
		tools := splitList(flagVal)
		for _, t := range tools {
			if !contains(allTools, t) {
				return nil, fmt.Errorf("unknown tool %q (known: %s)", t, strings.Join(allTools, ", "))
			}
		}
		return tools, nil
	}
	var tools []string
	for _, t := range allTools {
		pc := loadProvider(sh, t)
		if pc.Enabled != nil && !*pc.Enabled {
			continue
		}
		if _, err := exec.LookPath(t); err == nil {
			tools = append(tools, t)
		}
	}
	return tools, nil
}

// ---------- install ----------

type installer struct {
	sh        *Shell
	p         *Persona
	prev      *State
	next      *State
	conflicts []string
}

func (in *installer) link(link, target string) {
	if contains(in.next.Links, link) {
		return // already handled (e.g. ~/.agents/skills shared by codex and opencode)
	}
	res, err := ensureSymlink(link, target, contains(in.prev.Links, link))
	if err != nil {
		warn("%s: %v", tildify(link), err)
		return
	}
	switch res {
	case linkCreated:
		info("  link    %s", tildify(link))
	case linkReplaced:
		info("  relink  %s", tildify(link))
	case linkConflict:
		in.conflicts = append(in.conflicts, link)
		warn("%s already exists and is not managed by geist; left alone", tildify(link))
		return
	}
	in.next.Links = append(in.next.Links, link)
}

func (in *installer) block(path, id, style, content string) {
	changed, err := upsertBlock(path, id, style, content)
	if err != nil {
		warn("%s: %v", tildify(path), err)
		return
	}
	if changed {
		info("  block   %s (geist:%s)", tildify(path), id)
	}
	in.next.Blocks = append(in.next.Blocks, BlockRef{path, id, style})
}

func (in *installer) writeGenerated(path, content string) {
	if dryRun {
		return
	}
	if err := writeFile(path, []byte(content), 0o644); err != nil {
		warn("%s: %v", path, err)
	}
}

func renderInstructions(sh *Shell, p *Persona) (string, error) {
	b, err := os.ReadFile(sh.Path("agent", "instructions", "global.md"))
	if err != nil {
		return "", err
	}
	vars := map[string]string{"SHELL_ROOT": sh.Root, "PERSONA_ROOT": "(no persona yet — run 'geist persona init <name>')", "PERSONA_NAME": "none"}
	text := string(b)
	if p != nil {
		vars["PERSONA_ROOT"] = p.Root
		vars["PERSONA_NAME"] = p.Name
		if extra, err := os.ReadFile(p.Path("agent", "instructions", "persona.md")); err == nil {
			text = strings.TrimRight(text, "\n") + "\n\n" + string(extra)
		}
	}
	return renderVars(text, vars), nil
}

func cmdInstall(args []string) error {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	fs.BoolVar(&dryRun, "dry-run", false, "show what would change without changing anything")
	toolsFlag := fs.String("tools", "", "comma-separated tools (claude,codex,opencode); default: those found on PATH")
	skipMCP := fs.Bool("skip-mcp", false, "do not touch MCP configuration")
	noBin := fs.Bool("no-bin", false, "do not link the geist command onto PATH (removes a link made earlier)")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	sh, err := loadShell()
	if err != nil {
		return err
	}
	p, err := sh.ActivePersona()
	if err != nil {
		return err
	}
	if p == nil {
		warn("no active persona; installing the shell layer only")
	}
	tools, err := selectTools(sh, *toolsFlag)
	if err != nil {
		return err
	}
	if len(tools) == 0 {
		return errors.New("no supported tools found on PATH (claude, codex, opencode); use --tools to force")
	}

	ls := layers(sh, p)
	skills := collectSkills(ls)
	agents, err := collectAgents(ls)
	if err != nil {
		return err
	}
	servers, err := loadMCP(ls)
	if err != nil {
		return err
	}
	instructions, err := renderInstructions(sh, p)
	if err != nil {
		return err
	}

	prev := sh.LoadState()
	next := &State{Tools: tools}
	if p != nil {
		next.Persona = p.Name
	}
	in := &installer{sh: sh, p: p, prev: prev, next: next}
	in.writeGenerated(filepath.Join(sh.GeneratedDir(), "instructions.md"), instructions)

	if !*noBin {
		dir := cliBinDir()
		info("cli:")
		in.link(filepath.Join(dir, "geist"), sh.Path("bin", "geist"))
		if !onPath(dir) {
			warn("%s is not on your PATH; add it (or set GEIST_BIN_DIR to a folder that is)", tildify(dir))
		}
	}

	for _, tool := range tools {
		t := targetFor(tool)
		info("%s:", tool)
		for _, s := range skills {
			in.link(filepath.Join(t.skillsDir, s.Name), s.Dir)
		}
		for _, a := range agents {
			gen := filepath.Join(sh.GeneratedDir(), tool, "agents", a.Name+t.agentExt)
			in.writeGenerated(gen, t.render(a))
			in.link(filepath.Join(t.agentsDir, a.Name+t.agentExt), gen)
		}
		in.block(t.instructions, "instructions", "md", instructions)
		if !*skipMCP {
			switch tool {
			case "claude":
				in.claudeMCP(servers)
			case "codex":
				in.codexMCP(servers)
			case "opencode":
				in.opencodeMCP(servers)
			}
		}
	}
	if *skipMCP { // keep MCP bookkeeping from the previous run
		next.ClaudeMCP, next.ClaudeMCPJSON, next.OpenCodeMCP, next.OpenCodeCfg, next.OpenCodeMCPLayout =
			prev.ClaudeMCP, prev.ClaudeMCPJSON, prev.OpenCodeMCP, prev.OpenCodeCfg, prev.OpenCodeMCPLayout
		for _, b := range prev.Blocks {
			if b.ID == "mcp" {
				next.Blocks = append(next.Blocks, b)
			}
		}
	}
	in.prune()

	if refs := envRefs(servers); len(refs) > 0 {
		var missing []string
		envFile := map[string]string{}
		if p != nil {
			envFile, _ = readDotenv(p.Path("persona.env"))
		}
		for _, r := range refs {
			if os.Getenv(r) == "" && envFile[r] == "" {
				missing = append(missing, r)
			}
		}
		if len(missing) > 0 {
			warn("MCP servers reference unset variables: %s (put them in persona.env and load with eval \"$(geist env)\")", strings.Join(missing, ", "))
		}
	}
	if len(in.conflicts) > 0 {
		warn("%d path(s) were left alone because something else is there; see above", len(in.conflicts))
	}
	if dryRun {
		info("Dry run complete; nothing was changed.")
		return nil
	}
	if err := sh.SaveState(next); err != nil {
		return err
	}
	info("Installed for: %s. Restart running sessions to pick up changes.", strings.Join(tools, ", "))
	return nil
}

// prune removes links and blocks from the previous install that are no
// longer wanted (e.g. a skill was deleted or a tool was dropped).
func (in *installer) prune() {
	header := false
	once := func() {
		if !header {
			info("cleanup:")
			header = true
		}
	}
	for _, l := range in.prev.Links {
		if contains(in.next.Links, l) {
			continue
		}
		if fi, err := os.Lstat(l); err == nil && fi.Mode()&os.ModeSymlink != 0 {
			once()
			info("  unlink  %s", tildify(l))
			if !dryRun {
				_ = os.Remove(l)
			}
		}
	}
	for _, b := range in.prev.Blocks {
		keep := false
		for _, nb := range in.next.Blocks {
			if nb == b {
				keep = true
			}
		}
		if !keep {
			once()
			if changed, _ := removeBlock(b.Path, b.ID, b.Style); changed {
				info("  unblock %s (geist:%s)", tildify(b.Path), b.ID)
			}
		}
	}
	// MCP entries from tools no longer selected
	if !contains(in.next.Tools, "claude") && len(in.prev.ClaudeMCP) > 0 {
		removeClaudeMCP(in.prev.ClaudeMCP)
	}
	if !contains(in.next.Tools, "opencode") && len(in.prev.OpenCodeMCP) > 0 {
		removeOpenCodeMCP(in.prev.OpenCodeCfg, in.prev.OpenCodeMCPLayout, in.prev.OpenCodeMCP)
	}
}

// ---------- MCP: Claude Code (via its CLI, user scope) ----------

func (in *installer) claudeMCP(servers []NamedServer) {
	var desired []NamedServer
	for _, s := range servers {
		if s.forTool("claude") {
			desired = append(desired, s)
		}
	}
	_, lookErr := exec.LookPath("claude")
	names := make([]string, 0, len(desired))
	for _, s := range desired {
		names = append(names, s.Name)
	}
	for _, old := range in.prev.ClaudeMCP {
		if !contains(names, old) {
			removeClaudeMCP([]string{old})
		}
	}
	for _, s := range desired {
		js, err := renderClaudeMCP(s)
		if err != nil {
			warn("claude mcp %s: %v", s.Name, err)
			continue
		}
		owned := contains(in.prev.ClaudeMCP, s.Name)
		if owned && in.prev.ClaudeMCPJSON[s.Name] == js {
			in.next.ClaudeMCP = append(in.next.ClaudeMCP, s.Name)
			in.next.setClaudeJSON(s.Name, js)
			continue // unchanged since the last install
		}
		if lookErr != nil || dryRun {
			info("  mcp     claude mcp add-json -s user %s %s", s.Name, shQuote(js))
			if owned {
				in.next.ClaudeMCP = append(in.next.ClaudeMCP, s.Name)
				in.next.setClaudeJSON(s.Name, in.prev.ClaudeMCPJSON[s.Name])
			}
			continue
		}
		if owned {
			_, _ = run("", "claude", "mcp", "remove", "-s", "user", s.Name)
		}
		if out, err := run("", "claude", "mcp", "add-json", "-s", "user", s.Name, js); err != nil {
			if strings.Contains(strings.ToLower(out), "already exists") {
				warn("Claude already has a user MCP server named %q that geist does not manage; left alone", s.Name)
			} else {
				warn("claude mcp add-json %s: %v", s.Name, err)
			}
			continue
		}
		info("  mcp     %s (claude, user scope)", s.Name)
		in.next.ClaudeMCP = append(in.next.ClaudeMCP, s.Name)
		in.next.setClaudeJSON(s.Name, js)
	}
	if lookErr != nil {
		warn("claude is not on PATH; run the commands above yourself")
	}
}

func removeClaudeMCP(names []string) {
	if _, err := exec.LookPath("claude"); err != nil {
		for _, n := range names {
			info("  mcp     claude mcp remove -s user %s   # run manually", n)
		}
		return
	}
	for _, n := range names {
		info("  mcp-rm  %s (claude)", n)
		if !dryRun {
			_, _ = run("", "claude", "mcp", "remove", "-s", "user", n)
		}
	}
}

// ---------- MCP: Codex (managed block in config.toml) ----------

func (in *installer) codexMCP(servers []NamedServer) {
	path := filepath.Join(codexDir(), "config.toml")
	existing := ""
	if b, err := os.ReadFile(path); err == nil {
		before, _, after, _ := splitBlock(string(b), "mcp", "hash")
		existing = before + after
	}
	var parts []string
	for _, s := range servers {
		if !s.forTool("codex") {
			continue
		}
		hdr := regexp.MustCompile(`(?m)^\s*\[mcp_servers\.` + regexp.QuoteMeta(tomlKey(s.Name)) + `\]`)
		if hdr.MatchString(existing) {
			warn("%s already defines [mcp_servers.%s] outside the geist block; left alone", tildify(path), s.Name)
			continue
		}
		toml, problems := renderCodexMCP(s)
		for _, pr := range problems {
			warn("codex mcp %s: %s", s.Name, pr)
		}
		if s.Description != "" {
			toml = "# " + s.Description + "\n" + toml
		}
		parts = append(parts, toml)
	}
	if len(parts) == 0 {
		return // prune() removes a stale block
	}
	in.block(path, "mcp", "hash", strings.Join(parts, "\n"))
}

// ---------- MCP: OpenCode (merge into opencode.json) ----------

func openCodeContainer(cfg map[string]any, layout string, create bool) map[string]any {
	mcp, _ := cfg["mcp"].(map[string]any)
	if mcp == nil {
		if !create {
			return nil
		}
		mcp = map[string]any{}
		cfg["mcp"] = mcp
	}
	if layout == "v1" {
		return mcp
	}
	servers, _ := mcp["servers"].(map[string]any)
	if servers == nil && create {
		servers = map[string]any{}
		mcp["servers"] = servers
	}
	return servers
}

func detectOpenCodeLayout(cfg map[string]any, fallback string) string {
	if mcp, ok := cfg["mcp"].(map[string]any); ok {
		if _, ok := mcp["servers"].(map[string]any); ok {
			return "v2"
		}
		for _, v := range mcp {
			if m, ok := v.(map[string]any); ok {
				if _, ok := m["type"]; ok {
					return "v1"
				}
			}
		}
	}
	if fallback == "" {
		return "v2"
	}
	return fallback
}

func (in *installer) opencodeMCP(servers []NamedServer) {
	dir := opencodeDir()
	path := filepath.Join(dir, "opencode.json")
	var desired []NamedServer
	for _, s := range servers {
		if s.forTool("opencode") {
			desired = append(desired, s)
		}
	}
	if len(desired) == 0 && len(in.prev.OpenCodeMCP) == 0 {
		return
	}
	snippet := func(reason string) {
		out := map[string]any{}
		for _, s := range desired {
			out[s.Name] = renderOpenCodeMCP(s)
		}
		gen := filepath.Join(in.sh.GeneratedDir(), "opencode", "mcp.json")
		b, _ := json.MarshalIndent(out, "", "  ")
		in.writeGenerated(gen, string(b)+"\n")
		warn("%s; add the servers in %s to your OpenCode config by hand", reason, tildify(gen))
	}
	if !exists(path) && exists(filepath.Join(dir, "opencode.jsonc")) {
		snippet("OpenCode uses opencode.jsonc, which geist does not edit")
		return
	}
	cfg := map[string]any{}
	if b, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(b, &cfg); err != nil {
			snippet(tildify(path) + " is not plain JSON (comments?)")
			return
		}
	} else {
		cfg["$schema"] = "https://opencode.ai/config.json"
	}
	layout := detectOpenCodeLayout(cfg, loadProvider(in.sh, "opencode").MCPLayout)
	container := openCodeContainer(cfg, layout, true)
	changed := false
	names := []string{}
	for _, s := range desired {
		names = append(names, s.Name)
	}
	for _, old := range in.prev.OpenCodeMCP {
		if !contains(names, old) {
			delete(container, old)
			changed = true
		}
	}
	for _, s := range desired {
		cur, taken := container[s.Name]
		if taken && !contains(in.prev.OpenCodeMCP, s.Name) {
			warn("%s already has an MCP server %q that geist does not manage; left alone", tildify(path), s.Name)
			continue
		}
		want := renderOpenCodeMCP(s)
		in.next.OpenCodeMCP = append(in.next.OpenCodeMCP, s.Name)
		if a, _ := json.Marshal(cur); taken && string(a) == mustJSON(want) {
			continue
		}
		container[s.Name] = want
		changed = true
	}
	in.next.OpenCodeCfg, in.next.OpenCodeMCPLayout = path, layout
	if !changed {
		return
	}
	info("  mcp     %s (opencode, layout %s): %s", tildify(path), layout, strings.Join(in.next.OpenCodeMCP, ", "))
	if dryRun {
		return
	}
	if exists(path) && !exists(path+".geist-backup") {
		_ = copyFile(path, path+".geist-backup")
	}
	if err := writeJSON(path, cfg); err != nil {
		warn("%s: %v", path, err)
	}
}

func removeOpenCodeMCP(path, layout string, names []string) {
	if path == "" || len(names) == 0 {
		return
	}
	cfg := map[string]any{}
	if err := readJSON(path, &cfg); err != nil {
		return
	}
	container := openCodeContainer(cfg, layout, false)
	if container == nil {
		return
	}
	for _, n := range names {
		delete(container, n)
	}
	info("  mcp-rm  %s from %s", strings.Join(names, ", "), tildify(path))
	if !dryRun {
		_ = writeJSON(path, cfg)
	}
}

// ---------- uninstall ----------

func cmdUninstall(args []string) error {
	fs := flag.NewFlagSet("uninstall", flag.ContinueOnError)
	fs.BoolVar(&dryRun, "dry-run", false, "show what would be removed")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	sh, err := loadShell()
	if err != nil {
		return err
	}
	st := sh.LoadState()
	links := append([]string(nil), st.Links...)
	sort.Strings(links)
	for _, l := range links {
		if fi, err := os.Lstat(l); err == nil && fi.Mode()&os.ModeSymlink != 0 {
			info("unlink  %s", tildify(l))
			if !dryRun {
				_ = os.Remove(l)
			}
		}
	}
	for _, b := range st.Blocks {
		if changed, _ := removeBlock(b.Path, b.ID, b.Style); changed {
			info("unblock %s (geist:%s)", tildify(b.Path), b.ID)
		}
	}
	if len(st.ClaudeMCP) > 0 {
		removeClaudeMCP(st.ClaudeMCP)
	}
	removeOpenCodeMCP(st.OpenCodeCfg, st.OpenCodeMCPLayout, st.OpenCodeMCP)
	if dryRun {
		info("Dry run complete; nothing was changed.")
		return nil
	}
	if err := os.Remove(sh.statePath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	info("Uninstalled.")
	return nil
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
