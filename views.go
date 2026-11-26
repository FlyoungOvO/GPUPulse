package main

import (
	"fmt"
	"math"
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

	ui.Column(c).Fill().Draw(func(pt *ui.Painter, r ui.Rect) {
		paintAmbientAura(pt, r, p.auraLeft, p.auraRight)
	}).Children(func() {
		// Airy Modern Header
		ui.Row(c).Padding(12, 16, 4).AlignItems(ui.Center).Gap(6).Children(func() {
			brandMark(c, 16, p.freeInk)
			ui.Text(c, "GPUPulse").FontSize(13).FontWeight(650).TextColor(p.ink).Grow(1)
			if len(a.servers) > 0 {
				pillSegmented(c, p, &a.filter, "服务器筛选", false, "全部", "只看空闲")
				circleIconBtn(c, p, "arrow.clockwise", "立即刷新", 26).Disabled(v.busy).OnClick(a.refreshAll)
			}
			circleIconBtn(c, p, "gearshape", "设置", 26).OnClick(a.openSettings)
		})

		if len(a.servers) == 0 {
			ui.Column(c).Grow(1).Padding(16, 20, 20).Center().Children(func() {
				glassCard(c, p).FillWidth().Padding(24, 20).Center().Gap(10).Children(func() {
					ui.Box(c).Size(44, 44).Radius(22).Center().Draw(func(pt *ui.Painter, r ui.Rect) {
						pt.FillGradient(r, ui.LinearGradient{From: p.freeA, To: p.freeB, Angle: 135, Oklab: true}, 22)
					}).Children(func() {
						brandMark(c, 22, ui.Hex("#FFFFFF"))
					})
					ui.Text(c, "连接第一台 GPU 服务器").FontSize(15.5).FontWeight(660).TextColor(p.ink)
					muted(c, p, "从 ~/.ssh/config 选择免密主机，实时掌握集群显存与负载。").TextAlign(ui.Center)
					ui.Box(c).Height(2)
					ui.PrimaryButton(c, "添加服务器").OnClick(a.openSettings)
				})
			})
		} else {
			// Luminous Fleet Summary Row (compact & warm — Apple Widget feel)
			ui.Row(c).Padding(6, 16, 10).AlignItems(ui.Center).Gap(10).Children(func() {
				ui.Column(c).Grow(1).Gap(3).Children(func() {
					count := "—"
					countColor := p.inkMute
					if v.total > 0 {
						count = fmt.Sprint(v.counts[free])
						if v.counts[free] > 0 {
							countColor = p.ink
						}
					}
					ui.Row(c).AlignItems(ui.End).Gap(5).Children(func() {
						roundedNum(ui.Text(c, count).FontSize(28).FontWeight(750).LineHeight(0.95).TextColor(countColor))
						roundedNum(ui.Textf(c, "/ %d 张空闲", v.total).FontSize(12.5).FontWeight(540).TextColor(p.inkMute)).Padding(0, 0, 3, 0)
					})
					ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
						miniLegendDot(c, p.freeA, fmt.Sprintf("空闲 %d", v.counts[free]), p.inkSub)
						miniLegendDot(c, p.memA, fmt.Sprintf("占显存 %d", v.counts[reserved]), p.inkSub)
						miniLegendDot(c, p.actA, fmt.Sprintf("运行 %d", v.counts[active]), p.inkSub)
					})
				})
				heroRing(c, p, v)
			})

			// Scrollable Frosted Server Cards
			ui.Scroll(c.Key(a.filter)).Grow(1).Basis(0).Padding(0, 12, 8).Gap(9).Children(func() {
				a.serverList(c, p, &hovered)
			})
		}

		// Silky Live Hover Telemetry / Status Footer
		hairline(c, p)
		ui.Row(c).Height(32).Padding(0, 16).Gap(6).AlignItems(ui.Center).Children(func() {
			if hovered != nil {
				st := hovered.card.activity()
				dot := p.staleBar
				if hovered.fresh {
					switch st {
					case free:
						dot = p.freeA
					case reserved:
						dot = p.memA
					case active:
						dot = p.actA
					}
				}
				ui.Box(c).Size(6.5, 6.5).Radius(3.5).Background(dot)
				roundedNum(ui.Textf(c, "%s #%d", hovered.host, hovered.card.index).FontSize(11.5).FontWeight(650).TextColor(p.ink))
				var parts []string
				if st == free {
					parts = append(parts, "空闲可用")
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
				roundedNum(ui.Text(c, strings.Join(parts, " · ")).FontSize(11).TextColor(p.inkSub)).SingleLine().Grow(1)
			} else {
				if len(a.servers) > 0 {
					dot := p.freeA
					if v.online < len(a.servers) {
						dot = p.actA
					}
					ui.Box(c).Size(6, 6).Radius(3).Background(dot)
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
					roundedNum(muted(c, p, v.latest.Format("15:04:05")).FontSize(10.5))
				}
				circleIconBtn(c, p, "power", "退出 GPU 雷达", 22).OnClick(mygo.App.Quit)
			}
		})
	})
}

