package bb

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestPalettes(t *testing.T) {
	dir := BaseDir()
	if dir == "" {
		t.Skip("BeautySolar not installed")
	}
	ps := Palettes(dir)
	if len(ps) < 5 {
		t.Fatalf("%d palettes", len(ps))
	}
	for _, p := range ps[:5] {
		t.Logf("%4d %s hue %.0f", p.Uses, p.Key(), p.Hue())
	}
	if k, ok := ParsePalette(ps[0].Key()); !ok || k.Key() != ps[0].Key() {
		t.Error("key round trip")
	}
}

// TestDraw draws a few missing apps into $BB_OUT, on dark and light.
func TestDraw(t *testing.T) {
	out := os.Getenv("BB_OUT")
	if out == "" {
		t.Skip("BB_OUT not set")
	}
	base := BaseDir()
	ps := Palettes(base)
	idx := IndexIcons()
	n := 0
	sheet := image.NewNRGBA(image.Rect(0, 0, 8*136, 4*136))
	for _, a := range ListApps(idx, nil) {
		if n >= 16 || a.Source == "" || idx.HasIcon(IconName(a), Base) || a.Icon[0] == '/' {
			continue
		}
		img, err := Load(a.Source, 512)
		if err != nil {
			continue
		}
		col := img
		if a.ColorSource != "" {
			if c, err := Load(a.ColorSource, 256); err == nil {
				col = c
			}
		}
		p := Extract(img, a.Symbolic, MethodAuto)
		ic := Icon{Mask: p.Mask, Palette: Nearest(ps, TintOf(col, a.Slug).Hue), Shape: AutoShape(p.Mask), Scale: 1}
		r := ic.Render(128)
		for l, bg := range []color.NRGBA{{0x24, 0x20, 0x2c, 255}, {0xee, 0xec, 0xf2, 255}} {
			x, y := (n%4)*2*136+l*136, (n/4)*136
			draw.Draw(sheet, image.Rect(x, y, x+136, y+136), &image.Uniform{bg}, image.Point{}, draw.Src)
			draw.Draw(sheet, image.Rect(x+4, y+4, x+132, y+132), r, image.Point{}, draw.Over)
		}
		data, err := ic.SVG(a.Name)
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(out, IconName(a)+".svg"), data, 0o644)
		t.Logf("%s: %s, %s, shape %d", a.Slug, p.Method, ic.Palette.Key(), ic.Shape)
		n++
	}
	f, _ := os.Create(filepath.Join(out, "sheet.png"))
	png.Encode(f, sheet)
	f.Close()
}

// TestAppIcon draws Beauty BlackBird's own icon into $ICON_OUT: a
// blackbird, in BeautySolar's style.
func TestAppIcon(t *testing.T) {
	out := os.Getenv("ICON_OUT")
	if out == "" {
		t.Skip("ICON_OUT not set")
	}
	img, err := Load(filepath.Join(out, "bird.svg"), 512)
	if err != nil {
		t.Fatal(err)
	}
	m := alphaMask(img, 0.5)
	p, _ := ParsePalette("#DC18FC-#8E1EFF")
	ic := Icon{Mask: m, Palette: p, Shape: ShapeCircle, Scale: 1}
	f, _ := os.Create(filepath.Join(out, "icon.png"))
	png.Encode(f, ic.Render(512))
	f.Close()
	data, _ := ic.SVG("Beauty BlackBird")
	os.WriteFile(filepath.Join(out, "icon.svg"), data, 0o644)
}
