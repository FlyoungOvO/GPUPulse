package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestProcessQueryFailureAndMissingMetrics(t *testing.T) {
	dir := t.TempDir()
	mock := filepath.Join(dir, "nvidia-smi")
	script := `#!/bin/sh
case "$1" in
 --query-gpu=*) echo '0, GPU-a, Test, 0, 0, 24576, N/A, N/A, N/A';;
 *) [ -z "$FAIL_QUERY" ] || exit 7
    echo 'GPU-a, 42, worker, stage 2, [N/A]';;
esac
`
	if err := os.WriteFile(mock, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	out, err := exec.Command("/bin/sh", "remote.sh").Output()
	if err != nil {
		t.Fatal(err)
	}
	cards, err := parseGPUs(string(out))
	if err != nil {
		t.Fatal(err)
	}
	p := cards[0].processes
	if len(p) != 1 || p[0].name != "worker,stage 2" || p[0].memory != -1 || cards[0].activity() != reserved {
		t.Fatal(cards)
	}
	t.Setenv("FAIL_QUERY", "1")
	if err := exec.Command("/bin/sh", "remote.sh").Run(); err == nil {
		t.Fatal("failed query returned success")
	}
}

func TestBackoff(t *testing.T) {
	s := server{}
	for i, want := range []int{15, 30, 60, 120, 120} {
		s.failures = i
		if s.delay(15) != time.Duration(want)*time.Second {
			t.Fatal(i, s.delay(15))
		}
	}
}

func TestAliasSuggestions(t *testing.T) {
	d := t.TempDir()
	for file, content := range map[string]string{"config": "Host gpu-a *.lab !hidden\nInclude more\nHost GPU-A\n", "more": "Host gpu-b\nInclude config\n"} {
		if err := os.WriteFile(filepath.Join(d, file), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if got := readAliases(d); !slices.Equal(got, []string{"gpu-a", "gpu-b"}) {
		t.Fatal(got)
	}
}