func miniLegendDot(c *ui.Context, dotCol ui.Color, label string, textCol ui.Color) {
	ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
		ui.Box(c).Size(5.5, 5.5).Radius(3).Background(dotCol)
		roundedNum(ui.Text(c, label).FontSize(10.5).FontWeight(520).TextColor(textCol))
	})
}

func (a *app) serverList(c *ui.Context, p palette, hovered **hoverSample) {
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
		shown++
		a.serverCard(c.Key(host), p, s, fresh, freeIDs, cols, hovered)
	}

	if shown == 0 {
		glassCard(c, p).FillWidth().Padding(24, 16).Center().Gap(8).Children(func() {
			ui.Text(c, "暂无已确认空闲的 GPU").FontSize(13).FontWeight(620).TextColor(p.ink)
			ui.Button(c, "查看全部服务器").OnClick(func() { a.filter = 0 })
		})
	}
}

func (a *app) serverCard(c *ui.Context, p palette, s *server, fresh bool, freeIDs []int, cols int, hovered **hoverSample) {
	freeN := len(freeIDs)

	glassCard(c, p).FillWidth().Padding(10, 11, 10).Gap(7).Children(func() {
		// Host Header
		ui.Row(c).Padding(0, 2).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, s.host).FontSize(13).FontWeight(660).TextColor(p.ink).SingleLine().Tooltip(s.host)

			model := s.modelSummary()
			if model == "" {
				if s.cancel != nil {
					model = "采样中…"
				} else if s.err == nil {
					model = "等待采样"
				}
			}
			if model != "" {
				ui.Text(c, model).FontSize(11).TextColor(p.inkMute).SingleLine().Grow(1).Tooltip(model)
			} else {
				ui.Spacer(c)
			}

			if !fresh && !s.updated.IsZero() {
				roundedNum(ui.Text(c, s.updated.Format("15:04")).FontSize(10.5).TextColor(p.inkMute))
			} else if fresh && s.latency > 0 {
				roundedNum(ui.Textf(c, "%dms", s.latency.Milliseconds()).FontSize(10.5).TextColor(p.inkMute))
			}

			if fresh && len(s.gpus) > 0 {
				if freeN > 0 {
					copyKey := "cuda:" + s.host
					copied := a.copiedKey == copyKey
					envCmd := formatCUDAEnv(freeIDs)
					txt := fmt.Sprintf("%d 空闲", freeN)
					if copied {
						txt = "已复制"
					}
					btn := ui.ButtonBase(c).Height(20).Padding(0, 8).Radius(10).Center().
						Label(fmt.Sprintf("复制 %s 空闲卡环境变量", s.host)).
						Tooltip("点击复制 " + envCmd)
					bg := p.freeSoft
					if copied || btn.Hovered() || btn.FocusVisible() {
						bg = p.freeGlow
					}
					btn.Background(bg)
					btn.Children(func() {
						roundedNum(ui.Text(c, txt).FontSize(10.5).FontWeight(640).TextColor(p.freeInk))
					})
					btn.OnClick(func() { a.copyWithFeedback(c, copyKey, envCmd) })
				} else {
					ui.Box(c).Height(20).Padding(0, 8).Radius(10).Center().Background(p.well).Children(func() {
						roundedNum(ui.Text(c, "已满").FontSize(10.5).FontWeight(560).TextColor(p.inkMute))
					})
				}
			}
		})

		// Mini-Ring GPU Row(s)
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
				ui.Row(c.Key(base)).Gap(2).FillWidth().Children(func() {
					for i, g := range slots {
						if g == nil {
							emptyOrb(c, p, base+i)
							continue
						}
						a.gpuOrb(c.Key(g.uuid), p, s, *g, fresh, hovered)
					}
				})
			}
		} else if s.err == nil {
			ui.Row(c).Gap(2).FillWidth().Children(func() {
				for i := range cols {
					emptyOrb(c, p, i)
				}
			})
		}

		// Soft inline error banner
		if s.err != nil {
			ui.Row(c).Padding(6, 9).Radius(10).Background(p.actSoft).Gap(6).AlignItems(ui.Center).Children(func() {
				sfsymbols.Symbol(c, "exclamationmark.triangle.fill").Size(11).Color(p.actInk)
				ui.Text(c, s.err.Error()).FontSize(11).TextColor(p.actInk).Grow(1).MaxLines(2).Tooltip(s.err.Error())
				retry := ui.ButtonBase(c).Height(20).Padding(0, 8).Radius(10).Center().Label("重试").Disabled(s.cancel != nil)
				retry.Background(p.pill)
				retry.Children(func() {
					ui.Text(c, "重试").FontSize(10.5).FontWeight(620).TextColor(p.actInk)
				})
				retry.OnClick(func() { a.refresh(s); a.redraw() })
			})
		}
	})
}

