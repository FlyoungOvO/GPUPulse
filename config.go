package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

var intervals = []int{15, 30, 60, 120}

type configFile struct {
	Hosts         []string `json:"hosts"`
	Interval      int      `json:"interval"`
	ShowMenuCount bool     `json:"show_menu_count"`
}

type preferences struct {
	path          string
	hosts         []string
	interval      int
	showMenuCount bool
}

func defaultConfigPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "GPUPulse", "config.json")
}

func loadPreferences(path string) preferences {
	p := preferences{path: path, interval: 30}
	if path == "" {
		return p
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) && path == defaultConfigPath() {
			if migrated, ok := importLegacyDefaults(); ok {
				p.hosts = migrated.hosts
				p.interval = migrated.interval
				p.showMenuCount = migrated.showMenuCount
				p.save()
			}
		}
		return p
	}
	var raw configFile
	if json.Unmarshal(data, &raw) != nil {
		return p
	}
	for _, name := range raw.Hosts {
		if host, ok := normalizedHost(name); ok && !p.contains(host) {
			p.hosts = append(p.hosts, host)
		}
	}
	if slices.Contains(intervals, raw.Interval) {
		p.interval = raw.Interval
	}
	p.showMenuCount = raw.ShowMenuCount
	return p
}

// One-time pure-Go import of existing hosts if the user previously ran an older build.
func importLegacyDefaults() (preferences, bool) {
	p := preferences{interval: 30}
	plistBytes, err := exec.Command("/usr/bin/defaults", "export", "com.flyoung.GPUPulse", "-").Output()
	if err != nil || len(plistBytes) == 0 {
		return p, false
	}
	extract := exec.Command("/usr/bin/plutil", "-extract", "sshHosts", "raw", "-o", "-", "-")
	extract.Stdin = bytes.NewReader(plistBytes)
	b64, err := extract.Output()
	if err != nil {
		return p, false
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b64)))
	if err != nil {
		return p, false
	}
	var raw []string
	if json.Unmarshal(decoded, &raw) != nil {
		return p, false
	}
	for _, name := range raw {
		if host, ok := normalizedHost(name); ok && !p.contains(host) {
			p.hosts = append(p.hosts, host)
		}
	}
	ivCmd := exec.Command("/usr/bin/plutil", "-extract", "refreshInterval", "raw", "-o", "-", "-")
	ivCmd.Stdin = bytes.NewReader(plistBytes)
	if ivOut, err := ivCmd.Output(); err == nil {
		if f, err := strconv.ParseFloat(strings.TrimSpace(string(ivOut)), 64); err == nil && slices.Contains(intervals, int(f)) {
			p.interval = int(f)
		}
	}
	return p, len(p.hosts) > 0
}

func (p *preferences) contains(name string) bool {
	return slices.ContainsFunc(p.hosts, func(h string) bool { return strings.EqualFold(h, name) })
}

func (p *preferences) save() {
	if p.path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(p.path), 0700); err != nil {
		return
	}
	payload := configFile{
		Hosts:         append([]string{}, p.hosts...),
		Interval:      p.interval,
		ShowMenuCount: p.showMenuCount,
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return
	}
	tmp := p.path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0600); err != nil {
		return
	}
	_ = os.Rename(tmp, p.path)
}

func (p *preferences) saveHosts() {
	p.save()
}

func (p *preferences) setInterval(seconds int) {
	p.interval = seconds
	p.save()
}

func (p *preferences) setShowMenuCount(show bool) {
	p.showMenuCount = show
	p.save()
}
