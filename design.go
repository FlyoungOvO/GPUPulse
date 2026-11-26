package main

import (
	"math"
	"os"
	"sync"

	"github.com/egoist/mygo/plugins/sfsymbols"
	"github.com/egoist/mygo/ui"
)

const roundedFontFamily = "GPUPulseRounded"

var (
	roundedOnce sync.Once
	roundedFont string
)

func ensureFonts() string {
	roundedOnce.Do(func() {
		for _, p := range []string{
			"/System/Library/Fonts/SFNSRounded.ttf",
			"/System/Library/Fonts/SFCompactRounded.ttf",
		} {
			if data, err := os.ReadFile(p); err == nil {
				if ui.RegisterFont(data, roundedFontFamily) == nil {
					roundedFont = roundedFontFamily
					return
				}
			}
		}
	})
	return roundedFont
}

func roundedNum(el ui.Element) ui.Element {
	if f := ensureFonts(); f != "" {
		el.Font(f)
	}
	return el.FontFeatures("tnum")
}

type palette struct {
	dark    bool
	vibrant bool

	// Luminous modern surfaces
	canvas    ui.Color
	auraLeft  ui.Color
	auraRight ui.Color
	card      ui.Color
	cardRim   ui.Color
	cardShad  ui.Color
	tileHover ui.Color
	ringTrack ui.Color
	well      ui.Color
	pill      ui.Color
	hairline  ui.Color

	// Crisp modern ink
	ink     ui.Color
	inkSub  ui.Color
	inkMute ui.Color

	// Modern jewel-like Oklab gradient accents
	// Free: fresh emerald-mint to aqua-teal
	freeA    ui.Color
	freeB    ui.Color
	freeInk  ui.Color
	freeGlow ui.Color
	freeSoft ui.Color

	// Occupied (VRAM held): cool Apple iris-indigo to periwinkle
	memA    ui.Color
	memB    ui.Color
	memInk  ui.Color
	memSoft ui.Color

	// Active compute: vibrant Apple Fitness coral to warm tangerine
	actA    ui.Color
	actB    ui.Color
	actInk  ui.Color
	actSoft ui.Color

	// Stale / offline
	staleBar ui.Color
	staleInk ui.Color

	accent ui.Color
}

