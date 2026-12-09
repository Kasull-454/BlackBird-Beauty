package main

import (
	"math"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	barMid     = 30
	topBar     = 2 * barMid
	cardGap    = 8
	headerH    = 2 * (barMid - cardGap)
	cardRadius = 14
	headerLead = 14
)

// ownControls tells that the window draws its controls itself, as SiC-tty:
// on Windows and Linux the header holds minimize, maximize and close.
var ownControls = runtime.GOOS != "darwin"

// framed sets a window's frame as SiC-tty does: frameless on Linux, where
// the view draws the window's rounded shape.
func framed(o mygo.WindowOptions) mygo.WindowOptions {
	o.Vibrancy = mygo.VibrancySidebar
	if runtime.GOOS == "linux" {
		o.Frameless = true
		o.AutoHideMenuBar = true
		return o
	}
	if ownControls {
		o.TitleBarStyle = mygo.TitleBarHidden
		o.HideWindowButtons = true
		o.AutoHideMenuBar = true
		return o
	}
	o.TitleBarStyle = mygo.TitleBarHiddenInset
	o.TitleBarHeight = topBar
	o.TrafficLightPosition = &mygo.Point{X: 18, Y: barMid - 7}
	return o
}

// Window control sizes, at 100%: each button and its icon, the gap
// between buttons and the corner radius.
const (
	controlW, controlH = 28, 26
	controlIcon        = 16
	controlGap         = 2
	controlRadius      = 6
)

// headerEnd is the padding at the right of a header that ends with the
// window controls: the space above the buttons, so that close sits as far
// from the card's right edge as from its top, at every scale.
func headerEnd(scale float32) float32 {
	if !ownControls {
		return 10
	}
	return max(0, float32(headerH)-controlHeight(scale)) / 2
}

// controlHeight is the buttons' height at scale: their size rounded to a
// whole pixel of the header's parity, so that the space above them, and at
// their right, is a whole pixel too, the same on both sides at every scale.
func controlHeight(scale float32) float32 {
	h := int(math.Round(float64(controlH * scale)))
	if (headerH-h)%2 != 0 {
		h++
	}
	return float32(h)
}

// controlScales are the sizes the settings offer for the window controls.
var controlScales = map[string]float32{"s": 0.8, "m": 1, "l": 1.25, "xl": 1.5}

// controlScale is the scale of the window controls the settings choose.
func (a *App) controlScale() float32 {
	if s, ok := controlScales[a.st.WindowButtons]; ok {
		return s
	}
	return 1
}

// windowControls are a window's keep-above, minimize, maximize and close
// buttons, at the right of a header, at scale times their size.
func windowControls(c *ui.Context, pal *palette, w *mygo.Window, scale float32) {
	if !ownControls || w == nil {
		return
	}
	px := func(v float32) float32 { return float32(math.Round(float64(v * scale))) }
	control := func(key, label string, svg *ui.SVG) ui.Element {
		b := ui.ButtonBase(c.Key(key)).Size(px(controlW), controlHeight(scale)).Radius(px(controlRadius)).Center().
			TextColor(pal.textMuted).Label(label).Cursor(ui.CursorPointer)
		if b.Pressed() {
			b.Background(pal.rowHover.Alpha(0.12))
		} else if b.Hovered() {
			b.Background(pal.rowHover).TextColor(pal.text)
		}
		b.Children(func() { ui.Icon(c, svg).Size(px(controlIcon), px(controlIcon)) })
		return b
	}
	ui.Row(c.Key("window-controls")).Gap(px(controlGap)).AlignItems(ui.Center).Shrink(0).Margin(0, 0, 0, 6).Children(func() {
		above := w.IsAlwaysOnTop()
		label := "Tieni sopra le altre finestre"
		if above {
			label = "Non tenere sopra"
		}
		k := control("keep-above", label, keepAboveIcon).Tooltip(label)
		if above {
			k.TextColor(pal.accent)
		}
		if k.Clicked() {
			// Where GTK cannot keep the window above, KWin does it, and the
			// window's setting only records it, for the button to show.
			toggleKeepAbove()
			w.SetAlwaysOnTop(!above)
		}

		if b := control("minimize", "Riduci a icona", minimizeIcon).Tooltip("Riduci a icona"); b.Clicked() {
			w.Minimize()
		}

		maximized := w.IsMaximized()
		label, svg := "Massimizza", maximizeIcon
		if maximized {
			label, svg = "Ripristina", restoreIcon
		}
		if m := control("maximize", label, svg).MaximizeButton(); m.Clicked() {
			if maximized {
				w.Unmaximize()
			} else {
				w.Maximize()
			}
		}

		b := ui.ButtonBase(c.Key("close-window")).Size(px(controlW), controlHeight(scale)).Radius(px(controlRadius)).Center().
			TextColor(pal.textMuted).Label("Chiudi").Tooltip("Chiudi")
		if b.Hovered() || b.Pressed() {
			b.Background(pal.danger).TextColor(ui.RGB(255, 255, 255))
		}
		b.Children(func() { ui.Icon(c, closeIcon).Size(px(controlIcon), px(controlIcon)) })
		if b.Clicked() {
			w.Close()
		}
	})
}

// trackSquare keeps *square set while a window is maximized or in full
// screen, when the view draws it with square corners.
func trackSquare(w *mygo.Window, square *bool) {
	set := func(v bool) func() {
		return func() {
			*square = v
			w.Invalidate()
		}
	}
	w.OnMaximize(set(true))
	w.OnEnterFullScreen(set(true))
	w.OnUnmaximize(func() { *square = w.IsFullScreen(); w.Invalidate() })
	w.OnLeaveFullScreen(func() { *square = w.IsMaximized(); w.Invalidate() })
}

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
