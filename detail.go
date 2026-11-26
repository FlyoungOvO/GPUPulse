package main

import (
	"fmt"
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
	t := p.tones[state]
	if !fresh {
		t = p.stale
	}
	pos := slices.IndexFunc(s.gpus, func(x gpu) bool { return x.uuid == g.uuid })

	ui.Column(c).Fill().Children(func() {
		// Compact Top Navigation Bar
		ui.Row(c).Padding(10, 12, 8).AlignItems(ui.Center).Gap(6).Children(func() {
			iconBtn(c, p, "chevron.left", "返回服务器列表", 24).OnClick(a.clearSelection)
			ui.Text(c, s.host).FontSize(13).FontWeight(650).TextColor(p.text).SingleLine()
			ui.Text(c, "/").FontSize(12).TextColor(p.textMute)
			ui.Textf(c, "GPU %02d", g.index).FontSize(13).FontWeight(700).FontFeatures("tnum").TextColor(p.text)

			ui.Box(c).Size(6, 6).Radius(3).Background(t.led)
			statusText := activityNames[state]
			if !fresh {
				statusText = "过期"
			}
			ui.Text(c, statusText).FontSize(11).FontWeight(600).TextColor(t.ink).Grow(1)

			if len(s.gpus) > 1 {
				ui.Row(c).AlignItems(ui.Center).Gap(1).Padding(1.5).Radius(6).Background(p.well).Children(func() {
					prev := ui.ButtonBase(c).Size(20, 20).Radius(4.5).Center().Label("上一张 GPU").Tooltip("上一张 GPU (←)")
					if prev.Hovered() {
						prev.Background(p.bayHover)
					}
					prev.Children(func() { sfsymbols.Symbol(c, "chevron.left").Size(9.5).Weight(sfsymbols.Semibold).Color(p.textSub) })
					prev.OnClick(func() { a.selectRelativeGPU(-1) })

					ui.Textf(c, "%d/%d", pos+1, len(s.gpus)).FontSize(10.5).FontWeight(560).FontFeatures("tnum").TextColor(p.textMute).Padding(0, 3)

					next := ui.ButtonBase(c).Size(20, 20).Radius(4.5).Center().Label("下一张 GPU").Tooltip("下一张 GPU (→)")
					if next.Hovered() {
						next.Background(p.bayHover)
					}
					next.Children(func() { sfsymbols.Symbol(c, "chevron.right").Size(9.5).Weight(sfsymbols.Semibold).Color(p.textSub) })
					next.OnClick(func() { a.selectRelativeGPU(1) })
				})
			}
		})
		hairline(c, p)

		ui.Scroll(c.Key(g.uuid)).Grow(1).Basis(0).Children(func() {
			// Identity + Quick Copy Band
			ui.Row(c).Padding(10, 14).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Column(c).Grow(1).Gap(1).Children(func() {
					ui.Text(c, g.shortName()).FontSize(12.5).FontWeight(600).TextColor(p.text).SingleLine().Tooltip(g.name)
					if !s.updated.IsZero() {
						muted(c, p, s.updated.Format("15:04:05")+" 采样").FontSize(10.5).FontFeatures("tnum")
					}
				})

				cudaCopied := a.copiedKey == "detail-cuda"
				cudaTxt := "CUDA"
				cudaIcon := "terminal"
				if cudaCopied {
					cudaTxt = "已复制"
					cudaIcon = "checkmark"
				}
				flatAction(c, p, cudaIcon, cudaTxt, "复制 CUDA_VISIBLE_DEVICES", cudaCopied).
					Tooltip(fmt.Sprintf("复制 CUDA_VISIBLE_DEVICES=%d", g.index)).
					OnClick(func() { a.copyWithFeedback(c, "detail-cuda", fmt.Sprintf("CUDA_VISIBLE_DEVICES=%d", g.index)) })

				sshCopied := a.copiedKey == "detail-ssh"
				sshTxt := "复制 SSH 命令"
				sshIcon := "doc.on.doc"
				if sshCopied {
					sshTxt = "已复制 SSH 命令"
					sshIcon = "checkmark"
				}
				flatAction(c, p, sshIcon, sshTxt, sshTxt, sshCopied).
					Tooltip("复制 ssh " + s.host).
					OnClick(func() { a.copyWithFeedback(c, "detail-ssh", "ssh "+s.host) })
			})
			hairline(c, p)

			// Dual Precision Meters Band
			ui.Column(c).Padding(11, 14).Gap(10).Children(func() {
				utilColor := p.tones[active].led
				if g.utilization < 10 {
					utilColor = p.tones[free].led
				} else if g.utilization < 45 {
					utilColor = p.tones[reserved].led
				}
				precisionBar(c, p, "计算负载", fmt.Sprintf("%d%%", g.utilization), "", float32(g.utilization)/100, utilColor)

				memRatio := g.memRatio()
				memColor := p.tones[reserved].led
				if memRatio < 0.08 {
					memColor = p.tones[free].led
				} else if memRatio >= 0.85 {
					memColor = p.tones[active].led
				}
				precisionBar(c, p, "显存占用",
					fmt.Sprintf("%.1f / %.1f GiB", float64(g.used)/1024, float64(g.total)/1024),
					fmt.Sprintf("%.0f%%", memRatio*100),
					memRatio, memColor)
			})
			hairline(c, p)

			// 3-Column Inline Hardware Spec Strip (zero card boxes!)
			tempVal := "—"
			tempColor := p.text
			if g.temperature != nil {
				tempVal = fmt.Sprintf("%.0f°C", *g.temperature)
				if *g.temperature >= 82 {
					tempColor = p.tones[active].ink
				} else if *g.temperature >= 70 {
					tempColor = p.tones[reserved].ink
				}
			}
			powerVal := "—"
			if g.watts != nil {
				powerVal = fmt.Sprintf("%.0fW", *g.watts)
				if g.limit != nil && *g.limit > 0 {
					powerVal = fmt.Sprintf("%.0f/%.0fW", *g.watts, *g.limit)
				}
			}
			latVal := "—"
			if s.latency > 0 {
				latVal = fmt.Sprintf("%dms", s.latency.Milliseconds())
			}

			ui.Row(c).FillWidth().Padding(9, 14).AlignItems(ui.Center).Children(func() {
				specCell(c, p, "核心温度", tempVal, tempColor)
				ui.Box(c).Width(1).Height(26).Background(p.hairline)
				specCell(c, p, "实时功耗", powerVal, p.text)
				ui.Box(c).Width(1).Height(26).Background(p.hairline)
				specCell(c, p, "采集延迟", latVal, p.text)
			})
			hairline(c, p)

			// Compute Processes Band
			ui.Column(c).Padding(10, 14, 12).Gap(6).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Children(func() {
					ui.Textf(c, "计算进程  %d", len(g.processes)).FontSize(12).FontWeight(650).FontFeatures("tnum").TextColor(p.textSub).Grow(1)
					if len(g.processes) > 0 {
						muted(c, p, "显存").FontSize(10.5)
					}
				})

				if len(g.processes) == 0 {
					ui.Row(c).Padding(6, 0).Gap(6).AlignItems(ui.Center).Children(func() {
						sfsymbols.Symbol(c, "checkmark.circle.fill").Size(12.5).Color(p.tones[free].led)
						muted(c, p, "采样时没有计算进程").FontSize(11.5)
					})
				} else {
					for i, proc := range g.processes {
						if i > 0 {
							hairline(c, p)
						}
						ui.Row(c.Key(proc.pid)).Padding(4, 0).AlignItems(ui.Center).Gap(8).Children(func() {
							ui.Box(c).Size(2.5, 22).Radius(1.5).Background(p.tones[reserved].led)
							ui.Column(c).Grow(1).Gap(1).Children(func() {
								ui.Text(c, proc.displayName()).FontSize(12.5).FontWeight(580).TextColor(p.text).SingleLine().Tooltip(proc.name)
								muted(c, p, fmt.Sprintf("%s · PID %d", proc.owner, proc.pid)).FontSize(11).FontFeatures("tnum").SingleLine()
							})
							if proc.memory >= 0 {
								ui.Column(c).AlignItems(ui.End).Gap(1).Children(func() {
									ui.Textf(c, "%.1f GiB", float64(proc.memory)/1024).FontSize(12).FontWeight(620).FontFeatures("tnum").TextColor(p.text)
									if g.total > 0 {
										muted(c, p, fmt.Sprintf("%.0f%%", 100*float64(proc.memory)/float64(g.total))).FontSize(10).FontFeatures("tnum")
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

func specCell(c *ui.Context, p palette, label, value string, color ui.Color) {
	ui.Column(c).Grow(1).Basis(0).Center().Gap(2).Children(func() {
		muted(c, p, label).FontSize(10.5)
		ui.Text(c, value).FontSize(13).FontWeight(680).FontFeatures("tnum").TextColor(color)
	})
}

func precisionBar(c *ui.Context, p palette, label, value, pct string, fraction float32, color ui.Color) {
	frac := min(1, max(0, fraction))
	ui.Column(c).Gap(5).Children(func() {
		ui.Row(c).AlignItems(ui.End).Gap(5).Children(func() {
			muted(c, p, label).FontSize(11.5).FontWeight(540).Grow(1)
			ui.Text(c, value).FontSize(13).FontWeight(680).FontFeatures("tnum").TextColor(p.text)
			if pct != "" {
				muted(c, p, pct).FontSize(11).FontFeatures("tnum")
			}
		})
		ui.Box(c).FillWidth().Height(5).Draw(func(pt *ui.Painter, r ui.Rect) {
			rad := r.H / 2
			pt.Fill(r, p.well, rad)
			if frac > 0.005 {
				w := max(rad*2, r.W*frac)
				pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: min(r.W, w), H: r.H}, color, rad)
			}
		})
	})
}
