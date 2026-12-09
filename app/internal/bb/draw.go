package bb

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html"
	"image"
	"image/png"
	"math"
	"strings"
)

// The icon, as BeautySolar draws its apps': duotone. Behind, a shape at
// 40% opacity; on it, the symbol, filled; both with one linear gradient,
// from the top right to the bottom left. All in a 1024 square, which the
// SVG shows at 128.

// Shape is the shape behind the symbol.
type Shape int

const (
	ShapeCircle Shape = iota
	ShapeRound        // a rounded square
	ShapeNone
)

// The geometry, in the 1024 square: BeautySolar's icons fill 6..122 of
// 128.
const (
	box0, box1 = 48.0, 976.0
	boxSide    = box1 - box0
	boxRadius  = 204.0
	backAlpha  = 0.4
)

// The gradient's line.
var gradFrom, gradTo = [2]float64{900, 72}, [2]float64{92, 940}

// Icon is an icon to draw: a symbol, or a picture in its colors.
type Icon struct {
	Mask    *Mask        // the symbol
	Color   *image.NRGBA // or the icon in its colors, as a brand's
	Palette Palette
	Shape   Shape
	Scale   float64 // 1, the size BeautySolar's symbols have
}

// side is the symbol's longer side: the whole box alone, less on a shape.
func (ic Icon) side() float64 {
	s := 0.7 * boxSide
	switch {
	case ic.Color != nil:
		s = 0.9 * boxSide
	case ic.Shape == ShapeNone:
		s = boxSide
	}
	if ic.Scale > 0 {
		s *= ic.Scale
	}
	return s
}

func (ic Icon) placement() Placement {
	if ic.Color != nil {
		vis := alphaMask(ic.Color, 0.05)
		return PlaceSide(vis, ic.side())
	}
	return PlaceSide(ic.Mask, ic.side())
}

// AutoShape is the shape that fits a symbol: a circle for a round one,
// whose box's corners are empty, a rounded square for the others.
func AutoShape(m *Mask) Shape {
	x0, y0, x1, y1, ok := m.Bounds()
	if !ok {
		return ShapeCircle
	}
	w, h := x1-x0, y1-y0
	cw, ch := max(1, w*18/100), max(1, h*18/100)
	in, all := 0, 0
	for _, c := range [][2]int{{x0, y0}, {x1 - cw, y0}, {x0, y1 - ch}, {x1 - cw, y1 - ch}} {
		for y := c[1]; y < c[1]+ch; y++ {
			for x := c[0]; x < c[0]+cw; x++ {
				all++
				if m.B[y*m.W+x] {
					in++
				}
			}
		}
	}
	if float64(in) < 0.25*float64(all) {
		return ShapeCircle
	}
	return ShapeRound
}

func shapeSVG(s Shape) string {
	switch s {
	case ShapeCircle:
		return fmt.Sprintf(`<circle cx="512" cy="512" r="%g" fill="url(#g)" opacity="%g"/>`, boxSide/2, backAlpha)
	case ShapeRound:
		return fmt.Sprintf(`<rect x="%g" y="%g" width="%g" height="%g" rx="%g" fill="url(#g)" opacity="%g"/>`,
			box0, box0, boxSide, boxSide, boxRadius, backAlpha)
	}
	return ""
}

