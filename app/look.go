package main

// The palette and the wash are SiC-tty's, which follow kero (MIT):
// https://github.com/egoist/kero. Beauty BlackBird has one theme, SiC-tty's
// "dusk": a pink near Chiyuki's accent.

import (
	"math"
	"runtime"
	"sync"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
)

type palette struct {
	dark bool

	text, textMuted, textFaint    ui.Color
	rowHover, rowSelected         ui.Color
	card, cardShadow, cardShadow2 ui.Color
	floatShadow                   ui.Color
	control, controlHover         ui.Color
	controlShadow                 bool
	divider, chip                 ui.Color
	attention, danger, accent, ok ui.Color
	overlay, popover              ui.Color
}

// look is the window's colors in one appearance.
type look struct {
	pal        *palette
	base, glow ui.LinearGradient
}

const (
	themeHue  = 315
	themeTint = 1
	accentHue = 315
)

var washLight = []string{"#e7e4f2", "#f2e8f2", "#f7ede9", "#f6eee4"}

// looks are the two appearances with the accent they were built with:
// Plasma's where it has one, else Chiyuki's pink. They are built again when
// Plasma's accent changes.
var looks struct {
	sync.Mutex
	accent    kde.RGB
	hasAccent bool
	built     bool
	l         [2]*look
}

func lookFor(c *ui.Context) *look {
	s := kde.Current()
	has := s.Plasma && s.HasAccent
	looks.Lock()
	defer looks.Unlock()
	if !looks.built || has != looks.hasAccent || (has && s.Accent != looks.accent) {
		var acc *ui.Color
		if has {
			a := ui.RGB(s.Accent.R, s.Accent.G, s.Accent.B)
			acc = &a
		}
		looks.l = [2]*look{buildLook(false, acc), buildLook(true, acc)}
		looks.accent, looks.hasAccent, looks.built = s.Accent, has, true
	}
	if c.Theme().Dark {
		return looks.l[1]
	}
	return looks.l[0]
}

func paletteFor(c *ui.Context) *palette { return lookFor(c).pal }

// buildLook builds an appearance; plasma is Plasma's accent, nil for
// Chiyuki's pink.
func buildLook(dark bool, plasma *ui.Color) *look {
	tint := func(l, c float32) ui.Color { return ui.Oklch(l, c*themeTint, themeHue) }
	white := ui.Hex("#ffffff")
	var p palette
	var bg, fg, accent ui.Color
	if dark {
		bg, fg = tint(0.255, 0.02), tint(0.92, 0.015)
		accent = ui.Oklch(0.75, 0.12, accentHue)
		p = palette{
			dark:        true,
			rowHover:    ui.RGBA(255, 255, 255, 0.05),
			rowSelected: ui.RGBA(255, 255, 255, 0.10),
			cardShadow:  ui.RGBA(0, 0, 0, 0.35), cardShadow2: ui.RGBA(0, 0, 0, 0.2),
			floatShadow: ui.RGBA(0, 0, 0, 0.45),
			control:     ui.Hex("#404047"), controlHover: ui.Hex("#4a4a52"),
			divider: ui.RGBA(255, 255, 255, 0.07), chip: ui.RGBA(255, 255, 255, 0.07),
			attention: ui.Hex("#f0a33a"), danger: ui.Hex("#ff6961"), ok: ui.Hex("#6fd27c"),
			overlay: ui.RGBA(0, 0, 0, 0.35),
		}
		p.popover = bg.Mix(white, 0.04)
	} else {
		bg, fg = tint(0.978, 0.012), tint(0.28, 0.03)
		accent = ui.Oklch(0.56, 0.115, accentHue)
		p = palette{
			rowHover:   ui.RGBA(0, 0, 0, 0.04),
			cardShadow: ui.RGBA(0, 0, 0, 0.07), cardShadow2: ui.RGBA(0, 0, 0, 0.035),
			floatShadow: ui.RGBA(20, 20, 40, 0.14),
			control:     ui.Hex("#ffffff"), controlHover: ui.Hex("#f7f7f9"), controlShadow: true,
			divider: ui.RGBA(0, 0, 0, 0.06), chip: ui.RGBA(0, 0, 0, 0.045),
			attention: ui.Hex("#c27b0f"), danger: ui.Hex("#d93a35"), ok: ui.Hex("#3a8f47"),
			overlay: ui.RGBA(10, 10, 30, 0.12),
		}
		p.rowSelected = bg.Mix(white, 0.5)
		p.popover = bg.Mix(white, 0.6)
	}
	p.card = bg
	p.text, p.textMuted, p.textFaint = fg, fg.Mix(bg, 0.38), fg.Mix(bg, 0.56)
	if plasma != nil {
		// Plasma's hue and chroma at Chiyuki's lightness, so that the text
		// on the accent reads the same whatever the accent's lightness.
		_, ch, h := oklch(*plasma)
		l := float32(0.56)
		if dark {
			l = 0.75
		}
		accent = ui.Oklch(l, min(ch, 0.16), h)
	}
	p.accent = accent
	l := &look{pal: &p}
	if dark {
		l.base = ui.LinearGradient{Angle: 180, Oklab: true, Stops: darkWash(washLight)}
		l.glow = glowOf(accent.Alpha(0.2))
	} else {
		l.base = ui.LinearGradient{Angle: 180, Oklab: true, Stops: lightWash(washLight)}
		l.glow = glowOf(ui.RGBA(245, 219, 229, 0.62))
		if plasma != nil {
			l.glow = glowOf(accent.Mix(white, 0.82).Alpha(0.62))
		}
	}
	return l
}

