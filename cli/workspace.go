package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// rootMarker identifies the shell root. Its name deliberately says nothing
// about what the repository is called.
const rootMarker = "geist.json"

type ShellConfig struct {
	Version           int    `json:"version"`
	PersonasDir       string `json:"personasDir"`       // where personas live, relative to the shell root
	ActivePersonaLink string `json:"activePersonaLink"` // symlink to the active persona
}

type Shell struct {
	Root string
	Cfg  ShellConfig
}

type PersonaConfig struct {
	Name         string `json:"name"`
	Description  string `json:"description,omitempty"`
	Created      string `json:"created,omitempty"`
	BranchPrefix string `json:"branchPrefix,omitempty"` // e.g. "feat/" for task branches
	// TemplateCommit is the shell commit whose templates/persona this persona
	// was copied from, or last upgraded to ('geist persona diff').
	TemplateCommit string `json:"templateCommit,omitempty"`
}

type Persona struct {
	Name string
	Root string // resolved, absolute
	Cfg  PersonaConfig
}

func findUp(start, marker string) string {
	dir := start
	for {
		if exists(filepath.Join(dir, marker)) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// loadShell finds the shell root: $GEIST_SHELL, else walk up from the current
// directory, else walk up from the geist binary.
func loadShell() (*Shell, error) {
	root := os.Getenv("GEIST_SHELL")
	if root == "" {
		if wd, err := os.Getwd(); err == nil {
			root = findUp(realPath(wd), rootMarker)
		}
	}
	if root == "" {
		if exe, err := os.Executable(); err == nil {
			root = findUp(filepath.Dir(realPath(exe)), rootMarker)
		}
	}
	if root == "" {
		return nil, fmt.Errorf("cannot find the shell root (no %s found); run inside it or set GEIST_SHELL", rootMarker)
	}
	root = realPath(root)
	s := &Shell{Root: root, Cfg: ShellConfig{Version: 1, PersonasDir: "personas", ActivePersonaLink: "persona"}}
	if err := readJSON(filepath.Join(root, rootMarker), &s.Cfg); err != nil {
		return nil, err
	}
	if s.Cfg.PersonasDir == "" {
		s.Cfg.PersonasDir = "personas"
	}
	if s.Cfg.ActivePersonaLink == "" {
		s.Cfg.ActivePersonaLink = "persona"
	}
	return s, nil
}

func (s *Shell) Path(p ...string) string { return filepath.Join(append([]string{s.Root}, p...)...) }
func (s *Shell) PersonasDir() string     { return s.Path(s.Cfg.PersonasDir) }
func (s *Shell) ActiveLink() string      { return s.Path(s.Cfg.ActivePersonaLink) }
func (s *Shell) StateDir() string        { return s.Path(".geist") }
func (s *Shell) GeneratedDir() string    { return s.Path(".geist", "generated") }

func (s *Shell) loadPersonaAt(name, dir string) (*Persona, error) {
	root := realPath(dir)
	if !isDir(root) {
		return nil, fmt.Errorf("persona %q not found at %s", name, tildify(dir))
	}
	p := &Persona{Name: name, Root: root}
	cfgPath := filepath.Join(root, "persona.json")
	if err := readJSON(cfgPath, &p.Cfg); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if p.Cfg.Name != "" {
		p.Name = p.Cfg.Name
	}
	return p, nil
}

func (s *Shell) PersonaByName(name string) (*Persona, error) {
	return s.loadPersonaAt(name, filepath.Join(s.PersonasDir(), name))
}

// ActivePersona resolves $GEIST_PERSONA (a name or a path) or the active link.
// It returns (nil, nil) when no persona is set up yet.
func (s *Shell) ActivePersona() (*Persona, error) {
	if v := os.Getenv("GEIST_PERSONA"); v != "" {
		if strings.ContainsRune(v, os.PathSeparator) {
			return s.loadPersonaAt(filepath.Base(v), expandHome(v))
		}
		return s.PersonaByName(v)
	}
	link := s.ActiveLink()
	if !exists(link) {
		return nil, nil
	}
	return s.loadPersonaAt(filepath.Base(realPath(link)), link)
}

func (s *Shell) RequirePersona() (*Persona, error) {
	p, err := s.ActivePersona()
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("no active persona; run 'geist persona init <name>' first")
	}
	return p, nil
}

func (s *Shell) ListPersonas() []string {
	entries, err := os.ReadDir(s.PersonasDir())
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if isDir(filepath.Join(s.PersonasDir(), e.Name())) {
			out = append(out, e.Name())
		}
	}
	return out
}

func (p *Persona) Path(parts ...string) string {
	return filepath.Join(append([]string{p.Root}, parts...)...)
}

// ---------- install state (machine-local, gitignored) ----------

type BlockRef struct {
	Path  string `json:"path"`
	ID    string `json:"id"`
	Style string `json:"style"`
}

type State struct {
	Persona           string            `json:"persona,omitempty"`
	InstalledAt       string            `json:"installedAt,omitempty"`
	Tools             []string          `json:"tools,omitempty"`
	Links             []string          `json:"links,omitempty"`
	Blocks            []BlockRef        `json:"blocks,omitempty"`
	ClaudeMCP         []string          `json:"claudeMcp,omitempty"`
	ClaudeMCPJSON     map[string]string `json:"claudeMcpJson,omitempty"`
	OpenCodeMCP       []string          `json:"opencodeMcp,omitempty"`
	OpenCodeCfg       string            `json:"opencodeConfig,omitempty"`
	OpenCodeMCPLayout string            `json:"opencodeMcpLayout,omitempty"`
}

func (s *Shell) statePath() string { return filepath.Join(s.StateDir(), "state.json") }

func (s *Shell) LoadState() *State {
	st := &State{}
	_ = readJSON(s.statePath(), st)
	return st
}

func (s *Shell) SaveState(st *State) error {
	st.InstalledAt = time.Now().Format(time.RFC3339)
	return writeJSON(s.statePath(), st)
}

func (st *State) setClaudeJSON(name, js string) {
	if st.ClaudeMCPJSON == nil {
		st.ClaudeMCPJSON = map[string]string{}
	}
	st.ClaudeMCPJSON[name] = js
}