// SVG writes the icon.
func (ic Icon) SVG(title string) ([]byte, error) {
	var stops strings.Builder
	for _, s := range ic.Palette.Stops {
		fmt.Fprintf(&stops, "\n      <stop offset=\"%g\" stop-color=\"%s\"/>", s.At, s.Hex())
	}
	pl := ic.placement()
	var body string
	switch {
	case ic.Color != nil:
		vis := alphaMask(ic.Color, 0.05)
		x0, y0, x1, y1, ok := vis.Bounds()
		if !ok {
			return nil, fmt.Errorf("immagine vuota")
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, ic.Color.SubImage(image.Rect(x0, y0, x1, y1))); err != nil {
			return nil, err
		}
		x, y := pl.Map(float64(x0)-0.5, float64(y0)-0.5)
		body = fmt.Sprintf(`<image x="%.1f" y="%.1f" width="%.1f" height="%.1f" preserveAspectRatio="none" href="data:image/png;base64,%s"/>`,
			x, y, float64(x1-x0)*pl.S, float64(y1-y0)*pl.S, base64.StdEncoding.EncodeToString(buf.Bytes()))
	case ic.Mask != nil:
		body = shapeSVG(ic.Shape) + "\n  " + `<path fill-rule="evenodd" fill="url(#g)" d="` + PathData(ic.Mask, pl) + `"/>`
	default:
		return nil, fmt.Errorf("niente da disegnare")
	}
	return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="128" height="128" viewBox="0 0 1024 1024" fill="none">
  <title>%s</title>
  <defs>
    <linearGradient id="g" gradientUnits="userSpaceOnUse" x1="%g" y1="%g" x2="%g" y2="%g">%s
    </linearGradient>
  </defs>
  %s
</svg>
`, html.EscapeString(title), gradFrom[0], gradFrom[1], gradTo[0], gradTo[1], stops.String(), body)), nil
}

// gradT is where a point of the 1024 square lies on the gradient.
func gradT(x, y float64) float64 {
	dx, dy := gradTo[0]-gradFrom[0], gradTo[1]-gradFrom[1]
	return ((x-gradFrom[0])*dx + (y-gradFrom[1])*dy) / (dx*dx + dy*dy)
}

func cover(d float64) float64 { return math.Max(0, math.Min(1, 0.5-d)) }

// shapeDist is the signed distance from a point of the 1024 square to the
// shape's edge, in points.
func shapeDist(s Shape, x, y float64) float64 {
	px, py := x-512, y-512
	switch s {
	case ShapeCircle:
		return math.Hypot(px, py) - boxSide/2
	case ShapeRound:
		half := boxSide / 2
		qx, qy := math.Abs(px)-(half-boxRadius), math.Abs(py)-(half-boxRadius)
		return math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - boxRadius
	}
	return 1e9
}

// Render draws the icon at size pixels, on transparency, as the SVG.
func (ic Icon) Render(size int) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, size, size))
	k := float64(size) / 1024
	pl := ic.placement()
	inv := 1 / pl.S
	src := func(X, Y float64) (float64, float64) {
		return pl.CX + (X/k-512)*inv, pl.CY + (Y/k-512)*inv
	}
	var field *Field
	if ic.Mask != nil && ic.Color == nil {
		field = ic.Mask.Field().Blur(0.7)
	}
	offs := [3]float64{-1.0 / 3, 0, 1.0 / 3}
	for Y := 0; Y < size; Y++ {
		for X := 0; X < size; X++ {
			cx, cy := float64(X)+0.5, float64(Y)+0.5
			var p rgba
			gr, gg, gb := ic.Palette.At(gradT(cx/k, cy/k))
			switch {
			case ic.Color != nil:
				u, v := src(cx, cy)
				c := bilinear(ic.Color, u, v)
				if c.a > 0 {
					over(&p, c.r/c.a, c.g/c.a, c.b/c.a, c.a)
				}
			case field != nil:
				if ic.Shape != ShapeNone {
					if a := cover(shapeDist(ic.Shape, cx/k, cy/k) * k); a > 0 {
						over(&p, gr, gg, gb, a*backAlpha)
					}
				}
				n := 0
				for _, dy := range offs {
					for _, dx := range offs {
						u, v := src(cx+dx, cy+dy)
						if field.At(u, v) > 0.5 {
							n++
						}
					}
				}
				if n > 0 {
					over(&p, gr, gg, gb, float64(n)/9)
				}
			}
			if p.a > 0 {
				o := (Y*size + X) * 4
				out.Pix[o] = uint8(math.Round(math.Min(1, p.r/p.a) * 255))
				out.Pix[o+1] = uint8(math.Round(math.Min(1, p.g/p.a) * 255))
				out.Pix[o+2] = uint8(math.Round(math.Min(1, p.b/p.a) * 255))
				out.Pix[o+3] = uint8(math.Round(math.Min(1, p.a) * 255))
			}
		}
	}
	return out
}

type rgba struct{ r, g, b, a float64 } // premultiplied

func over(dst *rgba, r, g, b, a float64) {
	dst.r = r*a + dst.r*(1-a)
	dst.g = g*a + dst.g*(1-a)
	dst.b = b*a + dst.b*(1-a)
	dst.a = a + dst.a*(1-a)
}

// bilinear samples an image at u, v, its pixels' centers at i, premultiplied.
func bilinear(img *image.NRGBA, u, v float64) rgba {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	at := func(x, y int) rgba {
		if x < 0 || y < 0 || x >= w || y >= h {
			return rgba{}
		}
		r, g, b, a := pixel(img, x, y)
		return rgba{r * a, g * a, b * a, a}
	}
	x0, y0 := math.Floor(u), math.Floor(v)
	fx, fy := u-x0, v-y0
	ix, iy := int(x0), int(y0)
	p00, p10, p01, p11 := at(ix, iy), at(ix+1, iy), at(ix, iy+1), at(ix+1, iy+1)
	mix := func(a, b, c, d float64) float64 { return (a*(1-fx)+b*fx)*(1-fy) + (c*(1-fx)+d*fx)*fy }
	return rgba{mix(p00.r, p10.r, p01.r, p11.r), mix(p00.g, p10.g, p01.g, p11.g),
		mix(p00.b, p10.b, p01.b, p11.b), mix(p00.a, p10.a, p01.a, p11.a)}
}
