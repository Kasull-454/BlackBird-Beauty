package bb

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Palette is one of BeautySolar's gradients: its stops, from the icon's
// top right to its bottom left.
type Palette struct {
	Stops []Stop
	Uses  int // how many of BeautySolar's app icons use it
}

// Stop is a color of a gradient, at its offset.
type Stop struct {
	At      float64
	R, G, B float64
}

// Key names a palette by its colors, as the settings keep it.
func (p Palette) Key() string {
	parts := make([]string, len(p.Stops))
	for i, s := range p.Stops {
		parts[i] = s.Hex()
	}
	return strings.Join(parts, "-")
}

func (s Stop) Hex() string {
	c := func(v float64) int { return int(math.Round(math.Max(0, math.Min(1, v)) * 255)) }
	return fmt.Sprintf("#%02X%02X%02X", c(s.R), c(s.G), c(s.B))
}

// Hue is the palette's mean hue, in OKLCH degrees, weighted by chroma.
func (p Palette) Hue() float64 {
	var sa, sb float64
	for _, s := range p.Stops {
		_, a, b := oklab(s.R, s.G, s.B)
		sa += a
		sb += b
	}
	return math.Mod(math.Atan2(sb, sa)*180/math.Pi+360, 360)
}

// At is the palette's color at t, 0 at its first stop, 1 at its last.
func (p Palette) At(t float64) (float64, float64, float64) {
	st := p.Stops
	if len(st) == 0 {
		return 1, 1, 1
	}
	t = math.Max(0, math.Min(1, t))
	if t <= st[0].At {
		return st[0].R, st[0].G, st[0].B
	}
	for i := 1; i < len(st); i++ {
		if t <= st[i].At {
			a, b := st[i-1], st[i]
			u := (t - a.At) / math.Max(1e-9, b.At-a.At)
			return a.R + (b.R-a.R)*u, a.G + (b.G-a.G)*u, a.B + (b.B-a.B)*u
		}
	}
	l := st[len(st)-1]
	return l.R, l.G, l.B
}

// ParsePalette reads a key back: its colors, evenly spread.
func ParsePalette(key string) (Palette, bool) {
	hexes := strings.Split(key, "-")
	if len(hexes) < 2 {
		return Palette{}, false
	}
	var p Palette
	for i, h := range hexes {
		r, g, b, ok := parseHex(h)
		if !ok {
			return Palette{}, false
		}
		p.Stops = append(p.Stops, Stop{At: float64(i) / float64(len(hexes)-1), R: r, G: g, B: b})
	}
	return p, true
}

func parseHex(h string) (float64, float64, float64, bool) {
	h = strings.TrimPrefix(h, "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	var v uint32
	if len(h) != 6 {
		return 0, 0, 0, false
	}
	if _, err := fmt.Sscanf(h, "%06x", &v); err != nil {
		return 0, 0, 0, false
	}
	return float64(v>>16&255) / 255, float64(v>>8&255) / 255, float64(v&255) / 255, true
}

// builtinPalettes are BeautySolar's most used, as measured on its app
// icons: the palettes when the theme is not installed.
var builtinPalettes = []string{
	"#5570FF-#4DD3FF", "#FD5900-#FFDE00", "#02AA93-#67FF80", "#F9D423-#FF4E50-#8A2387",
	"#5558FF-#00C0FF", "#A93AFF-#FF81FF", "#00B59C-#9CFFAC", "#FDA700-#FFDE00",
	"#FE7970-#DC3282", "#DC18FC-#8E1EFF", "#FE0F7C-#DF0066", "#FD2E00-#FF9900",
	"#0072FF-#00E5A1", "#FD3A84-#FFA68D",
}

var (
	gradRE = regexp.MustCompile(`(?s)<linearGradient[^>]*>(.*?)</linearGradient>`)
	stopRE = regexp.MustCompile(`<stop([^>]*)/?>`)
	offRE  = regexp.MustCompile(`offset="([\d.]+)"`)
	colRE  = regexp.MustCompile(`stop-color="(#[0-9A-Fa-f]{6})"`)
)

// Palettes reads BeautySolar's palettes from its app icons: those many
// icons use, the most used first; its builtin ones if it is not there.
func Palettes(theme string) []Palette {
	count := map[string]int{}
	stops := map[string][]Stop{}
	dir := filepath.Join(theme, "apps", "scalable")
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if e.Type()&os.ModeSymlink != 0 || !strings.HasSuffix(e.Name(), ".svg") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		seen := map[string]bool{}
		for _, g := range gradRE.FindAllSubmatch(data, -1) {
			var st []Stop
			for _, m := range stopRE.FindAllSubmatch(g[1], -1) {
				c := colRE.FindSubmatch(m[1])
				if c == nil {
					continue
				}
				r, gg, b, _ := parseHex(string(c[1]))
				at := 0.0
				if o := offRE.FindSubmatch(m[1]); o != nil {
					fmt.Sscanf(string(o[1]), "%g", &at)
				}
				st = append(st, Stop{At: at, R: r, G: gg, B: b})
			}
			if len(st) < 2 {
				continue
			}
			p := Palette{Stops: st}
			k := strings.ToUpper(p.Key())
			if !seen[k] {
				seen[k] = true
				count[k]++
				stops[k] = st
			}
		}
	}
	var out []Palette
	for k, n := range count {
		if n >= 20 {
			out = append(out, Palette{Stops: stops[k], Uses: n})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Uses != out[j].Uses {
			return out[i].Uses > out[j].Uses
		}
		return out[i].Key() < out[j].Key()
	})
	if len(out) > 24 {
		out = out[:24]
	}
	if len(out) == 0 {
		for _, k := range builtinPalettes {
			p, _ := ParsePalette(k)
			out = append(out, p)
		}
	}
	return out
}

// Nearest is the palette whose hue is nearest hue.
func Nearest(ps []Palette, hue float64) Palette {
	best, bd := Palette{}, 1e9
	for _, p := range ps {
		d := math.Abs(math.Mod(p.Hue()-hue+540, 360) - 180)
		if d < bd {
			best, bd = p, d
		}
	}
	return best
}
