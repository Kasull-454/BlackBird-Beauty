package main

// The look, the surfaces and the windows are libchiyuki's, shared with
// SiC-tty and Moissanite Tuner: packages look and frame.

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/frame"
	"github.com/Kasull-454/libchiyuki/look"
)

type palette = look.Palette

// windowStyle is the frame of Beauty BlackBird's windows.
var windowStyle = frame.Style{Class: "sicblackbirdbeauty", Radius: cardRadius, BarMid: barMid}

func init() { look.IconFor = themeIcon } // the toolbar's icons from the icon theme

var (
	lookFor    = look.For
	paletteFor = look.PaletteFor
	themed     = look.Theme
	oklch      = look.Oklch

	raised   = look.Raised
	paned    = look.Paned
	chosen   = look.Chosen
	floating = look.Floating
	face     = look.Face

	fieldFace       = look.FieldFace
	focusEdge       = look.FocusEdge
	button          = look.Button
	defaultButton   = look.DefaultButton
	dangerButton    = look.DangerButton
	toggle          = look.Toggle
	iconButton      = look.IconButton
	plainIconButton = look.PlainIconButton
	quietIconButton = look.QuietIconButton

	ownControls   = frame.OwnControls
	roundsWindows = frame.Rounds
	trackSquare   = frame.TrackSquare
)

// newWindow makes a window of the app: a rounded card, with its buttons.
func newWindow(o mygo.WindowOptions) *mygo.Window { return frame.New(o, windowStyle) }

// addButton is iconButton with a plus, for something new.
func addButton(c *ui.Context, key string, label string, pal *palette, fn func()) {
	iconButton(c, key, plusIcon, label, pal, fn)
}

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
