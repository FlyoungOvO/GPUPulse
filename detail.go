package main

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/plugins/sfsymbols"
	"github.com/egoist/mygo/ui"
)

func (a *app) deviceView(c *ui.Context, p palette, s *server, g gpu) {
	c.OnWindowShortcut(0, ui.KeyEscape, a.clearSelection)
	c.OnWindowShortcut(0, ui.KeyLeft, func() { a.selectRelativeGPU(-1) })
	c.OnWindowShortcut(0, ui.KeyRight, func() { a.selectRelativeGPU(1) })

	fresh := s.fresh(time.Now(), a.prefs.interval)
	state := g.activity()
	pos := slices.IndexFunc(s.gpus, func(x gpu) bool { return x.uuid == g.uuid })

	auraL, auraR := p.auraLeft, p.auraRight
	badgeBg, badgeFg, badgeDot := p.freeSoft, p.freeInk, p.freeA
	if !fresh {
		badgeBg, badgeFg, badgeDot = p.well, p.staleInk, p.staleBar
	} else if state == reserved {
		auraL = p.memA.Alpha(0.14)
		badgeBg, badgeFg, badgeDot = p.memSoft, p.memInk, p.memA
	} else if state == active {
		auraL = p.actA.Alpha(0.14)
		auraR = p.actB.Alpha(0.11)
		badgeBg, badgeFg, badgeDot = p.actSoft, p.actInk, p.actA
	}

	ui.Column(c).Fill().Draw(func(pt *ui.Painter, r ui.Rect) {
		paintAmbientAura(pt, r, auraL, auraR)
	}).Children(func() {
		// Modern Navigation Header
		ui.Row(c).Padding(11, 14, 6).AlignItems(ui.Center).Gap(6).Children(func() {
			circleIconBtn(c, p, "chevron.left", "返回服务器列表", 26).OnClick(a.clearSelection)
			ui.Column(c).Grow(1).Gap(1).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Text(c, s.host).FontSize(13).FontWeight(660).TextColor(p.ink).SingleLine()
					roundedNum(ui.Textf(c, "GPU %02d", g.index).FontSize(12.5).FontWeight(680).TextColor(p.inkSub))
				})
				ui.Text(c, g.shortName()).FontSize(10.5).TextColor(p.inkMute).SingleLine()
			})

			if len(s.gpus) > 1 {
				ui.Row(c).AlignItems(ui.Center).Gap(2).Padding(2).Radius(12).Background(p.well).Children(func() {
					prev := ui.ButtonBase(c).Size(20, 20).Radius(10).Center().Label("上一张 GPU").Tooltip("上一张 GPU (←)")
					if prev.Hovered() {
						prev.Background(p.pill)
					}
					prev.Children(func() { sfsymbols.Symbol(c, "chevron.left").Size(9.5).Weight(sfsymbols.Semibold).Color(p.inkSub) })
					prev.OnClick(func() { a.selectRelativeGPU(-1) })

					roundedNum(ui.Textf(c, "%d/%d", pos+1, len(s.gpus)).FontSize(10.5).FontWeight(600).TextColor(p.inkMute)).Padding(0, 3)

					next := ui.ButtonBase(c).Size(20, 20).Radius(10).Center().Label("下一张 GPU").Tooltip("下一张 GPU (→)")
					if next.Hovered() {
						next.Background(p.pill)
					}
					next.Children(func() { sfsymbols.Symbol(c, "chevron.right").Size(9.5).Weight(sfsymbols.Semibold).Color(p.inkSub) })
					next.OnClick(func() { a.selectRelativeGPU(1) })
				})
			}
		})

		ui.Scroll(c.Key(g.uuid)).Grow(1).Basis(0).Padding(4, 12, 12).Gap(9).Children(func() {
			// Status + Quick Copy Row
			ui.Row(c).Padding(0, 4).AlignItems(ui.Center).Gap(6).Children(func() {
				statusText := activityNames[state]
				if !fresh {
					statusText = "上次数据"
				}
				ui.Row(c).AlignItems(ui.Center).Gap(5).Padding(4, 9).Radius(11).Background(badgeBg).Children(func() {
					ui.Box(c).Size(6, 6).Radius(3).Background(badgeDot)
					ui.Text(c, statusText).FontSize(11).FontWeight(640).TextColor(badgeFg)
				})
				ui.Spacer(c)

				cudaCopied := a.copiedKey == "detail-cuda"
				cudaTxt := "CUDA"
				cudaIcon := "terminal"
				if cudaCopied {
					cudaTxt = "已复制"
					cudaIcon = "checkmark"
				}
				pillAction(c, p, cudaIcon, cudaTxt, "复制 CUDA_VISIBLE_DEVICES", cudaCopied).
					Tooltip(fmt.Sprintf("复制 CUDA_VISIBLE_DEVICES=%d", g.index)).
					OnClick(func() { a.copyWithFeedback(c, "detail-cuda", fmt.Sprintf("CUDA_VISIBLE_DEVICES=%d", g.index)) })

				sshCopied := a.copiedKey == "detail-ssh"
				sshTxt := "复制 SSH 命令"
				sshIcon := "doc.on.doc"
				if sshCopied {
					sshTxt = "已复制 SSH 命令"
					sshIcon = "checkmark"
				}
				pillAction(c, p, sshIcon, sshTxt, sshTxt, sshCopied).
					Tooltip("复制 ssh " + s.host).
					OnClick(func() { a.copyWithFeedback(c, "detail-ssh", "ssh "+s.host) })
			})

			// Dual Smooth Circular Gauges Card (Apple Fitness / CleanMyMac feel)
			glassCard(c, p).FillWidth().Padding(13, 14).Gap(10).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
					// Compute Ring
					uFrom, uTo := p.freeA, p.freeB
					if g.utilization >= 10 {
						uFrom, uTo = p.actA, p.actB
					}
					ringMetricTile(
						c, p,
						float32(g.utilization)/100,
						fmt.Sprintf("%d%%", g.utilization),
						"计算负载",
						"实时利用率",
						uFrom, uTo,
					)

					ui.Box(c).Width(1).Height(44).Background(p.hairline)

					// VRAM Ring
					memRatio := g.memRatio()
					mFrom, mTo := p.freeA, p.freeB
					if memRatio >= 0.08 {
						mFrom, mTo = p.memA, p.memB
					}
					if memRatio >= 0.85 {
						mFrom, mTo = p.actA, p.actB
					}
					ringMetricTile(
						c, p,
						memRatio,
						fmt.Sprintf("%.0f%%", memRatio*100),
						"显存占用",
						fmt.Sprintf("%.1f / %.0f GiB", float64(g.used)/1024, float64(g.total)/1024),
						mFrom, mTo,
					)
				})

				hairline(c, p)

				// Clean 3-Stat Sensor Strip inside the same card
				tempVal, tempColor := "—", p.ink
				if g.temperature != nil {
					tempVal = fmt.Sprintf("%.0f°C", *g.temperature)
					if *g.temperature >= 80 {
						tempColor = p.actInk
					}
				}
				powerVal := "—"
				if g.watts != nil {
					powerVal = fmt.Sprintf("%.0fW", *g.watts)
					if g.limit != nil && *g.limit > 0 {
						powerVal = fmt.Sprintf("%.0f / %.0fW", *g.watts, *g.limit)
					}
				}
				latVal := "—"
				if s.latency > 0 {
					latVal = fmt.Sprintf("%dms", s.latency.Milliseconds())
				}

				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					miniStat(c, p, "thermometer.medium", "温度", tempVal, tempColor)
					miniStat(c, p, "bolt.fill", "功耗", powerVal, p.ink)
					miniStat(c, p, "dot.radiowaves.left.and.right", "延迟", latVal, p.ink)
				})
			})

			// Compute Processes Card
			glassCard(c, p).FillWidth().Padding(11, 14, 12).Gap(7).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Text(c, "计算进程").FontSize(12.5).FontWeight(650).TextColor(p.ink)
					ui.Box(c).Height(18).Padding(0, 7).Radius(9).Center().Background(p.well).Children(func() {
						roundedNum(ui.Textf(c, "%d", len(g.processes)).FontSize(10.5).FontWeight(650).TextColor(p.inkSub))
					})
					ui.Spacer(c)
					if len(g.processes) > 0 {
						muted(c, p, "按显存排序").FontSize(10.5)
					}
				})

				if len(g.processes) == 0 {
					ui.Row(c).Padding(5, 0).Gap(6).AlignItems(ui.Center).Children(func() {
						sfsymbols.Symbol(c, "checkmark.circle.fill").Size(13).Color(p.freeA)
						muted(c, p, "采样时没有计算进程").FontSize(11.5)
					})
				} else {
					for i, proc := range g.processes {
						if i > 0 {
							hairline(c, p)
						}
						ui.Row(c.Key(proc.pid)).Padding(4, 0).AlignItems(ui.Center).Gap(9).Children(func() {
							ui.Box(c).Size(24, 24).Radius(8).Background(p.memSoft).Center().Children(func() {
								sfsymbols.Symbol(c, "cpu").Size(11.5).Weight(sfsymbols.Medium).Color(p.memInk)
							})
							ui.Column(c).Grow(1).Gap(1).Children(func() {
								ui.Text(c, proc.displayName()).FontSize(12.5).FontWeight(600).TextColor(p.ink).SingleLine().Tooltip(proc.name)
								roundedNum(muted(c, p, fmt.Sprintf("%s · PID %d", proc.owner, proc.pid)).FontSize(11)).SingleLine()
							})
							if proc.memory >= 0 {
								ui.Column(c).AlignItems(ui.End).Gap(1).Children(func() {
									roundedNum(ui.Textf(c, "%.1f GiB", float64(proc.memory)/1024).FontSize(12).FontWeight(660).TextColor(p.ink))
									if g.total > 0 {
										roundedNum(muted(c, p, fmt.Sprintf("%.0f%%", 100*float64(proc.memory)/float64(g.total))).FontSize(10))
									}
								})
							}
						})
					}
				}
			})
		})
	})
}

