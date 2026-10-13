package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

// readDotenv parses KEY=VALUE lines (optional "export ", quotes, # comments).
func readDotenv(path string) (map[string]string, error) {
	out := map[string]string{}
	f, err := os.Open(path)
	if err != nil {
		return out, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		} else if i := strings.Index(v, " #"); i >= 0 {
			v = strings.TrimSpace(v[:i])
		}
		out[k] = v
	}
	return out, sc.Err()
}

func cmdEnv(args []string) error {
	fs := flag.NewFlagSet("env", flag.ContinueOnError)
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	sh, err := loadShell()
	if err != nil {
		return err
	}
	fmt.Printf("export GEIST_SHELL=%s\n", shQuote(sh.Root))
	p, err := sh.ActivePersona()
	if err != nil || p == nil {
		return err
	}
	fmt.Printf("export GEIST_PERSONA=%s\n", shQuote(p.Root))
	vals, err := readDotenv(p.Path("persona.env"))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, k := range sortedKeys(vals) {
		fmt.Printf("export %s=%s\n", k, shQuote(vals[k]))
	}
	return nil
}
