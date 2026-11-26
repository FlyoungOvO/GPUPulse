package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/sfsymbols"
	"github.com/egoist/mygo/ui"
)

type hoverSample struct {
	host  string
	card  gpu
	fresh bool
}

func percentage(n, total int) string {
	return fmt.Sprintf("%.0f%%", 100*float64(n)/float64(max(1, total)))
}

func (s *server) modelSummary() string {
	var names []string
	for _, g := range s.gpus {
		name := g.shortName()
		if name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return strings.Join(names, " / ")
}

func (a *app) slotColumns() int {
	for _, host := range a.prefs.hosts {
		s := a.servers[host]
		if s == nil {
			continue
		}
		if len(s.gpus) > 4 {
			return 8
		}
		for _, g := range s.gpus {
			if g.index >= 4 {
				return 8
			}
		}
	}
	return 4
}

func (a *app) dashboard(c *ui.Context) {
	p := setupRoot(c)
	c.OnShortcut(ui.Cmd, ui.KeyR, a.refreshAll)
	c.OnShortcut(ui.Cmd, ui.KeyQ, mygo.App.Quit)

	if s := a.servers[a.selectedHost]; s != nil {
		for _, g := range s.gpus {
			if g.uuid == a.selectedUUID {
				a.deviceView(c, p, s, g)
				return
			}
		}
		a.clearSelection()
	}

	v := a.summary()
	var hovered *hoverSample

	ui.Column(c).Fill().Children(func() {
		// Compact Architectural Masthead
		ui.Column(c).Padding(11, 14, 8).Gap(8).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				if len(a.servers) == 0 {
					brandMark(c, 16, p.tones[free].led)
					ui.Text(c, "GPUPulse").FontSize(13.5).FontWeight(680).TextColor(p.text).Grow(1)
				} else {
					count := "—"
					countColor := p.textMute
					if v.total > 0 {
						count = fmt.Sprint(v.counts[free])
						if v.counts[free] > 0 {
							countColor = p.tones[free].ink
						} else {
							countColor = p.text
						}
					}
					ui.Row(c).AlignItems(ui.End).Gap(4).Grow(1).Children(func() {
						ui.Text(c, count).FontSize(22).FontWeight(760).FontFeatures("tnum").LineHeight(1.0).TextColor(countColor)
						ui.Textf(c, "/%d", v.total).FontSize(12.5).FontWeight(540).FontFeatures("tnum").TextColor(p.textMute).Padding(0, 0, 2, 0)
						ui.Text(c, "空闲").FontSize(11).FontWeight(520).TextColor(p.textMute).Padding(0, 0, 2, 0)
					})
					compactSegmented(c, p, &a.filter, "服务器筛选", false, "全部", "只看空闲")
					iconBtn(c, p, "arrow.clockwise", "立即刷新", 24).Disabled(v.busy).OnClick(a.refreshAll)
				}
				iconBtn(c, p, "gearshape", "设置", 24).OnClick(a.openSettings)
			})
			if len(a.servers) > 0 {
				spectrumLine(c, p, v)
			}
		})

		if len(a.servers) == 0 {
			hairline(c, p)
			ui.Column(c).Grow(1).Padding(20, 24).Center().Gap(8).Children(func() {
				brandMark(c, 28, p.tones[free].led)
				ui.Text(c, "连接第一台 GPU 服务器").FontSize(15).FontWeight(660).TextColor(p.text)
				muted(c, p, "从 ~/.ssh/config 选择免密主机，实时掌握集群显存与负载。").TextAlign(ui.Center)
				ui.Box(c).Height(4)
				ui.PrimaryButton(c, "添加服务器").OnClick(a.openSettings)
			})
		} else {
			ui.Scroll(c.Key(a.filter)).Grow(1).Basis(0).Padding(0, 14, 4).Children(func() {
				a.serverRackList(c, p, &hovered)
			})
		}

		// Live Inline Hover Readout / Status Footer
		hairline(c, p)
		ui.Row(c).Height(31).Padding(0, 14).Gap(6).AlignItems(ui.Center).Children(func() {
			if hovered != nil {
				st := hovered.card.activity()
				t := p.tones[st]
				if !hovered.fresh {
					t = p.stale
				}
				ui.Box(c).Size(6, 6).Radius(3).Background(t.led)
				ui.Textf(c, "%s #%d", hovered.host, hovered.card.index).
					FontSize(11).FontWeight(650).FontFeatures("tnum").TextColor(p.text)
				var parts []string
				if st == free {
					parts = append(parts, "空闲")
				} else {
					parts = append(parts, fmt.Sprintf("%d%%", hovered.card.utilization))
				}
				parts = append(parts, fmt.Sprintf("%.1f/%.0fG", float64(hovered.card.used)/1024, float64(hovered.card.total)/1024))
				if hovered.card.temperature != nil {
					parts = append(parts, fmt.Sprintf("%.0f°C", *hovered.card.temperature))
				}
				if len(hovered.card.processes) > 0 {
					parts = append(parts, hovered.card.processes[0].owner)
				}
				ui.Text(c, strings.Join(parts, " · ")).
					FontSize(11).FontFeatures("tnum").TextColor(p.textSub).SingleLine().Grow(1)
			} else {
				if len(a.servers) > 0 {
					dot := p.tones[free].led
					if v.online < len(a.servers) {
						dot = p.tones[active].led
					}
					ui.Box(c).Size(5.5, 5.5).Radius(3).Background(dot)
					status := fmt.Sprintf("%d/%d 台数据有效", v.online, len(a.servers))
					if v.busy {
						status += " · 刷新中"
					} else if v.offline > 0 {
						status += fmt.Sprintf(" · %d 台连接异常", v.offline)
					}
					muted(c, p, status).FontSize(11).FontFeatures("tnum").SingleLine().Grow(1)
				} else {
					muted(c, p, "尚未配置服务器").FontSize(11).Grow(1)
				}
				if !v.latest.IsZero() {
					muted(c, p, v.latest.Format("15:04:05")).FontSize(10.5).FontFeatures("tnum")
				}
				iconBtn(c, p, "power", "退出 GPU 雷达", 22).OnClick(mygo.App.Quit)
			}
		})
	})
}

