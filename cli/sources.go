package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Layer is one source of agent material: the shell, then the persona.
// Later layers override earlier ones by name.
type Layer struct {
	Name string // "shell" or "persona"
	Dir  string // the layer's agent/ directory
}

func layers(sh *Shell, p *Persona) []Layer {
	ls := []Layer{{"shell", sh.Path("agent")}}
	if p != nil {
		ls = append(ls, Layer{"persona", p.Path("agent")})
	}
	return ls
}

// ---------- skills ----------

// Skill is one skill folder. Origin says where it came from:
// "shell", "persona", "shell vendor:<source>" or "persona vendor:<source>".
type Skill struct {
	Name   string
	Dir    string
	Layer  string
	Origin string
}

// skillCandidates lists every skill folder in precedence order (lowest
// first): per layer, vendored sources, then the layer's own skills.
// Later entries override earlier ones with the same name.
func skillCandidates(ls []Layer) []Skill {
	var out []Skill
	scan := func(dir, layer, origin string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			sd := filepath.Join(dir, e.Name())
			if !isDir(sd) || !exists(filepath.Join(sd, "SKILL.md")) {
				continue
			}
			out = append(out, Skill{Name: e.Name(), Dir: realPath(sd), Layer: layer, Origin: origin})
		}
	}
	for _, l := range ls {
		vendorRoot := filepath.Join(l.Dir, "vendor")
		sources, _ := os.ReadDir(vendorRoot)
		for _, src := range sources {
			if src.IsDir() {
				scan(filepath.Join(vendorRoot, src.Name()), l.Name, l.Name+" vendor:"+src.Name())
			}
		}
		scan(filepath.Join(l.Dir, "skills"), l.Name, l.Name)
	}
	return out
}