func emptyOrb(c *ui.Context, p palette, index int) {
	ui.Column(c).Grow(1).Basis(0).Height(46).Radius(10).Center().Gap(3).Children(func() {
		ui.Box(c).Size(24, 24).Center().Draw(func(pt *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			rad := r.W/2 - 2
			pt.Stroke(ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}, p.ringTrack.Alpha(0.55), rad, 2)
		}).Children(func() {
			roundedNum(ui.Textf(c, "%d", index).FontSize(10).FontWeight(540).TextColor(p.inkMute.Alpha(0.45)))
		})
		ui.Box(c).Height(11)
	})
}

// gpuOrb renders each GPU as a modern Apple-Widget circular mini-ring / luminous mint orb:
//   - FREE: Luminous mint-to-teal Oklab orb with crisp white GPU index — immediately joyful & scannable.
//   - OCCUPIED (VRAM held): Smooth indigo-periwinkle ring encoding exact VRAM ratio + compact GiB below.
//   - ACTIVE (Compute): Vibrant sunset coral-to-tangerine ring encoding utilization % + % below.
func (a *app) gpuOrb(c *ui.Context, p palette, s *server, g gpu, fresh bool, hovered **hoverSample) {
	state := g.activity()
	ratio := g.memRatio()
	isFree := fresh && state == free

	label := fmt.Sprintf("%s GPU %d，%s", s.host, g.index, activityNames[state])
	if !fresh {
		label += "，上次数据"
	}

	b := ui.ButtonBase(c).Grow(1).Basis(0).Height(46).Radius(10).Padding(3, 1, 2).Label(label).Tooltip(g.detail())
	isHover := b.Hovered() || b.FocusVisible()
	if isHover {
		*hovered = &hoverSample{host: s.host, card: g, fresh: fresh}
		b.Background(p.tileHover)
	}

	b.Children(func() {
		ui.Column(c).Fill().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			// Circular Orb / Mini-Ring (26x26)
			ui.Box(c).Size(26, 26).Center().Draw(func(pt *ui.Painter, r ui.Rect) {
				cx, cy := r.X+r.W/2, r.Y+r.H/2
				if isFree {
					// Soft ambient mint halo + luminous gradient orb
					pt.Fill(ui.Rect{X: r.X - 1, Y: r.Y - 1, W: r.W + 2, H: r.H + 2}, p.freeGlow, (r.W+2)/2)
					orb := ui.Rect{X: r.X + 1.5, Y: r.Y + 1.5, W: r.W - 3, H: r.H - 3}
					pt.FillGradient(orb, ui.LinearGradient{From: p.freeA, To: p.freeB, Angle: 135, Oklab: true}, orb.W/2)
				} else {
					rad := r.W/2 - 2.5
					pt.Stroke(ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}, p.ringTrack, rad, 2.8)
					var fromCol, toCol ui.Color
					var frac float32
					switch {
					case !fresh:
						fromCol, toCol = p.staleBar, p.staleBar
						frac = max(ratio, float32(g.utilization)/100)
					case state == reserved:
						fromCol, toCol = p.memA, p.memB
						frac = max(0.08, ratio)
					default:
						fromCol, toCol = p.actA, p.actB
						frac = max(0.10, float32(g.utilization)/100)
					}
					strokeArc(pt, cx, cy, rad, -math.Pi/2, 2*math.Pi*min(0.995, frac), 2.8, fromCol, toCol)
				}
			}).Children(func() {
				idxColor := p.ink
				if isFree {
					idxColor = ui.Hex("#FFFFFF")
				} else if !fresh {
					idxColor = p.staleInk
				}
				roundedNum(ui.Textf(c, "%d", g.index).FontSize(11).FontWeight(700).TextColor(idxColor))
			})

			// Clean bottom caption
			capText := "空闲"
			capColor := p.freeInk.Alpha(0.82)
			if !fresh {
				capColor = p.staleInk
				if state == active {
					capText = fmt.Sprintf("%d%%", g.utilization)
				} else if state == reserved {
					capText = g.compactMem()
				}
			} else if state == reserved {
				capText = g.compactMem()
				capColor = p.memInk
			} else if state == active {
				capText = fmt.Sprintf("%d%%", g.utilization)
				capColor = p.actInk
			}
			roundedNum(ui.Text(c, capText).FontSize(9.5).FontWeight(620).TextColor(capColor)).SingleLine()
		})
	})

	b.OnClick(func() { a.selectGPU(s.host, g.uuid) })
}