func pal(c *ui.Context) palette {
	dark := c.Theme().Dark
	vibrant := c.Vibrancy()
	if dark {
		card := ui.RGBA(255, 255, 255, 0.055)
		if !vibrant {
			card = ui.Hex("#1A1D26")
		}
		return palette{
			dark:      true,
			vibrant:   vibrant,
			canvas:    ui.Hex("#10121A"),
			auraLeft:  ui.Hex("#10B981").Alpha(0.14),
			auraRight: ui.Hex("#6366F1").Alpha(0.14),
			card:      card,
			cardRim:   ui.RGBA(255, 255, 255, 0.095),
			cardShad:  ui.RGBA(0, 0, 0, 0.28),
			tileHover: ui.RGBA(255, 255, 255, 0.075),
			ringTrack: ui.RGBA(255, 255, 255, 0.11),
			well:      ui.RGBA(255, 255, 255, 0.08),
			pill:      ui.RGBA(255, 255, 255, 0.16),
			hairline:  ui.RGBA(255, 255, 255, 0.08),

			ink:     ui.Hex("#F6F7FB"),
			inkSub:  ui.Hex("#AEB6C7"),
			inkMute: ui.Hex("#788296"),

			freeA:    ui.Hex("#34D399"),
			freeB:    ui.Hex("#14B8A6"),
			freeInk:  ui.Hex("#34D399"),
			freeGlow: ui.Hex("#10B981").Alpha(0.26),
			freeSoft: ui.Hex("#10B981").Alpha(0.15),

			memA:    ui.Hex("#818CF8"),
			memB:    ui.Hex("#60A5FA"),
			memInk:  ui.Hex("#A5B4FC"),
			memSoft: ui.Hex("#6366F1").Alpha(0.16),

			actA:    ui.Hex("#FB7185"),
			actB:    ui.Hex("#FB923C"),
			actInk:  ui.Hex("#FDA4AF"),
			actSoft: ui.Hex("#F43F5E").Alpha(0.16),

			staleBar: ui.Hex("#64748B"),
			staleInk: ui.Hex("#8B95A8"),
			accent:   ui.Hex("#38BDF8"),
		}
	}

	card := ui.Hex("#FFFFFF")
	if vibrant {
		card = ui.RGBA(255, 255, 255, 0.76)
	}
	return palette{
		dark:      false,
		vibrant:   vibrant,
		canvas:    ui.Hex("#F4F6FA"),
		auraLeft:  ui.Hex("#34D399").Alpha(0.13),
		auraRight: ui.Hex("#818CF8").Alpha(0.11),
		card:      card,
		cardRim:   ui.RGBA(255, 255, 255, 0.85),
		cardShad:  ui.RGBA(15, 23, 42, 0.055),
		tileHover: ui.RGBA(15, 23, 42, 0.045),
		ringTrack: ui.RGBA(15, 23, 42, 0.085),
		well:      ui.RGBA(15, 23, 42, 0.055),
		pill:      ui.Hex("#FFFFFF"),
		hairline:  ui.RGBA(15, 23, 42, 0.07),

		ink:     ui.Hex("#111827"),
		inkSub:  ui.Hex("#4B5563"),
		inkMute: ui.Hex("#818A9A"),

		freeA:    ui.Hex("#34D399"),
		freeB:    ui.Hex("#0D9488"),
		freeInk:  ui.Hex("#059669"),
		freeGlow: ui.Hex("#10B981").Alpha(0.24),
		freeSoft: ui.Hex("#10B981").Alpha(0.11),

		memA:    ui.Hex("#6366F1"),
		memB:    ui.Hex("#3B82F6"),
		memInk:  ui.Hex("#4F46E5"),
		memSoft: ui.Hex("#6366F1").Alpha(0.10),

		actA:    ui.Hex("#F43F5E"),
		actB:    ui.Hex("#F97316"),
		actInk:  ui.Hex("#E11D48"),
		actSoft: ui.Hex("#F43F5E").Alpha(0.10),

		staleBar: ui.Hex("#94A3B8"),
		staleInk: ui.Hex("#64748B"),
		accent:   ui.Hex("#007AFF"),
	}
}

func setupRoot(c *ui.Context) palette {
	ensureFonts()
	p := pal(c)
	if p.vibrant {
		c.Root().Background(ui.Transparent)
	} else {
		c.Root().Background(p.canvas)
	}
	return p
}

// paintAmbientAura adds a soft, modern Apple-Weather-style luminous mesh glow across the top.
func paintAmbientAura(pt *ui.Painter, r ui.Rect, leftCol, rightCol ui.Color) {
	pt.FillRadialGradient(r, ui.RadialGradient{
		Center: ui.Point{X: 0.16, Y: 0.0},
		Radius: r.W * 0.68,
		Oklab:  true,
		Stops:  []ui.GradientStop{{Color: leftCol, At: 0}, {Color: leftCol.Alpha(0), At: 1}},
	}, 0)
	pt.FillRadialGradient(r, ui.RadialGradient{
		Center: ui.Point{X: 0.86, Y: 0.05},
		Radius: r.W * 0.62,
		Oklab:  true,
		Stops:  []ui.GradientStop{{Color: rightCol, At: 0}, {Color: rightCol.Alpha(0), At: 1}},
	}, 0)
}

func glassCard(c *ui.Context, p palette) ui.Element {
	el := ui.Column(c).Radius(16).Background(p.card)
	if p.dark {
		el.Border(1, p.cardRim)
	} else {
		el.Border(1, ui.RGBA(15, 23, 42, 0.055)).Shadow(0, 2, 10, 0, p.cardShad)
	}
	return el
}

func hairline(c *ui.Context, p palette) {
	ui.Box(c).FillWidth().Height(1).Background(p.hairline)
}

func muted(c *ui.Context, p palette, s string) ui.Element {
	return ui.Text(c, s).FontSize(11.5).TextColor(p.inkMute)
}

