package main

import (
	"context"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Workers publish results on the UI thread. A removed server's response
// cannot update a new server that happens to have the same alias.
type server struct {
	host     string
	gpus     []gpu
	updated  time.Time
	latency  time.Duration
	err      error
	failures int
	cancel   context.CancelFunc
	timer    *time.Timer
}

func (s *server) fresh(now time.Time, interval int) bool {
	return s.err == nil && !s.updated.IsZero() && now.Sub(s.updated.Round(0)) <= time.Duration(interval)*time.Second+sshTimeout+time.Second
}

func (s *server) freeCount(now time.Time, interval int) int {
	if !s.fresh(now, interval) {
		return 0
	}
	n := 0
	for _, g := range s.gpus {
		if g.activity() == free {
			n++
		}
	}
	return n
}

func (s *server) freeIndices(now time.Time, interval int) []int {
	if !s.fresh(now, interval) {
		return nil
	}
	var ids []int
	for _, g := range s.gpus {
		if g.activity() == free {
			ids = append(ids, g.index)
		}
	}
	return ids
}

func formatCUDAEnv(indices []int) string {
	parts := make([]string, len(indices))
	for i, idx := range indices {
		parts[i] = strconv.Itoa(idx)
	}
	return "CUDA_VISIBLE_DEVICES=" + strings.Join(parts, ",")
}

func (s *server) stop() {
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
}

func (s *server) delay(interval int) time.Duration {
	seconds := min(120, interval<<min(s.failures, 3))
	return time.Duration(seconds) * time.Second
}

type app struct {
	prefs                      preferences
	servers                    map[string]*server
	tray                       *mygo.Tray
	panel, settings, preview   *mygo.Window
	quitting                   bool
	newHost, message           string
	suggestions                []string
	filter                     int
	selectedHost, selectedUUID string
	copiedKey                  string
	copySeq                    uint64
	copyTimer                  *time.Timer
}

func (a *app) schedule(s *server) {
	if s.timer != nil {
		s.timer.Stop()
	}
	var timer *time.Timer
	timer = time.AfterFunc(s.delay(a.prefs.interval), func() {
		mygo.RunOnMain(func() {
			if !a.quitting && a.servers[s.host] == s && s.timer == timer {
				a.refresh(s)
				a.redraw()
			}
		})
	})
	s.timer = timer
}

func (a *app) changeInterval(seconds int) {
	a.prefs.setInterval(seconds)
	for _, s := range a.servers {
		if s.cancel == nil {
			a.schedule(s)
		}
	}
	a.redraw()
}

func (a *app) setShowMenuCount(show bool) {
	a.prefs.setShowMenuCount(show)
	a.redraw()
}

func (a *app) refreshAll() {
	for _, host := range a.prefs.hosts {
		if s := a.servers[host]; s != nil {
			a.refresh(s)
		}
	}
	a.redraw()
}

func (a *app) refreshStale() {
	now := time.Now()
	triggered := false
	for _, host := range a.prefs.hosts {
		s := a.servers[host]
		if s == nil || s.cancel != nil {
			continue
		}
		if !s.fresh(now, a.prefs.interval) {
			a.refresh(s)
			triggered = true
		}
	}
	if triggered {
		a.redraw()
	}
}

func (a *app) refresh(s *server) {
	if s == nil || s.cancel != nil {
		return
	}
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	go func() {
		defer cancel()
		start := time.Now()
		cards, err := fetchGPUs(ctx, s.host)
		now := time.Now()
		mygo.RunOnMain(func() {
			if a.quitting || a.servers[s.host] != s {
				return
			}
			s.cancel = nil
			s.err = err
			if err != nil {
				log.Printf("%s: %v", s.host, err)
			} else {
				log.Printf("%s: %d GPUs (%d ms)", s.host, len(cards), now.Sub(start).Milliseconds())
			}
			if err == nil {
				s.gpus = cards
				s.updated = now
				s.latency = now.Sub(start)
				s.failures = 0
			} else {
				s.failures++
			}
			a.schedule(s)
			a.redraw()
		})
	}()
}

func (a *app) addHost() {
	host, ok := normalizedHost(a.newHost)
	if !ok {
		a.message = "请输入有效的 SSH 别名"
		return
	}
	if a.prefs.contains(host) {
		a.message = "这个 SSH 别名已经存在"
		return
	}
	a.prefs.hosts = append(a.prefs.hosts, host)
	a.prefs.saveHosts()
	a.message = ""
	a.newHost = ""
	s := &server{host: host}
	a.servers[host] = s
	a.refresh(s)
	a.syncPanelSize()
	a.redraw()
}

func (a *app) removeHost(host string) {
	if s, ok := a.servers[host]; ok {
		s.stop()
		delete(a.servers, host)
	}
	if i := slices.Index(a.prefs.hosts, host); i >= 0 {
		a.prefs.hosts = slices.Delete(a.prefs.hosts, i, i+1)
		a.prefs.saveHosts()
	}
	if a.selectedHost == host {
		a.clearSelection()
	}
	a.syncPanelSize()
	a.redraw()
}

func (a *app) selectGPU(host, uuid string) {
	a.selectedHost = host
	a.selectedUUID = uuid
	a.copiedKey = ""
	a.syncPanelSize()
}

func (a *app) selectRelativeGPU(delta int) {
	s := a.servers[a.selectedHost]
	if s == nil || len(s.gpus) <= 1 {
		return
	}
	idx := slices.IndexFunc(s.gpus, func(g gpu) bool { return g.uuid == a.selectedUUID })
	if idx < 0 {
		return
	}
	next := (idx + delta + len(s.gpus)) % len(s.gpus)
	a.selectedUUID = s.gpus[next].uuid
	a.copiedKey = ""
}

func (a *app) clearSelection() {
	a.selectedHost = ""
	a.selectedUUID = ""
	a.copiedKey = ""
	a.syncPanelSize()
}

func (a *app) copyWithFeedback(c *ui.Context, key, text string) {
	c.WriteClipboard(text)
	a.copiedKey = key
	a.copySeq++
	seq := a.copySeq
	if a.copyTimer != nil {
		a.copyTimer.Stop()
	}
	if a.tray != nil {
		a.copyTimer = time.AfterFunc(1800*time.Millisecond, func() {
			mygo.RunOnMain(func() {
				if !a.quitting && a.copySeq == seq {
					a.copiedKey = ""
					a.redraw()
				}
			})
		})
	}
}

type summary struct {
	counts                 [3]int
	offline, online, total int
	busy                   bool
	latest                 time.Time
}

func (a *app) summary() summary {
	var v summary
	now := time.Now()
	for _, s := range a.servers {
		if s.cancel != nil {
			v.busy = true
		}
		if !s.fresh(now, a.prefs.interval) {
			if s.err != nil {
				v.offline++
			}
			continue
		}
		v.online++
		if s.updated.After(v.latest) {
			v.latest = s.updated
		}
		for _, g := range s.gpus {
			v.counts[g.activity()]++
			v.total++
		}
	}
	return v
}

func (a *app) panelHeight() int {
	if a.selectedHost != "" {
		return 378
	}
	if len(a.servers) == 0 {
		return 264
	}
	h := 162
	for _, host := range a.prefs.hosts {
		s := a.servers[host]
		rows := 1
		if s != nil && len(s.gpus) > 8 {
			rows = (len(s.gpus) + 7) / 8
		}
		h += 48 + rows*49
		if s != nil && s.err != nil {
			h += 38
		}
	}
	return min(540, max(240, h))
}

func (a *app) syncPanelSize() {
	if a.panel != nil {
		a.panel.SetSize(panelWidth, a.panelHeight())
	}
}

func (a *app) redraw() {
	v := a.summary()
	tip := "GPUPulse · 添加 SSH 服务器"
	title := ""
	switch {
	case v.total > 0:
		tip = fmt.Sprintf("GPUPulse · %d / %d 张 GPU 空闲", v.counts[free], v.total)
		if a.prefs.showMenuCount {
			title = fmt.Sprintf(" %d/%d", v.counts[free], v.total)
		}
	case v.offline > 0:
		tip = "GPUPulse · 采集异常"
		if a.prefs.showMenuCount {
			title = " !"
		}
	case len(a.servers) > 0:
		tip = "GPUPulse · 正在采样"
		if a.prefs.showMenuCount {
			title = " ···"
		}
	}
	if a.tray != nil {
		a.tray.SetToolTip(tip)
		a.tray.SetTitle(title)
	}
	for _, w := range []*mygo.Window{a.panel, a.settings, a.preview} {
		if w != nil {
			w.Invalidate()
		}
	}
}
