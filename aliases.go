package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// Suggestions come only from literal Host entries. OpenSSH remains responsible
// for interpreting the configuration, including Match, at connection time.
func sshAliases() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return readAliases(filepath.Join(home, ".ssh"))
}

func readAliases(dir string) []string {
	seen := map[string]bool{}
	names := map[string]bool{}
	var result []string
	var visit func(string, int)
	visit = func(path string, depth int) {
		path = filepath.Clean(path)
		if seen[path] || depth > 16 {
			return
		}
		seen[path] = true
		file, err := os.Open(path)
		if err != nil {
			return
		}
		defer file.Close()
		sc := bufio.NewScanner(file)
		for sc.Scan() {
			line, _, _ := strings.Cut(sc.Text(), "#")
			fields := strings.Fields(strings.Replace(strings.TrimSpace(line), "=", " ", 1))
			if len(fields) < 2 {
				continue
			}
			for _, word := range fields[1:] {
				word = strings.Trim(word, "\"")
				switch strings.ToLower(fields[0]) {
				case "host":
					host, ok := normalizedHost(word)
					key := strings.ToLower(host)
					if ok && !names[key] {
						result = append(result, host)
						names[key] = true
					}
				case "include":
					pattern := word
					if strings.HasPrefix(pattern, "~/") {
						pattern = filepath.Join(filepath.Dir(dir), pattern[2:])
					} else if !filepath.IsAbs(pattern) {
						pattern = filepath.Join(dir, pattern)
					}
					matches, _ := filepath.Glob(pattern)
					for _, p := range matches {
						if info, err := os.Stat(p); err == nil && info.Mode().IsRegular() {
							visit(p, depth+1)
						}
					}
				}
			}
		}
	}
	visit(filepath.Join(dir, "config"), 0)
	return result
}
