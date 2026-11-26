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

	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Padding(14, 18, 12).AlignItems(ui.Center).Gap(9).Children(func() {
			brandMark(c, 20, p.tones[free].led)
			ui.Text(c, "GPUPulse 设置").FontSize(15).FontWeight(700).TextColor(p.text).Grow(1)
			muted(c, p, fmt.Sprintf("%d 台主机", len(a.prefs.hosts))).FontSize(11.5).FontFeatures("tnum")
		})
		hairline(c, p)

		ui.Scroll(c).Grow(1).Basis(0).Padding(14, 18, 18).Gap(16).Children(func() {
			// Section 1: Monitored SSH Hosts (flat hairline list, no card cage)
			ui.Column(c).Gap(8).Children(func() {
				ui.Text(c, "监控服务器").FontSize(12).FontWeight(650).TextColor(p.textSub)

				if len(a.prefs.hosts) > 0 {
					ui.Column(c).Children(func() {
						for i, host := range a.prefs.hosts {
							if i > 0 {
								hairline(c, p)
							}
							s := a.servers[host]
							dot := p.textMute
							meta := "等待采样"
							if s != nil {
								switch {
								case s.err != nil:
									dot = p.tones[active].led
									meta = "连接异常"
								case s.fresh(now, a.prefs.interval):
									dot = p.tones[free].led
									if len(s.gpus) > 0 {
										meta = fmt.Sprintf("%d 卡 · %s", len(s.gpus), s.modelSummary())
									} else {
										meta = "在线"
									}
								case s.cancel != nil:
									meta = "采样中…"
								}
							}
							ui.Row(c.Key(host)).Padding(7, 2).AlignItems(ui.Center).Gap(8).Children(func() {
								ui.Box(c).Size(6, 6).Radius(3).Background(dot)
								ui.Text(c, host).FontSize(13).FontWeight(600).TextColor(p.text).SingleLine()
								muted(c, p, meta).FontSize(11).SingleLine().Grow(1)
								iconBtn(c, p, "minus.circle", "移除 "+host, 24).OnClick(func() { a.removeHost(host) })
							})
						}
					})
				}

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
					ui.Text(c, a.message).FontSize(11.5).TextColor(p.tones[active].ink)
				}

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
					ui.Column(c).Gap(5).Children(func() {
						muted(c, p, "从 ~/.ssh/config 快速添加").FontSize(11)
						ui.Row(c).Wrap().Gap(5).Children(func() {
							for _, h := range matches {
								chip := ui.ButtonBase(c).Height(23).Padding(0, 8).Radius(6).Center().Label("添加 " + h)
								bg := p.bay
								if chip.Hovered() || chip.FocusVisible() {
									bg = p.bayHover
								}
								chip.Background(bg)
								chip.Children(func() {
									ui.Row(c).AlignItems(ui.Center).Gap(3.5).Children(func() {
										sfsymbols.Symbol(c, "plus").Size(9.5).Weight(sfsymbols.Semibold).Color(p.accent)
										ui.Text(c, h).FontSize(11.5).FontWeight(540).TextColor(p.text)
									})
								})
								chip.OnClick(func() { a.newHost = h; a.addHost() })
							}
						})
					})
				} else {
					muted(c, p, "使用 ~/.ssh/config 中已配置免密登录的 Host 别名。").FontSize(11)
				}
			})

			hairline(c, p)

			// Section 2: Sampling & Menu Bar
			ui.Column(c).Gap(10).Children(func() {
				ui.Text(c, "采样与菜单栏").FontSize(12).FontWeight(650).TextColor(p.textSub)

				ui.Column(c).Gap(6).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Children(func() {
						ui.Text(c, "自动刷新间隔").FontSize(12.5).FontWeight(560).TextColor(p.text).Grow(1)
						muted(c, p, "异常自动退避至 2 分钟").FontSize(11)
					})
					index := slices.Index(intervals, a.prefs.interval)
					if index < 0 {
						index = 1
					}
					compactSegmented(c, p, &index, "自动刷新间隔", true, "15 秒", "30 秒", "1 分钟", "2 分钟").
						OnChange(func() { a.changeInterval(intervals[index]) })
				})

				ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
					ui.Column(c).Grow(1).Gap(1).Children(func() {
						ui.Text(c, "菜单栏显示空闲数").FontSize(12.5).FontWeight(560).TextColor(p.text)
						muted(c, p, "在图标旁显示 空闲/总数").FontSize(11)
					})
					showCount := a.prefs.showMenuCount
					ui.Switch(c, &showCount).Label("菜单栏显示空闲数").OnChange(func() {
						a.setShowMenuCount(showCount)
					})
				})

				ui.Row(c).AlignItems(ui.Center).Children(func() {
					muted(c, p, "纯 Go 配置 · config.json").FontSize(11).Grow(1).SingleLine().Tooltip(a.prefs.path)
					ui.Button(c, "立即刷新全部").
						Disabled(len(a.servers) == 0 || a.summary().busy).
						OnClick(a.refreshAll)
				})
			})

			hairline(c, p)

			// Section 3: Compact Legend
			ui.Column(c).Gap(6).Children(func() {
				ui.Text(c, "状态判定").FontSize(12).FontWeight(650).TextColor(p.textSub)
				legendLine(c, p, free, "空闲", "利用率 < 10%、无计算进程且显存 < max(1 GiB, 5%)")
				legendLine(c, p, reserved, "占显存", "利用率 < 10%，已有进程或显存明显占用（槽内显示已用显存）")
				legendLine(c, p, active, "运行中", "计算利用率 ≥ 10%（槽内显示利用率，水位表示显存占比）")
			})
		})
	})
}

func legendLine(c *ui.Context, p palette, state activity, title, desc string) {
	ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
		ui.Box(c).Size(6.5, 6.5).Radius(3.5).Background(p.tones[state].led)
		ui.Text(c, title).FontSize(11.5).FontWeight(620).TextColor(p.tones[state].ink).Width(42)
		muted(c, p, desc).FontSize(11).Grow(1)
	})
}