func (a *app) serverRackList(c *ui.Context, p palette, hovered **hoverSample) {
	now := time.Now()
	cols := a.slotColumns()
	shown := 0

	for _, host := range a.prefs.hosts {
		s := a.servers[host]
		if s == nil {
			continue
		}
		fresh := s.fresh(now, a.prefs.interval)
		freeIDs := s.freeIndices(now, a.prefs.interval)
		if a.filter == 1 && (!fresh || len(freeIDs) == 0) {
			continue
		}
		if shown > 0 {
			hairline(c, p)
		}
		shown++
		a.serverRackRow(c.Key(host), p, s, fresh, freeIDs, cols, hovered)
	}

	if shown == 0 {
		ui.Column(c).Padding(24, 12).Center().Gap(8).Children(func() {
			ui.Text(c, "暂无已确认空闲的 GPU").FontSize(13).FontWeight(620).TextColor(p.text)
			ui.Button(c, "查看全部服务器").OnClick(func() { a.filter = 0 })
		})
	}
}

func (a *app) serverRackRow(c *ui.Context, p palette, s *server, fresh bool, freeIDs []int, cols int, hovered **hoverSample) {
	freeN := len(freeIDs)
	dotColor := p.textMute
	switch {
	case s.err != nil:
		dotColor = p.tones[active].led
	case fresh && freeN > 0:
		dotColor = p.tones[free].led
	case fresh && len(s.gpus) > 0:
		dotColor = p.tones[reserved].led
	}

	ui.Column(c).Padding(9, 0, 10).Gap(6).Children(func() {
		// Single crisp host header line
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Box(c).Size(6, 6).Radius(3).Background(dotColor)
			ui.Text(c, s.host).FontSize(13).FontWeight(660).TextColor(p.text).SingleLine().Tooltip(s.host)

			model := s.modelSummary()
			if model == "" {
				if s.cancel != nil {
					model = "采样中…"
				} else if s.err == nil {
					model = "等待采样"
				}
			}
			if model != "" {
				ui.Text(c, model).FontSize(11).TextColor(p.textMute).SingleLine().Grow(1).Tooltip(model)
			} else {
				ui.Spacer(c)
			}

			if !fresh && !s.updated.IsZero() {
				ui.Text(c, s.updated.Format("15:04")).FontSize(10.5).FontFeatures("tnum").TextColor(p.textMute)
			} else if fresh && s.latency > 0 {
				ui.Textf(c, "%dms", s.latency.Milliseconds()).FontSize(10.5).FontFeatures("tnum").TextColor(p.textMute)
			}

			if fresh && len(s.gpus) > 0 {
				if freeN > 0 {
					copyKey := "cuda:" + s.host
					copied := a.copiedKey == copyKey
					envCmd := formatCUDAEnv(freeIDs)
					txt := fmt.Sprintf("%d/%d", freeN, len(s.gpus))
					if copied {
						txt = "已复制"
					}
					btn := ui.ButtonBase(c).Height(20).Padding(0, 6).Radius(5).Center().
						Label(fmt.Sprintf("复制 %s 空闲卡环境变量", s.host)).
						Tooltip("点击复制 " + envCmd)
					if copied || btn.Hovered() || btn.FocusVisible() {
						btn.Background(p.tones[free].wash)
					}
					btn.Children(func() {
						ui.Text(c, txt).FontSize(11).FontWeight(660).FontFeatures("tnum").TextColor(p.tones[free].ink)
					})
					btn.OnClick(func() { a.copyWithFeedback(c, copyKey, envCmd) })
				} else {
					ui.Textf(c, "0/%d", len(s.gpus)).FontSize(11).FontWeight(540).FontFeatures("tnum").TextColor(p.textMute).Padding(0, 4)
				}
			}
		})

		// Precision Silicon Rack Bays (vertical liquid VRAM fill + status)
		if len(s.gpus) > 0 {
			var bases []int
			for _, g := range s.gpus {
				base := g.index / cols * cols
				if !slices.Contains(bases, base) {
					bases = append(bases, base)
				}
			}
			slices.Sort(bases)

			for _, base := range bases {
				slots := make([]*gpu, cols)
				hasVisible := false
				for i := range s.gpus {
					g := &s.gpus[i]
					if g.index < base || g.index >= base+cols {
						continue
					}
					if a.filter == 1 && (!fresh || g.activity() != free) {
						continue
					}
					slots[g.index-base] = g
					hasVisible = true
				}
				if !hasVisible {
					continue
				}
				ui.Row(c.Key(base)).Gap(4).FillWidth().Children(func() {
					for i, g := range slots {
						if g == nil {
							emptyBay(c, p, base+i)
							continue
						}
						a.gpuBlade(c.Key(g.uuid), p, s, *g, fresh, hovered)
					}
				})
			}
		} else if s.err == nil {
			ui.Row(c).Gap(4).FillWidth().Children(func() {
				for i := range cols {
					emptyBay(c, p, i)
				}
			})
		}

		// Clean inline error row (no nested box cage)
		if s.err != nil {
			ui.Row(c).Padding(4, 8).Radius(6).Background(p.tones[active].wash.Alpha(0.55)).Gap(6).AlignItems(ui.Center).Children(func() {
				sfsymbols.Symbol(c, "exclamationmark.triangle.fill").Size(11).Color(p.tones[active].ink)
				ui.Text(c, s.err.Error()).FontSize(11).TextColor(p.tones[active].ink).Grow(1).MaxLines(2).Tooltip(s.err.Error())
				retry := ui.ButtonBase(c).Height(20).Padding(0, 7).Radius(5).Center().Label("重试").Disabled(s.cancel != nil)
				if retry.Hovered() {
					retry.Background(p.tones[active].hover)
				}
				retry.Children(func() {
					ui.Text(c, "重试").FontSize(10.5).FontWeight(640).TextColor(p.tones[active].ink)
				})
				retry.OnClick(func() { a.refresh(s); a.redraw() })
			})
		}
	})
}

