package main

// BlackBird Beauty's own widgets (the grid's tiles, the sets' rows, the
// settings' groups) are libchiyuki's look, drawn in the color scheme's
// colors (palOf); the windows around them are kiriGO's.

import (
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/look"
)

type palette = look.Palette

func init() { look.IconFor = themeIcon } // the toolbar's icons from the icon theme

var (
	raised          = look.Raised
	chosen          = look.Chosen
	face            = look.Face
	button          = look.Button
	iconButton      = look.IconButton
	quietIconButton = look.QuietIconButton
)

// addButton is iconButton with a plus, for something new.
func addButton(c *ui.Context, key string, label string, pal *palette, fn func()) {
	iconButton(c, key, plusIcon, label, pal, fn)
}
