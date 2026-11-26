package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestConfigPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "GPUPulse", "config.json")
	p := loadPreferences(path)
	if len(p.hosts) != 0 || p.interval != 30 || p.showMenuCount {
		t.Fatal(p)
	}
	p.hosts = []string{"4090", "A6000"}
	p.saveHosts()
	p.setInterval(60)
	p.setShowMenuCount(true)

	reloaded := loadPreferences(path)
	if !slices.Equal(reloaded.hosts, []string{"4090", "A6000"}) || reloaded.interval != 60 || !reloaded.showMenuCount {
		t.Fatal(reloaded)
	}
}
