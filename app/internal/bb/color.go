package bb

import (
	"hash/fnv"
	"image"
	"math"
	"sort"
)

// Colors: an icon's hue, and the conversions to and from OKLab.

// Tint is an app's hue, in OKLCH degrees.
type Tint struct{ Hue float64 }

// TintOf is the main hue of an icon: the mean of its colored pixels' hues,
// weighted by their chroma; for a gray icon, one of key's, always the same.
func TintOf(img *image.NRGBA, key string) Tint {
	var sa, sb, w float64
	n := 0
	if img != nil {
		b := img.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				r, g, bl, a := pixel(img, x, y)
				if a < 0.5 {
					continue
				}
				n++
				_, oa, ob := oklab(r, g, bl)
				c := math.Hypot(oa, ob)
				if c < 0.04 {
					continue
				}
				sa += oa * c
				sb += ob * c
				w += c
			}
		}
	}
	if n == 0 || w < 0.01*float64(n) {
		h := fnv.New32a()
		h.Write([]byte(key))
		return Tint{Hue: float64(h.Sum32() % 360)}
	}
	return Tint{Hue: math.Mod(math.Atan2(sb, sa)*180/math.Pi+360, 360)}
}

func lin(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func unlin(c float64) float64 {
	if c <= 0.0031308 {
		return 12.92 * c
	}
	return 1.055*math.Pow(c, 1/2.4) - 0.055
}

func oklab(r, g, b float64) (float64, float64, float64) {
	r, g, b = lin(r), lin(g), lin(b)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return 0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		0.0259040371*l + 0.7827717662*m - 0.8086757660*s
}

// oklch is a color in sRGB, its chroma lowered until it fits.
func oklch(L, C, H float64) (float64, float64, float64) {
	h := H * math.Pi / 180
	for {
		a, b := C*math.Cos(h), C*math.Sin(h)
		l := L + 0.3963377774*a + 0.2158037573*b
		m := L - 0.1055613458*a - 0.0638541728*b
		s := L - 0.0894841775*a - 1.2914855480*b
		l, m, s = l*l*l, m*m*m, s*s*s
		r := 4.0767416621*l - 3.3077115913*m + 0.2309699292*s
		g := -1.2684380046*l + 2.6097574011*m - 0.3413193965*s
		bl := -0.0041960863*l - 0.7034186147*m + 1.7076147010*s
		if (r >= -1e-4 && r <= 1+1e-4 && g >= -1e-4 && g <= 1+1e-4 && bl >= -1e-4 && bl <= 1+1e-4) || C < 0.005 {
			cl := func(v float64) float64 { return unlin(math.Max(0, math.Min(1, v))) }
			return cl(r), cl(g), cl(bl)
		}
		C -= 0.005
	}
}

// GradientRecolor is Papirus Gradient: an icon halfway between its own
// colors and BeautySolar's. Each pixel keeps its shade, spread over the
// icon's lights and darks, but takes the hue of the tint's gradient where
// it lies, and the two are mixed.
func GradientRecolor(img *image.NRGBA, t Tint) *image.NRGBA {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	// The icon's lights and darks, for its shades to span the gradient's.
	var ls []float64
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bl, a := pixel(img, b.Min.X+x, b.Min.Y+y)
			if a > 0.5 {
				L, _, _ := oklab(r, g, bl)
				ls = append(ls, L)
			}
		}
	}
	if len(ls) == 0 {
		return img
	}
	sortFloats(ls)
	lo, hi := ls[len(ls)*2/100], ls[len(ls)*98/100]
	if hi-lo < 0.05 {
		lo, hi = lo-0.2, hi+0.2
	}
	const mix = 0.8 // how much of BeautySolar's
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bl, a := pixel(img, b.Min.X+x, b.Min.Y+y)
			if a == 0 {
				continue
			}
			L, oa, ob := oklab(r, g, bl)
			n := math.Max(0, math.Min(1, (L-lo)/(hi-lo)))
			pos := (float64(x) + float64(y)) / float64(w+h)
			hue := t.Hue + 55 - 100*pos
			// Pale where the icon is lightest, as the glyphs on a plate.
			C := 0.24 * (1 - 0.75*math.Max(0, n-0.72)/0.28)
			gr, gg, gb := oklch(0.48+0.46*n, C, math.Mod(hue+720, 360))
			GL, ga, gbb := oklab(gr, gg, gb)
			mL, ma, mb := L+(GL-L)*mix, oa+(ga-oa)*mix, ob+(gbb-ob)*mix
			cr, cg, cb := oklch(mL, math.Hypot(ma, mb), math.Atan2(mb, ma)*180/math.Pi)
			o := (y*w + x) * 4
			out.Pix[o] = uint8(math.Round(cr * 255))
			out.Pix[o+1] = uint8(math.Round(cg * 255))
			out.Pix[o+2] = uint8(math.Round(cb * 255))
			out.Pix[o+3] = uint8(math.Round(a * 255))
		}
	}
	return out
}

func sortFloats(v []float64) { sort.Float64s(v) }
