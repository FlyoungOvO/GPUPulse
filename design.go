package main

import (
	"math"

	"github.com/egoist/mygo/plugins/sfsymbols"
	"github.com/egoist/mygo/ui"
)

type tone struct {
	ink   ui.Color
	led   ui.Color
	wash  ui.Color
	hover ui.Color
	rim   ui.Color
}

type palette struct {
	dark     bool
	vibrant  bool
	canvas   ui.Color
	bay      ui.Color
	bayHover ui.Color
	well     ui.Color
	pill     ui.Color
	hairline ui.Color
	rim      ui.Color
	text     ui.Color
	textSub  ui.Color
	textMute ui.Color
	accent   ui.Color
	shadow   ui.Color
	tones    [3]tone
	stale    tone
}

func pal(c *ui.Context) palette {
	dark := c.Theme().Dark
	vibrant := c.Vibrancy()
	if dark {
		return palette{
			dark:     true,
			vibrant:  vibrant,
			canvas:   ui.Hex("#121418"),
			bay:      ui.RGBA(255, 255, 255, 0.045),
			bayHover: ui.RGBA(255, 255, 255, 0.095),
			well:     ui.RGBA(255, 255, 255, 0.065),
			pill:     ui.RGBA(255, 255, 255, 0.14),
			hairline: ui.RGBA(255, 255, 255, 0.08),
			rim:      ui.RGBA(255, 255, 255, 0.10),
			text:     ui.Hex("#F3F5F8"),
			textSub:  ui.Hex("#A5AEBC"),
			textMute: ui.Hex("#6F7887"),
			accent:   ui.Hex("#0A84FF"),
			shadow:   ui.RGBA(0, 0, 0, 0.30),
			tones: [3]tone{
				free: {
					ink:   ui.Hex("#34D399"),
					led:   ui.Hex("#10B981"),
					wash:  ui.Hex("#10B981").Alpha(0.11),
					hover: ui.Hex("#10B981").Alpha(0.20),
					rim:   ui.Hex("#34D399").Alpha(0.26),
				},
				reserved: {
					ink:   ui.Hex("#FBBF24"),
					led:   ui.Hex("#F59E0B"),
					wash:  ui.Hex("#F59E0B").Alpha(0.24),
					hover: ui.Hex("#F59E0B").Alpha(0.32),
					rim:   ui.Hex("#FBBF24").Alpha(0.24),
				},
				active: {
					ink:   ui.Hex("#FDA4AF"),
					led:   ui.Hex("#F43F5E"),
					wash:  ui.Hex("#F43F5E").Alpha(0.26),
					hover: ui.Hex("#F43F5E").Alpha(0.34),
					rim:   ui.Hex("#FB7185").Alpha(0.28),
				},
			},
			stale: tone{
				ink:   ui.Hex("#7E8796"),
				led:   ui.Hex("#64748B"),
				wash:  ui.RGBA(255, 255, 255, 0.07),
				hover: ui.RGBA(255, 255, 255, 0.12),
				rim:   ui.RGBA(255, 255, 255, 0.09),
			},
		}
	}

	return palette{
		dark:     false,
		vibrant:  vibrant,
		canvas:   ui.Hex("#F6F7F9"),
		bay:      ui.RGBA(11, 13, 18, 0.04),
		bayHover: ui.RGBA(11, 13, 18, 0.075),
		well:     ui.RGBA(11, 13, 18, 0.055),
		pill:     ui.Hex("#FFFFFF"),
		hairline: ui.RGBA(11, 13, 18, 0.08),
		rim:      ui.RGBA(11, 13, 18, 0.09),
		text:     ui.Hex("#0B0D12"),
		textSub:  ui.Hex("#475161"),
		textMute: ui.Hex("#737D8E"),
		accent:   ui.Hex("#007AFF"),
		shadow:   ui.RGBA(11, 13, 18, 0.08),
		tones: [3]tone{
			free: {
				ink:   ui.Hex("#047857"),
				led:   ui.Hex("#10B981"),
				wash:  ui.Hex("#10B981").Alpha(0.095),
				hover: ui.Hex("#10B981").Alpha(0.17),
				rim:   ui.Hex("#10B981").Alpha(0.24),
			},
			reserved: {
				ink:   ui.Hex("#B45309"),
				led:   ui.Hex("#F59E0B"),
				wash:  ui.Hex("#F59E0B").Alpha(0.20),
				hover: ui.Hex("#F59E0B").Alpha(0.28),
				rim:   ui.Hex("#D97706").Alpha(0.22),
			},
			active: {
				ink:   ui.Hex("#BE123C"),
				led:   ui.Hex("#F43F5E"),
				wash:  ui.Hex("#F43F5E").Alpha(0.18),
				hover: ui.Hex("#F43F5E").Alpha(0.26),
				rim:   ui.Hex("#E11D48").Alpha(0.24),
			},
		},
		stale: tone{
			ink:   ui.Hex("#64748B"),
			led:   ui.Hex("#94A3B8"),
			wash:  ui.RGBA(11, 13, 18, 0.07),
			hover: ui.RGBA(11, 13, 18, 0.11),
			rim:   ui.RGBA(11, 13, 18, 0.09),
		},
	}
}

