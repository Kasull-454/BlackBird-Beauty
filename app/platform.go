package main

import (
	"context"
	"runtime"

	"github.com/egoist/mygo"

	"github.com/Kasull-454/libchiyuki/controls"
	"github.com/Kasull-454/libchiyuki/kde"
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
var ownControls = controls.Own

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

// controlScale is the scale of the window controls the settings choose.
func (a *App) controlScale() float32 {
	if s, ok := controls.Scales[a.st.WindowButtons]; ok {
		return s
	}
	return 1
}

// bar is a window's buttons (keep above, minimize, maximize, close…), in
// the order and on the sides of the KDE settings: libchiyuki draws them.
func (a *App) bar(pal *palette, w *mygo.Window) *controls.Bar {
	b := &controls.Bar{
		Scale:   a.controlScale(),
		HeaderH: headerH,
		Colors: controls.Colors{
			Muted: pal.textMuted, Text: pal.text, Hover: pal.rowHover,
			Accent: pal.accent, Danger: pal.danger,
		},
		Labels: &controls.Italian,
	}
	if w != nil { // not a nil *mygo.Window in the interface
		b.Window = w
	}
	// The main window's application menu button ("N" in KWin's layout)
	// opens the app's menu: KDE's own where Plasma shows it, else MyGO's.
	if w != nil && w == a.win && a.menu != nil {
		b.AppMenu = a.menu
		if a.exported != nil {
			b.KDEMenu = a.exported
		}
	}
	return b
}

// watchKDE redraws the windows when the KDE settings the buttons follow
// change, as when their layout is changed in System Settings.
func (a *App) watchKDE() {
	kde.Watch(context.Background(), func(kde.Settings) {
		mygo.RunOnMain(func() {
			for _, w := range []*mygo.Window{a.win, a.setWin} {
				if w != nil {
					w.Invalidate()
				}
			}
		})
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