// collectSkills returns the effective skill set (one per name).
func collectSkills(ls []Layer) []Skill {
	byName := map[string]Skill{}
	for _, s := range skillCandidates(ls) {
		if !nameRe.MatchString(s.Name) {
			warn("skill folder %q is not lowercase-hyphenated; some tools (OpenCode) will reject it", s.Name)
		}
		if prev, ok := byName[s.Name]; ok {
			info("note: skill %q from %s overrides the copy from %s", s.Name, s.Origin, prev.Origin)
		}
		byName[s.Name] = s
	}
	out := make([]Skill, 0, len(byName))
	for _, s := range byName {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// ---------- subagents ----------

// Agent is a canonical, tool-neutral subagent definition: a markdown file
// with flat frontmatter. Keys prefixed with "claude.", "codex." or
// "opencode." are passed only to that tool.
type Agent struct {
	Name        string
	Description string
	Body        string
	Source      string
	Layer       string
	Extra       map[string]map[string]string // tool -> key -> raw value
}

func parseFrontmatter(text string) (map[string]string, []string, string) {
	fm := map[string]string{}
	var order []string
	if !strings.HasPrefix(text, "---\n") {
		return fm, order, text
	}
	rest := text[4:]
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return fm, order, text
	}
	head, body := rest[:end], rest[end+4:]
	body = strings.TrimPrefix(strings.TrimPrefix(body, "\r"), "\n")
	for _, line := range strings.Split(head, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if len(v) >= 2 && ((v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'')) {
			if uq, err := strconv.Unquote(v); err == nil && v[0] == '"' {
				v = uq
			} else {
				v = v[1 : len(v)-1]
			}
		}
		fm[k] = v
		order = append(order, k)
	}
	return fm, order, body
}

func collectAgents(ls []Layer) ([]Agent, error) {
	byName := map[string]Agent{}
	for _, l := range ls {
		files, _ := filepath.Glob(filepath.Join(l.Dir, "agents", "*.md"))
		for _, f := range files {
			if strings.EqualFold(filepath.Base(f), "README.md") {
				continue
			}
			b, err := os.ReadFile(f)
			if err != nil {
				return nil, err
			}
			fm, order, body := parseFrontmatter(string(b))
			a := Agent{Name: fm["name"], Description: fm["description"], Body: body, Source: f, Layer: l.Name,
				Extra: map[string]map[string]string{}}
			if a.Name == "" {
				a.Name = strings.TrimSuffix(filepath.Base(f), ".md")
			}
			if a.Description == "" {
				return nil, fmt.Errorf("%s: frontmatter needs a description", f)
			}
			for _, k := range order {
				for _, tool := range []string{"claude", "codex", "opencode"} {
					if strings.HasPrefix(k, tool+".") {
						if a.Extra[tool] == nil {
							a.Extra[tool] = map[string]string{}
						}
						a.Extra[tool][strings.TrimPrefix(k, tool+".")] = fm[k]
					}
				}
			}
			if prev, ok := byName[a.Name]; ok {
				warn("agent %q in %s overrides the %s copy", a.Name, l.Name, prev.Layer)
			}
			byName[a.Name] = a
		}
	}
	out := make([]Agent, 0, len(byName))
	for _, a := range byName {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func yamlQuote(s string) string {
	b, _ := json.Marshal(s) // JSON strings are valid YAML double-quoted scalars
	return string(b)
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

const generatedNote = "Generated by geist from %s — edit the source and run 'geist install'."

func renderClaudeAgent(a Agent) string {
	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "name: %s\n", a.Name)
	fmt.Fprintf(&b, "description: %s\n", yamlQuote(a.Description))
	for _, k := range sortedKeys(a.Extra["claude"]) {
		fmt.Fprintf(&b, "%s: %s\n", k, a.Extra["claude"][k])
	}
	b.WriteString("---\n\n")
	fmt.Fprintf(&b, "<!-- "+generatedNote+" -->\n\n", tildify(a.Source))
	b.WriteString(strings.TrimSpace(a.Body))
	b.WriteString("\n")
	return b.String()
}

func renderOpenCodeAgent(a Agent) string {
	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "description: %s\n", yamlQuote(a.Description))
	extra := a.Extra["opencode"]
	if _, ok := extra["mode"]; !ok {
		b.WriteString("mode: subagent\n")
	}
	nested := map[string]map[string]string{}
	for _, k := range sortedKeys(extra) {
		if parent, child, ok := strings.Cut(k, "."); ok {
			if nested[parent] == nil {
				nested[parent] = map[string]string{}
			}
			nested[parent][child] = extra[k]
			continue
		}
		fmt.Fprintf(&b, "%s: %s\n", k, extra[k])
	}
	parents := make([]string, 0, len(nested))
	for k := range nested {
		parents = append(parents, k)
	}
	sort.Strings(parents)
	for _, parent := range parents {
		fmt.Fprintf(&b, "%s:\n", parent)
		for _, k := range sortedKeys(nested[parent]) {
			fmt.Fprintf(&b, "  %s: %s\n", k, nested[parent][k])
		}
	}
	b.WriteString("---\n\n")
	fmt.Fprintf(&b, "<!-- "+generatedNote+" -->\n\n", tildify(a.Source))
	b.WriteString(strings.TrimSpace(a.Body))
	b.WriteString("\n")
	return b.String()
}

func tomlString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		case '\r':
			b.WriteString(`\r`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&b, `\u%04X`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func tomlMultiline(s string) string {
	if !strings.Contains(s, "'''") {
		return "'''\n" + s + "'''"
	}
	esc := strings.ReplaceAll(s, `\`, `\\`)
	esc = strings.ReplaceAll(esc, `"`, `\"`)
	return "\"\"\"\n" + esc + "\"\"\""
}

func tomlValue(v string) string {
	if v == "true" || v == "false" {
		return v
	}
	if _, err := strconv.ParseFloat(v, 64); err == nil {
		return v
	}
	if strings.HasPrefix(v, "[") || strings.HasPrefix(v, "{") {
		return v // already TOML
	}
	return tomlString(v)
}

func renderCodexAgent(a Agent) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# "+generatedNote+"\n", tildify(a.Source))
	fmt.Fprintf(&b, "name = %s\n", tomlString(a.Name))
	fmt.Fprintf(&b, "description = %s\n", tomlString(a.Description))
	for _, k := range sortedKeys(a.Extra["codex"]) {
		fmt.Fprintf(&b, "%s = %s\n", k, tomlValue(a.Extra["codex"][k]))
	}
	body := strings.TrimSpace(a.Body) + "\n"
	fmt.Fprintf(&b, "developer_instructions = %s\n", tomlMultiline(body))
	return b.String()
}

// ---------- MCP servers ----------

// MCPServer is the tool-neutral MCP definition used in agent/mcp/servers.json.
// Values in env and headers may reference environment variables as ${NAME};
// secrets are never written into tool configs.
type MCPServer struct {
	Description string            `json:"description,omitempty"`
	Enabled     *bool             `json:"enabled,omitempty"`
	Tools       []string          `json:"tools,omitempty"` // limit to these tools; empty = all
	Transport   string            `json:"transport,omitempty"`
	Command     string            `json:"command,omitempty"`
	Args        []string          `json:"args,omitempty"`
	Env         map[string]string `json:"env,omitempty"`
	URL         string            `json:"url,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
}

type MCPFile struct {
	Servers map[string]MCPServer `json:"servers"`
}

func (m MCPServer) isPatch() bool { return m.Transport == "" && m.Command == "" && m.URL == "" }

func (m MCPServer) enabled() bool { return m.Enabled == nil || *m.Enabled }

func (m MCPServer) forTool(tool string) bool { return len(m.Tools) == 0 || contains(m.Tools, tool) }

func (m MCPServer) transport() string {
	if m.Transport != "" {
		return m.Transport
	}
	if m.URL != "" {
		return "http"
	}
	return "stdio"
}

type NamedServer struct {
	Name string
	MCPServer
}

// loadMCP merges servers.json from each layer. A persona entry that only sets
// "enabled" and/or "tools" patches the shell entry; a full entry replaces it.
func loadMCP(ls []Layer) ([]NamedServer, error) {
	merged := map[string]MCPServer{}
	for _, l := range ls {
		path := filepath.Join(l.Dir, "mcp", "servers.json")
		if !exists(path) {
			continue
		}
		var f MCPFile
		if err := readJSON(path, &f); err != nil {
			return nil, err
		}
		for name, srv := range f.Servers {
			if prev, ok := merged[name]; ok && srv.isPatch() {
				if srv.Enabled != nil {
					prev.Enabled = srv.Enabled
				}
				if srv.Tools != nil {
					prev.Tools = srv.Tools
				}
				merged[name] = prev
				continue
			}
			if srv.isPatch() {
				warn("%s: MCP server %q has no command or url; skipped", path, name)
				continue
			}
			merged[name] = srv
		}
	}
	var out []NamedServer
	for name, srv := range merged {
		if srv.enabled() {
			out = append(out, NamedServer{name, srv})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

var envRefRe = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

func envRefs(servers []NamedServer) []string {
	set := map[string]bool{}
	for _, s := range servers {
		for _, v := range s.Env {
			for _, m := range envRefRe.FindAllStringSubmatch(v, -1) {
				set[m[1]] = true
			}
		}
		for _, v := range s.Headers {
			for _, m := range envRefRe.FindAllStringSubmatch(v, -1) {
				set[m[1]] = true
			}
		}
	}
	var out []string
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Claude Code: JSON for 'claude mcp add-json'. Claude expands ${VAR} itself.
func renderClaudeMCP(s NamedServer) (string, error) {
	m := map[string]any{}
	if s.transport() == "stdio" {
		m["type"] = "stdio"
		m["command"] = s.Command
		m["args"] = s.Args
		if len(s.Env) > 0 {
			m["env"] = s.Env
		}
	} else {
		m["type"] = s.transport()
		m["url"] = s.URL
		if len(s.Headers) > 0 {
			m["headers"] = s.Headers
		}
	}
	b, err := json.Marshal(m)
	return string(b), err
}

// OpenCode: uses {env:NAME} substitution.
func toOpenCodeEnv(v string) string { return envRefRe.ReplaceAllString(v, "{env:$1}") }

func renderOpenCodeMCP(s NamedServer) map[string]any {
	conv := func(in map[string]string) map[string]string {
		out := map[string]string{}
		for k, v := range in {
			out[k] = toOpenCodeEnv(v)
		}
		return out
	}
	if s.transport() == "stdio" {
		m := map[string]any{"type": "local", "command": append([]string{s.Command}, s.Args...)}
		if len(s.Env) > 0 {
			m["environment"] = conv(s.Env)
		}
		return m
	}
	m := map[string]any{"type": "remote", "url": s.URL}
	if len(s.Headers) > 0 {
		m["headers"] = conv(s.Headers)
	}
	return m
}

var bareKeyRe = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func tomlKey(k string) string {
	if bareKeyRe.MatchString(k) {
		return k
	}
	return tomlString(k)
}

func tomlInlineTable(m map[string]string) string {
	parts := make([]string, 0, len(m))
	for _, k := range sortedKeys(m) {
		parts = append(parts, tomlKey(k)+" = "+tomlString(m[k]))
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

func tomlArray(list []string) string {
	parts := make([]string, len(list))
	for i, v := range list {
		parts[i] = tomlString(v)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// Codex: secrets are passed by name (env_vars, bearer_token_env_var,
// env_http_headers) because config.toml does not expand ${VAR}.
func renderCodexMCP(s NamedServer) (string, []string) {
	var b strings.Builder
	var problems []string
	fmt.Fprintf(&b, "[mcp_servers.%s]\n", tomlKey(s.Name))
	if s.transport() == "stdio" {
		fmt.Fprintf(&b, "command = %s\n", tomlString(s.Command))
		if len(s.Args) > 0 {
			fmt.Fprintf(&b, "args = %s\n", tomlArray(s.Args))
		}
		literal := map[string]string{}
		var pass []string
		for _, k := range sortedKeys(s.Env) {
			v := s.Env[k]
			if m := envRefRe.FindStringSubmatch(v); m != nil {
				if v == "${"+k+"}" {
					pass = append(pass, k)
				} else {
					problems = append(problems, fmt.Sprintf("env %s=%s: Codex can only forward a variable under its own name; rename it to %s=${%s}", k, v, k, k))
				}
				continue
			}
			literal[k] = v
		}
		if len(literal) > 0 {
			fmt.Fprintf(&b, "env = %s\n", tomlInlineTable(literal))
		}
		if len(pass) > 0 {
			fmt.Fprintf(&b, "env_vars = %s\n", tomlArray(pass))
		}
	} else {
		fmt.Fprintf(&b, "url = %s\n", tomlString(s.URL))
		literal := map[string]string{}
		fromEnv := map[string]string{}
		for _, k := range sortedKeys(s.Headers) {
			v := s.Headers[k]
			if strings.EqualFold(k, "Authorization") {
				if m := regexp.MustCompile(`^Bearer \$\{([A-Za-z_][A-Za-z0-9_]*)\}$`).FindStringSubmatch(v); m != nil {
					fmt.Fprintf(&b, "bearer_token_env_var = %s\n", tomlString(m[1]))
					continue
				}
			}
			if m := regexp.MustCompile(`^\$\{([A-Za-z_][A-Za-z0-9_]*)\}$`).FindStringSubmatch(v); m != nil {
				fromEnv[k] = m[1]
				continue
			}
			if envRefRe.MatchString(v) {
				problems = append(problems, fmt.Sprintf("header %s: Codex cannot mix text and ${VAR}; use the whole value from one variable", k))
				continue
			}
			literal[k] = v
		}
		if len(literal) > 0 {
			fmt.Fprintf(&b, "http_headers = %s\n", tomlInlineTable(literal))
		}
		if len(fromEnv) > 0 {
			fmt.Fprintf(&b, "env_http_headers = %s\n", tomlInlineTable(fromEnv))
		}
	}
	return b.String(), problems
}