func ringMetricTile(c *ui.Context, p palette, frac float32, centerTxt, title, subtitle string, fromCol, toCol ui.Color) {
	f := min(1, max(0, frac))
	ui.Row(c).Grow(1).Basis(0).AlignItems(ui.Center).Gap(9).Children(func() {
		ui.Box(c).Size(46, 46).Center().Draw(func(pt *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			rad := r.W/2 - 3.5
			pt.Stroke(ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}, p.ringTrack, rad, 4.5)
			if f > 0.005 {
				strokeArc(pt, cx, cy, rad, -math.Pi/2, 2*math.Pi*min(0.995, f), 4.5, fromCol, toCol)
			}
		}).Children(func() {
			roundedNum(ui.Text(c, centerTxt).FontSize(11.5).FontWeight(720).TextColor(p.ink))
		})
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(12.5).FontWeight(650).TextColor(p.ink).SingleLine()
			roundedNum(muted(c, p, subtitle).FontSize(10.5)).SingleLine()
		})
	})
}

func miniStat(c *ui.Context, p palette, symbol, label, value string, valCol ui.Color) {
	ui.Column(c).Grow(1).Basis(0).Center().Gap(2).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(3).Children(func() {
			sfsymbols.Symbol(c, symbol).Size(9.5).Color(p.inkMute)
			muted(c, p, label).FontSize(10)
		})
		roundedNum(ui.Text(c, value).FontSize(12.5).FontWeight(680).TextColor(valCol))
	})
}
