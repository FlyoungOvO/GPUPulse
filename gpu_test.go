package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

const sample = `2, GPU-c, NVIDIA RTX 4090, 10, 2500, 24576, 61, 210.3, 450
0, GPU-a, NVIDIA RTX 4090, 0, 16, 24576, N/A, [N/A], 450
1, GPU-b, NVIDIA RTX 4090, 0, 500, 24576, 42, 31 W, 450
__GPU_PROCESSES__
GPU-b	51	researcher	python	200
GPU-b	50	researcher	trainer	300
`

func TestSnapshot(t *testing.T) {
	cards, err := parseGPUs(sample)
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 3 {
		t.Fatal(len(cards))
	}
	for i, want := range []activity{free, reserved, active} {
		if cards[i].index != i || cards[i].activity() != want {
			t.Fatal(cards[i])
		}
	}
	if cards[0].temperature != nil || cards[0].watts != nil || cards[1].processes[0].pid != 50 {
		t.Fatal(cards)
	}
	if !strings.Contains(cards[1].detail(), "researcher · trainer · PID 50") {
		t.Fatal(cards[1].detail())
	}
	for _, used := range []int{1227, 1228} {
		g := gpu{used: used, total: 24576}
		if (g.activity() == reserved) != (used == 1228) {
			t.Fatal(g)
		}
	}
	for _, text := range []string{"", "__GPU_PROCESSES__", "0, bad", "0,x,y,N/A,1,2,3,4,5"} {
		if _, err := parseGPUs(text); err == nil {
			t.Fatalf("accepted %q", text)
		}
	}
}

func TestHostAliases(t *testing.T) {
	for _, name := range []string{"  gpu-lab  ", "user@server", "集群_2"} {
		got, ok := normalizedHost(name)
		if !ok || got != strings.TrimSpace(name) {
			t.Fatal(name)
		}
	}
	for _, name := range []string{"", "-oOption", "gpu;other", "gpu\nlab", strings.Repeat("a", 254)} {
		if _, ok := normalizedHost(name); ok {
			t.Fatal(name)
		}
	}
}

func TestDashboardAfterFailure(t *testing.T) {
	cards, err := parseGPUs(sample)
	if err != nil {
		t.Fatal(err)
	}
	s := &server{host: "gpu-lab", gpus: cards, updated: time.Now(), err: errors.New("连接超时")}
	a := &app{prefs: preferences{hosts: []string{s.host}, interval: 30}, servers: map[string]*server{s.host: s}}
	v := a.summary()
	if v.counts != [3]int{} || v.offline != 1 || v.total != 0 {
		t.Fatal(v)
	}
	tt := ui.NewTester(a.dashboard, 428, 480)
	for _, label := range []string{"gpu-lab", "连接超时", "0/1 台数据有效 · 1 台连接异常"} {
		if !tt.HasText(label) {
			t.Fatalf("missing %s: %v", label, tt.Texts())
		}
	}
}

func TestSettings(t *testing.T) {
	a := &app{prefs: preferences{interval: 30, hosts: []string{"gpu-main"}}, servers: map[string]*server{"gpu-main": {host: "gpu-main"}}}
	tt := ui.NewTester(a.settingsView, 440, 460)
	if err := tt.Click("SSH 别名"); err != nil {
		t.Fatal(err)
	}
	tt.Type("GPU-MAIN")
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("这个 SSH 别名已经存在") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("1 分钟"); err != nil {
		t.Fatal(err)
	}
	defer a.servers["gpu-main"].stop()
	if a.prefs.interval != 60 || !slices.Equal(a.prefs.hosts, []string{"gpu-main"}) {
		t.Fatal(a.prefs)
	}
	if err := tt.Click("移除 gpu-main"); err != nil {
		t.Fatal(err)
	}
	if len(a.prefs.hosts) != 0 || len(a.servers) != 0 {
		t.Fatal("removed host still visible")
	}
}

