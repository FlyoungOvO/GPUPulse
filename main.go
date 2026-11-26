package main

import (
	_ "embed"
	"log"
	"os"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed Resources/MenuMark.png
var menuMark []byte

const panelWidth = 356

func (a *app) toggle() {
	if a.panel != nil {
		a.panel.Close()
		return
	}
	a.clearSelection()
	a.refreshStale()
	a.panel = mygo.NewFlyout(mygo.FlyoutOptions{
		Tray:      a.tray,
		Placement: mygo.PlacementBottom,
		Width:     panelWidth,
		Height:    a.panelHeight(),
		Focusable: true,
		Popover:   true,
		Content:   ui.View(a.dashboard),
	})
	a.panel.OnClosed(func() { a.panel = nil })
}

func (a *app) openSettings() {
	if a.panel != nil {
		a.panel.Close()
	}
	if a.settings == nil {
		a.suggestions = sshAliases()
		a.settings = mygo.NewWindow(mygo.WindowOptions{
			Title:     "GPUPulse 设置",
			Width:     408,
			Height:    580,
			MinWidth:  360,
			MinHeight: 400,
			Content:   ui.View(a.settingsView),
		})
		a.settings.OnClosed(func() { a.settings = nil })
	}
	a.settings.Show()
	a.settings.Focus()
}

func (a *app) showTrayMenu() {
	if a.tray == nil {
		return
	}
	m := mygo.NewMenu([]*mygo.MenuItem{
		{
			Label: "打开监控面板",
			Click: func(*mygo.MenuItem, *mygo.Window) { a.toggle() },
		},
		{
			Label:       "立即刷新",
			Accelerator: "CmdOrCtrl+R",
			Disabled:    len(a.servers) == 0,
			Click:       func(*mygo.MenuItem, *mygo.Window) { a.refreshAll() },
		},
		{
			Label:       "设置…",
			Accelerator: "CmdOrCtrl+,",
			Click:       func(*mygo.MenuItem, *mygo.Window) { a.openSettings() },
		},
		mygo.Separator(),
		{
			Label:       "退出 GPUPulse",
			Accelerator: "CmdOrCtrl+Q",
			Click:       func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() },
		},
	})
	a.tray.SetMenu(m)
	a.tray.PopUpMenu()
	a.tray.SetMenu(nil)
}

func (a *app) ready() {
	var err error
	a.tray, err = mygo.NewTray(mygo.TrayOptions{
		ID:              "GPUPulse",
		Icon:            menuMark,
		IconIsTemplate:  true,
		MonospacedTitle: true,
		ToolTip:         "GPUPulse",
	})
	if err != nil {
		log.Fatal(err)
	}
	a.tray.OnClick(a.toggle)
	a.tray.OnRightClick(a.showTrayMenu)

	for _, host := range a.prefs.hosts {
		a.servers[host] = &server{host: host}
	}
	a.refreshAll()
	mygo.Power.OnResume(a.refreshAll)

	if slices.Contains(os.Args, "--ui-preview") {
		a.preview = mygo.NewWindow(mygo.WindowOptions{
			Title:     "GPUPulse",
			Width:     panelWidth,
			Height:    a.panelHeight(),
			MinWidth:  320,
			MinHeight: 240,
			Vibrancy:  mygo.VibrancyPopover,
			Content:   ui.View(a.dashboard),
		})
		a.preview.OnClosed(func() { a.preview = nil })
	}
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		a.quitting = true
		if a.copyTimer != nil {
			a.copyTimer.Stop()
		}
		for _, s := range a.servers {
			s.stop()
		}
		a.tray.Destroy()
	})
}

func main() {
	cfgPath := defaultConfigPath()
	if slices.Contains(os.Args, "--clean-onboarding-preview") {
		cfgPath = ""
	}
	a := &app{prefs: loadPreferences(cfgPath), servers: map[string]*server{}}
	mygo.App.SetName("GPUPulse")
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.WhenReady(a.ready)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