func setupRoot(c *ui.Context) palette {
	p := pal(c)
	if p.vibrant {
		c.Root().Background(ui.Transparent)
	} else {
		c.Root().Background(p.canvas)
	}
	return p
}

func hairline(c *ui.Context, p palette) {
	ui.Box(c).FillWidth().Height(1).Background(p.hairline)
}

func muted(c *ui.Context, p palette, s string) ui.Element {
	return ui.Text(c, s).FontSize(11.5).TextColor(p.textMute)
}

func iconBtn(c *ui.Context, p palette, symbol, label string, size float32) ui.Element {
	b := ui.ButtonBase(c).Size(size, size).Center().Radius(6).Label(label).Tooltip(label)
	fg := p.textMute
	if b.Pressed() {
		b.Background(p.well)
		fg = p.text
	} else if b.Hovered() || b.FocusVisible() {
		b.Background(p.bayHover)
		fg = p.text
	}
	b.Children(func() {
		sfsymbols.Symbol(c, symbol).Size(size * 0.52).Weight(sfsymbols.Medium).Color(fg)
	})
	return b
}

func flatAction(c *ui.Context, p palette, symbol, text, label string, active bool) ui.Element {
	if label == "" {
		label = text
	}
	bg := p.bay
	fg := p.textSub
	if active {
		bg = p.tones[free].wash
		fg = p.tones[free].ink
	}
	b := ui.ButtonBase(c).Height(24).Padding(0, 9).Radius(6).Center().Label(label)
	if b.Hovered() || b.FocusVisible() {
		if active {
			bg = p.tones[free].hover
		} else {
			bg = p.bayHover
			fg = p.text
		}
	}
	b.Background(bg)
	b.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(4.5).Children(func() {
			if symbol != "" {
				sfsymbols.Symbol(c, symbol).Size(10.5).Weight(sfsymbols.Semibold).Color(fg)
			}
			ui.Text(c, text).FontSize(11.5).FontWeight(560).TextColor(fg)
		})
	})
	return b
}

func compactSegmented(c *ui.Context, p palette, selected *int, label string, fillEqually bool, items ...string) ui.Element {
	seg := ui.SegmentedBase(c, selected, len(items))
	track := seg.Track.Padding(2).Radius(7).Background(p.well).Gap(1).Label(label)
	if fillEqually {
		track.FillWidth()
	}
	track.Children(func() {
		for i, text := range items {
			chosen := *selected == i
			item := seg.Segment(i).Height(20).Padding(0, 8).Radius(5).Center().Label(text)
			if fillEqually {
				item.Grow(1).Basis(0)
			}
			fg := p.textMute
			weight := 500
			if chosen {
				item.Background(p.pill)
				if !p.dark {
					item.Shadow(0, 0.5, 1.5, 0, p.shadow)
				}
				fg = p.text
				weight = 620
			} else if item.Hovered() {
				fg = p.textSub
			}
			item.Children(func() {
				ui.Text(c, text).FontSize(11).FontWeight(weight).TextColor(fg)
			})
		}
	})
	return track
}

func brandMark(c *ui.Context, size float32, color ui.Color) {
	ui.Box(c).Size(size, size).Draw(func(pt *ui.Painter, r ui.Rect) {
		var path ui.Path
		for _, angles := range [][2]float64{{26, 154}, {206, 334}} {
			for i := 0; i <= 18; i++ {
				theta := (angles[0] + (angles[1]-angles[0])*float64(i)/18) * math.Pi / 180
				x := r.X + r.W*(.5+.39*float32(math.Cos(theta)))
				y := r.Y + r.H*(.5-.39*float32(math.Sin(theta)))
				if i == 0 {
					path.MoveTo(x, y)
				} else {
					path.LineTo(x, y)
				}
			}
		}
		path.MoveTo(r.X+.05*r.W, r.Y+.52*r.H)
		for _, v := range [][2]float32{{.30, .52}, {.42, .34}, {.55, .70}, {.68, .48}, {.95, .48}} {
			path.LineTo(r.X+v[0]*r.W, r.Y+v[1]*r.H)
		}
		pt.StrokePath(&path, r.W*.095, color)
	})
}

func spectrumLine(c *ui.Context, p palette, v summary) {
	ui.Box(c).FillWidth().Height(3).Draw(func(pt *ui.Painter, r ui.Rect) {
		rad := r.H / 2
		pt.Fill(r, p.well, rad)
		if v.total <= 0 {
			return
		}
		type seg struct {
			count int
			color ui.Color
		}
		var segs []seg
		for i := range 3 {
			if v.counts[i] > 0 {
				segs = append(segs, seg{count: v.counts[i], color: p.tones[i].led})
			}
		}
		if len(segs) == 0 {
			return
		}
		const gap = float32(2)
		usable := max(0, r.W-gap*float32(len(segs)-1))
		x := r.X
		for i, s := range segs {
			w := usable * float32(s.count) / float32(v.total)
			if i == len(segs)-1 {
				w = max(0, r.X+r.W-x)
			}
			if w < 3 && usable >= 3 {
				w = 3
			}
			pt.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, s.color, rad)
			x += w + gap
		}
	})
}