func TestFindAndInspectGPU(t *testing.T) {
	cards, err := parseGPUs(sample)
	if err != nil {
		t.Fatal(err)
	}
	s := &server{host: "gpu-lab", gpus: cards, updated: time.Now()}
	a := &app{prefs: preferences{hosts: []string{s.host}, interval: 30}, servers: map[string]*server{s.host: s}}
	tt := ui.NewTester(a.dashboard, 468, 510)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("只看空闲")
	if a.filter != 1 || tt.HasText("gpu-lab GPU 1，已占用") {
		t.Fatal(tt.Texts())
	}
	click("gpu-lab GPU 0，空闲")
	if !tt.HasText("GPU 00") {
		t.Fatal(tt.Texts())
	}
	click("复制 SSH 命令")
	if tt.Clipboard() != "ssh gpu-lab" {
		t.Fatal(tt.Clipboard())
	}
	click("返回服务器列表")
	click("全部")
	click("gpu-lab GPU 1，已占用")
	if !tt.HasText("researcher · PID 50") {
		t.Fatal(tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if a.selectedHost != "" {
		t.Fatal("Escape did not return")
	}
	s.updated = time.Now().Add(-3 * time.Minute)
	tt.Frame()
	if a.summary().total != 0 {
		t.Fatal("expired sample counted")
	}
	click("只看空闲")
	if !tt.HasText("暂无已确认空闲的 GPU") {
		t.Fatal(tt.Texts())
	}
}

func TestParseWithMOTDPreambleAndDisplayName(t *testing.T) {
	noisy := "Welcome to Campus GPU Cluster!\n(base) conda initialized\n__GPU_METRICS__\n" + sample
	cards, err := parseGPUs(noisy)
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 3 || cards[0].index != 0 {
		t.Fatal(cards)
	}
	p := process{name: "/opt/conda/envs/torch/bin/python3.11"}
	if p.displayName() != "python3.11" {
		t.Fatalf("unexpected displayName: %q", p.displayName())
	}
	if got := formatCUDAEnv([]int{0, 3, 6}); got != "CUDA_VISIBLE_DEVICES=0,3,6" {
		t.Fatalf("unexpected CUDA env: %q", got)
	}
}

func TestDetailNavigationAndCUDACopy(t *testing.T) {
	cards, err := parseGPUs(sample)
	if err != nil {
		t.Fatal(err)
	}
	s := &server{host: "gpu-lab", gpus: cards, updated: time.Now()}
	a := &app{prefs: preferences{hosts: []string{s.host}, interval: 30}, servers: map[string]*server{s.host: s}}
	tt := ui.NewTester(a.dashboard, panelWidth, 520)

	if err := tt.Click("复制 gpu-lab 空闲卡环境变量"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "CUDA_VISIBLE_DEVICES=0" {
		t.Fatalf("clipboard = %q", tt.Clipboard())
	}

	if err := tt.Click("gpu-lab GPU 0，空闲"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("下一张 GPU"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("GPU 01") {
		t.Fatalf("expected GPU 01 after next: %v", tt.Texts())
	}
	if err := tt.Click("复制 CUDA_VISIBLE_DEVICES"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "CUDA_VISIBLE_DEVICES=1" {
		t.Fatalf("clipboard = %q", tt.Clipboard())
	}
}

func TestLimitedBuffer(t *testing.T) {
	b := &limitedBuffer{limit: 5}
	_, _ = b.Write([]byte("abc"))
	if b.truncated || b.buf.String() != "abc" {
		t.Fatal(b)
	}
	_, _ = b.Write([]byte("defg"))
	if !b.truncated || b.buf.String() != "abcde" {
		t.Fatal(b)
	}
}

func TestNvidiaDriverFaultDiagnostics(t *testing.T) {
	resetOut := "__GPU_METRICS__\n0, GPU-a, NVIDIA RTX A6000, [N/A], 1, 49140, [GPU requires reset], [N/A], [N/A]\n__GPU_PROCESSES__\nGPU-a\t[N/A]\t?\t[N/A]\t[N/A]\n"
	_, err := parseGPUs(resetOut)
	if err == nil || !strings.Contains(err.Error(), "GPU requires reset") {
		t.Fatalf("expected reset diagnostic, got: %v", err)
	}
	lostOut := "__GPU_METRICS__\n0, GPU-a, NVIDIA RTX A6000, [GPU is lost], [N/A], [N/A], [N/A], [N/A], [N/A]\n__GPU_PROCESSES__\n"
	_, err = parseGPUs(lostOut)
	if err == nil || !strings.Contains(err.Error(), "GPU is lost") {
		t.Fatalf("expected gpu-lost diagnostic, got: %v", err)
	}
}