func emptyBay(c *ui.Context, p palette, index int) {
	ui.Box(c).Grow(1).Basis(0).Height(38).Radius(6).Background(p.bay.Alpha(0.55)).Center().Children(func() {
		ui.Textf(c, "%d", index).FontSize(10.5).FontWeight(500).FontFeatures("tnum").TextColor(p.textMute.Alpha(0.45))
	})
}

func (a *app) gpuBlade(c *ui.Context, p palette, s *server, g gpu, fresh bool, hovered **hoverSample) {
	state := g.activity()
	t := p.tones[state]
	if !fresh {
		t = p.stale
	}
	ratio := g.memRatio()

	label := fmt.Sprintf("%s GPU %d，%s", s.host, g.index, activityNames[state])
	if !fresh {
		label += "，上次数据"
	}

	b := ui.ButtonBase(c).Grow(1).Basis(0).Height(38).Radius(6).Label(label).Tooltip(g.detail())
	isHover := b.Hovered() || b.FocusVisible()
	if isHover {
		*hovered = &hoverSample{host: s.host, card: g, fresh: fresh}
	}

	b.Draw(func(pt *ui.Painter, r ui.Rect) {
		const rad = float32(6)
		// Base machined bay fill
		base := p.bay
		if state == free && fresh {
			base = t.wash
			if isHover {
				base = t.hover
			}
		} else if isHover {
			base = p.bayHover
		}
		pt.Fill(r, base, rad)

		// Vertical liquid-level VRAM column (clipped cleanly to bay corners)
		if state != free || !fresh {
			fillFrac := ratio
			if state == reserved && fillFrac < 0.22 {
				fillFrac = 0.22
			}
			if state == active && fillFrac < 0.16 {
				fillFrac = 0.16
			}
			if fillFrac > 0.02 {
				h := r.H * min(1, fillFrac)
				y := r.Y + r.H - h
				fillColor := t.wash
				if isHover {
					fillColor = t.hover
				}
				pt.Clip(r, rad, func() {
					pt.FillGradient(ui.Rect{X: r.X, Y: y, W: r.W, H: h}, ui.LinearGradient{
						From:  fillColor.Alpha(0.75),
						To:    fillColor,
						Angle: 180,
					}, 0)
					// Whisper-soft top meniscus so text stays 100% unobstructed
					pt.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: 1}, t.led.Alpha(0.28), 0)
				})
			}
		} else {
			// Idle bay: crisp glowing emerald bottom LED indicator bar
			ledW := min(16, r.W*0.42)
			pt.Fill(ui.Rect{X: r.X + (r.W-ledW)/2, Y: r.Y + r.H - 4.5, W: ledW, H: 2.5}, t.led, 1.25)
		}

		// Precision hairline rim (sharpens on hover)
		rimColor := p.rim
		rimW := float32(0.75)
		if state == free && fresh {
			rimColor = t.rim
		}
		if isHover {
			rimColor = t.led
			rimW = 1.4
		}
		pt.Stroke(r, rimColor, rad, rimW)
	})

	b.Children(func() {
		if state == free {
			ui.Column(c).Fill().Center().Padding(0, 0, 3, 0).Children(func() {
				ui.Textf(c, "%d", g.index).FontSize(12.5).FontWeight(660).FontFeatures("tnum").TextColor(t.ink)
			})
		} else {
			primary := fmt.Sprintf("%d%%", g.utilization)
			if state == reserved {
				primary = g.compactMem()
			}
			ui.Column(c).Fill().Padding(3, 2, 4).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Textf(c, "%d", g.index).FontSize(9).FontWeight(580).FontFeatures("tnum").TextColor(t.ink.Alpha(0.68))
				ui.Text(c, primary).FontSize(10.5).FontWeight(700).FontFeatures("tnum").TextColor(t.ink).SingleLine()
			})
		}
	})

	b.OnClick(func() { a.selectGPU(s.host, g.uuid) })
}