func lightWash(hexes []string) []ui.GradientStop {
	stops := make([]ui.GradientStop, len(hexes))
	for i, h := range hexes {
		stops[i] = ui.GradientStop{Color: ui.Hex(h), At: float32(i) / float32(len(hexes)-1)}
	}
	return stops
}

// darkWash darkens a light wash into a dark one of the same hues.
func darkWash(hexes []string) []ui.GradientStop {
	stops := make([]ui.GradientStop, 3)
	for i := range stops {
		src := hexes[i*(len(hexes)-1)/2]
		_, chroma, hue := oklch(ui.Hex(src))
		chroma = min(chroma*2.2, 0.045)
		l := 0.145 + float32(i)*0.008
		stops[i] = ui.GradientStop{Color: ui.Oklch(l, chroma, hue), At: float32(i) / 2}
	}
	return stops
}

// oklch returns a color's lightness, chroma and hue, as CSS's oklch().
func oklch(c ui.Color) (l, ch, h float32) {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	r, g, b := lin(c.R), lin(c.G), lin(c.B)
	lc := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	mc := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	sc := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	L := 0.2104542553*lc + 0.7936177850*mc - 0.0040720468*sc
	A := 1.9779984951*lc - 2.4285922050*mc + 0.4505937099*sc
	B := 0.0259040371*lc + 0.7827717662*mc - 0.8086757660*sc
	hue := math.Mod(math.Atan2(B, A)*180/math.Pi+360, 360)
	return float32(L), float32(math.Hypot(A, B)), float32(hue)
}

func uiFontFamily() string {
	if runtime.GOOS == "windows" {
		return "Segoe UI, sans-serif"
	}
	return ""
}

// themed is the theme of SiC-tty's look: its palette and accent, one
// radius for the controls, and the desktop's interface font.
func themed(c *ui.Context, pal *palette) *ui.Theme {
	t := *c.Theme()
	t.Background = pal.popover
	t.Text = pal.text
	t.TextMuted = pal.textMuted
	t.Accent = pal.accent
	t.AccentText = ui.Hex("#ffffff")
	t.Danger = pal.danger
	t.Warning = pal.attention
	t.Success = pal.ok
	t.Inverse = pal.text
	t.InverseText = pal.card
	t.Selection = pal.accent.Alpha(0.25)
	t.Focus = pal.accent.Alpha(0.55)
	t.Border = pal.divider
	t.Surface = pal.control
	t.SurfaceHover = pal.controlHover
	t.SurfacePressed = pal.controlHover.Mix(pal.text, 0.06)
	t.Radius = 8
	t.FontSize = 13.5
	t.Font = uiFontFamily()
	return &t
}

func glowOf(c ui.Color) ui.LinearGradient {
	return ui.LinearGradient{Angle: 225, Oklab: true, Stops: []ui.GradientStop{{Color: c, At: 0}, {Color: c.Alpha(0), At: 0.5}}}
}
