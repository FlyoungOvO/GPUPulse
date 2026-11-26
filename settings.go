package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/sfsymbols"
	"github.com/egoist/mygo/ui"
)

func (a *app) settingsView(c *ui.Context) {
	p := setupRoot(c)
	now := time.Now()

	ui.Column(c).Fill().Draw(func(pt *ui.Painter, r ui.Rect) {
		paintAmbientAura(pt, r, p.auraLeft, p.auraRight)
	}).Children(func() {
		ui.Row(c).Padding(16, 20, 12).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Box(c).Size(34, 34).Radius(11).Center().Draw(func(pt *ui.Painter, r ui.Rect) {
				pt.FillGradient(r, ui.LinearGradient{From: p.freeA, To: p.freeB, Angle: 135, Oklab: true}, 11)
			}).Children(func() {
				brandMark(c, 19, ui.Hex("#FFFFFF"))
			})
			ui.Column(c).Gap(1).Grow(1).Children(func() {
				ui.Text(c, "GPUPulse 设置").FontSize(16).FontWeight(700).TextColor(p.ink)
				muted(c, p, "管理 SSH 主机、采样频率与菜单栏外观").FontSize(11.5)
			})
		})

		ui.Scroll(c).Grow(1).Basis(0).Padding(4, 18, 18).Gap(12).Children(func() {
			// Section 1: Monitored SSH Hosts
			ui.Column(c).Gap(6).Children(func() {
				ui.Row(c).Padding(0, 4).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "监控服务器").FontSize(12).FontWeight(650).TextColor(p.inkSub).Grow(1)
					roundedNum(muted(c, p, fmt.Sprintf("%d 台主机", len(a.prefs.hosts))).FontSize(11))
				})

				glassCard(c, p).FillWidth().Children(func() {
					for i, host := range a.prefs.hosts {
						if i > 0 {
							hairline(c, p)
						}
						s := a.servers[host]
						dot := p.staleBar
						meta := "等待采样"
						if s != nil {
							switch {
							case s.err != nil:
								dot = p.actA
								meta = "连接异常"
							case s.fresh(now, a.prefs.interval):
								dot = p.freeA
								if len(s.gpus) > 0 {
									meta = fmt.Sprintf("%d 卡 · %s", len(s.gpus), s.modelSummary())
								} else {
									meta = "在线"
								}
							case s.cancel != nil:
								meta = "采样中…"
							}
						}
						ui.Row(c.Key(host)).Padding(9, 12, 9, 14).AlignItems(ui.Center).Gap(8).Children(func() {
							ui.Box(c).Size(7, 7).Radius(3.5).Background(dot)
							ui.Column(c).Grow(1).Gap(1).Children(func() {
								ui.Text(c, host).FontSize(13).FontWeight(620).TextColor(p.ink).SingleLine()
								muted(c, p, meta).FontSize(11).SingleLine()
							})
							circleIconBtn(c, p, "minus.circle", "移除 "+host, 26).OnClick(func() { a.removeHost(host) })
						})
					}
					if len(a.prefs.hosts) > 0 {
						hairline(c, p)
					}
					ui.Column(c).Padding(10, 12).Gap(6).Children(func() {
						ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
							ui.TextInput(c.Key("alias"), &a.newHost).
								Placeholder("SSH 别名，例如 gpu-lab").
								Grow(1).
								Label("SSH 别名").
								OnSubmit(a.addHost).
								OnChange(func() { a.message = "" })
							ui.PrimaryButton(c, "添加").
								Disabled(strings.TrimSpace(a.newHost) == "").
								OnClick(a.addHost)
						})
						if a.message != "" {
							ui.Text(c, a.message).FontSize(11.5).TextColor(p.actInk)
						}
					})
				})

				var matches []string
				for _, h := range a.suggestions {
					if !a.prefs.contains(h) && strings.Contains(strings.ToLower(h), strings.ToLower(strings.TrimSpace(a.newHost))) {
						matches = append(matches, h)
						if len(matches) == 6 {
							break
						}
					}
				}
				if len(matches) > 0 {
					ui.Column(c).Padding(2, 4, 0).Gap(5).Children(func() {
						muted(c, p, "从 ~/.ssh/config 快速添加").FontSize(11)
						ui.Row(c).Wrap().Gap(6).Children(func() {
							for _, h := range matches {
								chip := ui.ButtonBase(c).Height(24).Padding(0, 10).Radius(12).Center().Label("添加 " + h)
								bg := p.card
								if chip.Hovered() || chip.FocusVisible() {
									bg = p.well
								}
								chip.Background(bg).Border(1, p.hairline)
								chip.Children(func() {
									ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
										sfsymbols.Symbol(c, "plus").Size(9.5).Weight(sfsymbols.Semibold).Color(p.freeInk)
										ui.Text(c, h).FontSize(11.5).FontWeight(550).TextColor(p.ink)
									})
								})
								chip.OnClick(func() { a.newHost = h; a.addHost() })
							}
						})
					})
				} else {
					muted(c, p, "使用 ~/.ssh/config 中已配置免密登录的 Host 别名。").FontSize(11).Padding(0, 4)
				}
			})

			// Section 2: Sampling & Menu Bar
			ui.Column(c).Gap(6).Children(func() {
				ui.Text(c, "采样与菜单栏").FontSize(12).FontWeight(650).TextColor(p.inkSub).Padding(0, 4)
				glassCard(c, p).FillWidth().Padding(13, 14).Gap(11).Children(func() {
					ui.Column(c).Gap(7).Children(func() {
						ui.Row(c).AlignItems(ui.Center).Children(func() {
							ui.Text(c, "自动刷新间隔").FontSize(12.5).FontWeight(600).TextColor(p.ink).Grow(1)
							muted(c, p, "异常自动退避至 2 分钟").FontSize(11)
						})
						index := slices.Index(intervals, a.prefs.interval)
						if index < 0 {
							index = 1
						}
						pillSegmented(c, p, &index, "自动刷新间隔", true, "15 秒", "30 秒", "1 分钟", "2 分钟").
							OnChange(func() { a.changeInterval(intervals[index]) })
					})

					hairline(c, p)

					ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
						ui.Column(c).Grow(1).Gap(1).Children(func() {
							ui.Text(c, "菜单栏显示空闲数").FontSize(12.5).FontWeight(600).TextColor(p.ink)
							muted(c, p, "在图标旁直接显示 空闲/总数").FontSize(11)
						})
						showCount := a.prefs.showMenuCount
						ui.Switch(c, &showCount).Label("菜单栏显示空闲数").OnChange(func() {
							a.setShowMenuCount(showCount)
						})
					})

					hairline(c, p)

					ui.Row(c).AlignItems(ui.Center).Children(func() {
						muted(c, p, "配置自动保存在本地 config.json").FontSize(11).Grow(1).SingleLine().Tooltip(a.prefs.path)
						ui.Button(c, "立即刷新全部").
							Disabled(len(a.servers) == 0 || a.summary().busy).
							OnClick(a.refreshAll)
					})
				})
			})

			// Section 3: Visual Ring Semantics
			ui.Column(c).Gap(6).Children(func() {
				ui.Text(c, "状态环说明").FontSize(12).FontWeight(650).TextColor(p.inkSub).Padding(0, 4)
				glassCard(c, p).FillWidth().Padding(11, 14).Gap(7).Children(func() {
					ringLegend(c, p, p.freeA, "空闲", "翠绿光球 · 利用率 < 10% 且无进程、低显存")
					hairline(c, p)
					ringLegend(c, p, p.memA, "占显存", "靛蓝显存环 · 弧长表示显存占比，下方显示已用显存")
					hairline(c, p)
					ringLegend(c, p, p.actA, "运行中", "珊瑚算力环 · 弧长表示计算利用率，下方显示百分比")
				})
			})
		})
	})
}

func ringLegend(c *ui.Context, p palette, dot ui.Color, title, desc string) {
	ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Box(c).Size(7, 7).Radius(3.5).Background(dot)
		ui.Text(c, title).FontSize(12).FontWeight(620).TextColor(p.ink).Width(42)
		muted(c, p, desc).FontSize(11).Grow(1)
	})
}