func circleIconBtn(c *ui.Context, p palette, symbol, label string, size float32) ui.Element {
	b := ui.ButtonBase(c).Size(size, size).Center().Radius(size / 2).Label(label).Tooltip(label)
	fg := p.inkSub
	if b.Pressed() {
		b.Background(p.well)
		fg = p.ink
	} else if b.Hovered() || b.FocusVisible() {
		b.Background(p.tileHover)
		fg = p.ink
	}
	b.Children(func() {
		sfsymbols.Symbol(c, symbol).Size(size * 0.48).Weight(sfsymbols.Medium).Color(fg)
	})
	return b
}

func pillAction(c *ui.Context, p palette, symbol, text, label string, active bool) ui.Element {
	if label == "" {
		label = text
	}
	bg := p.well
	fg := p.inkSub
	if active {
		bg = p.freeSoft
		fg = p.freeInk
	}
	b := ui.ButtonBase(c).Height(26).Padding(0, 10).Radius(13).Center().Label(label)
	if b.Hovered() || b.FocusVisible() {
		if active {
			bg = p.freeGlow
		} else {
			bg = p.tileHover
			fg = p.ink
		}
	}
	b.Background(bg)
	b.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(4.5).Children(func() {
			if symbol != "" {
				sfsymbols.Symbol(c, symbol).Size(10.5).Weight(sfsymbols.Semibold).Color(fg)
			}
			ui.Text(c, text).FontSize(11.5).FontWeight(580).TextColor(fg)
		})
	})
	return b
}

func pillSegmented(c *ui.Context, p palette, selected *int, label string, fillEqually bool, items ...string) ui.Element {
	seg := ui.SegmentedBase(c, selected, len(items))
	track := seg.Track.Padding(2.5).Radius(12).Background(p.well).Gap(2).Label(label)
	if fillEqually {
		track.FillWidth()
	}
	track.Children(func() {
		for i, text := range items {
			chosen := *selected == i
			item := seg.Segment(i).Height(21).Padding(0, 10).Radius(9.5).Center().Label(text)
			if fillEqually {
				item.Grow(1).Basis(0)
			}
			fg := p.inkMute
			weight := 520
			if chosen {
				item.Background(p.pill)
				if !p.dark {
					item.Shadow(0, 1, 3, 0, p.cardShad)
				}
				fg = p.ink
				weight = 620
			} else if item.Hovered() {
				fg = p.inkSub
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

// strokeArc draws a smooth anti-aliased circular arc with rounded caps (Apple Watch Ring feel).
func strokeArc(pt *ui.Painter, cx, cy, radius, startRad, sweepRad, strokeW float32, fromCol, toCol ui.Color) {
	if sweepRad <= 0.01 {
		return
	}
	steps := max(12, int(sweepRad/(math.Pi/24)))
	var path ui.Path
	for i := 0; i <= steps; i++ {
		a := float64(startRad) + float64(sweepRad)*float64(i)/float64(steps)
		x := cx + radius*float32(math.Cos(a))
		y := cy + radius*float32(math.Sin(a))
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	pt.StrokePathGradient(path.Cap(ui.RoundCap), strokeW, ui.LinearGradient{
		From:  fromCol,
		To:    toCol,
		Angle: 135,
		Oklab: true,
	})
}

// heroRing draws a delicate, jewel-like Apple Fitness-inspired fleet availability ring.
func heroRing(c *ui.Context, p palette, v summary) {
	pct := "—"
	var frac float32
	if v.total > 0 {
		frac = float32(v.counts[free]) / float32(v.total)
		pct = percentage(v.counts[free], v.total)
	}
	ui.Box(c).Size(44, 44).Center().Draw(func(pt *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		rad := r.W/2 - 3.5
		pt.Stroke(ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}, p.ringTrack, rad, 4.2)
		if v.total > 0 && frac > 0.005 {
			strokeArc(pt, cx, cy, rad, -math.Pi/2, 2*math.Pi*min(0.995, frac), 4.2, p.freeA, p.freeB)
		}
	}).Children(func() {
		roundedNum(ui.Text(c, pct).FontSize(11).FontWeight(700).TextColor(p.ink))
	})
}
