package bb

import (
	"math"
	"strconv"
	"strings"
)

type pt struct{ X, Y float64 }

// contours traces the outlines of a mask, smoothed, as closed polygons in
// the mask's pixels.
func contours(m *Mask) [][]pt {
	const pad = 2
	W, H := m.W+2*pad, m.H+2*pad
	f := &Field{W: W, H: H, V: make([]float64, W*H)}
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			if m.B[y*m.W+x] {
				f.V[(y+pad)*W+x+pad] = 1
			}
		}
	}
	f = f.Blur(0.8)
	v := func(x, y int) float64 { return f.V[y*W+x] }
	const lvl = 0.5
	// Edge points: a horizontal edge from (x,y) is 2*(y*W+x), a vertical one 2*(y*W+x)+1.
	pos := map[int]pt{}
	adj := map[int][]int{}
	point := func(id int) {
		if _, ok := pos[id]; ok {
			return
		}
		x, y := (id/2)%W, (id/2)/W
		if id%2 == 0 {
			a, b := v(x, y), v(x+1, y)
			t := (lvl - a) / (b - a)
			pos[id] = pt{float64(x) + t, float64(y)}
		} else {
			a, b := v(x, y), v(x, y+1)
			t := (lvl - a) / (b - a)
			pos[id] = pt{float64(x), float64(y) + t}
		}
	}
	link := func(a, b int) {
		point(a)
		point(b)
		adj[a] = append(adj[a], b)
		adj[b] = append(adj[b], a)
	}
	for y := 0; y < H-1; y++ {
		for x := 0; x < W-1; x++ {
			c := 0
			if v(x, y) > lvl {
				c |= 1
			}
			if v(x+1, y) > lvl {
				c |= 2
			}
			if v(x+1, y+1) > lvl {
				c |= 4
			}
			if v(x, y+1) > lvl {
				c |= 8
			}
			if c == 0 || c == 15 {
				continue
			}
			top := 2 * (y*W + x)
			bottom := 2 * ((y+1)*W + x)
			left := 2*(y*W+x) + 1
			right := 2*(y*W+x+1) + 1
			switch c {
			case 1, 14:
				link(left, top)
			case 2, 13:
				link(top, right)
			case 3, 12:
				link(left, right)
			case 4, 11:
				link(right, bottom)
			case 6, 9:
				link(top, bottom)
			case 7, 8:
				link(left, bottom)
			case 5, 10:
				center := (v(x, y) + v(x+1, y) + v(x+1, y+1) + v(x, y+1)) / 4
				if (center > lvl) == (c == 5) {
					link(left, bottom)
					link(top, right)
				} else {
					link(left, top)
					link(right, bottom)
				}
			}
		}
	}
	seen := map[int]bool{}
	var loops [][]pt
	for start := range adj {
		if seen[start] {
			continue
		}
		var loop []pt
		prev, cur := -1, start
		for {
			seen[cur] = true
			p := pos[cur]
			loop = append(loop, pt{p.X - pad, p.Y - pad})
			next := -1
			for _, n := range adj[cur] {
				if n != prev && !seen[n] {
					next = n
					break
				}
			}
			if next < 0 {
				break
			}
			prev, cur = cur, next
		}
		if len(loop) >= 3 {
			loops = append(loops, loop)
		}
	}
	return loops
}

// simplify drops the points of a closed polygon within tol of its line.
func simplify(loop []pt, tol float64) []pt {
	if len(loop) < 4 {
		return loop
	}
	// Split at the point farthest from the first, then simplify each half.
	far, fd := 0, -1.0
	for i, p := range loop {
		if d := math.Hypot(p.X-loop[0].X, p.Y-loop[0].Y); d > fd {
			far, fd = i, d
		}
	}
	a := dp(append([]pt{}, loop[:far+1]...), tol)
	b := dp(append(append([]pt{}, loop[far:]...), loop[0]), tol)
	out := append(a[:len(a)-1], b[:len(b)-1]...)
	return out
}

func dp(pts []pt, tol float64) []pt {
	if len(pts) < 3 {
		return pts
	}
	a, b := pts[0], pts[len(pts)-1]
	idx, dmax := 0, 0.0
	for i := 1; i < len(pts)-1; i++ {
		if d := segDist(pts[i], a, b); d > dmax {
			idx, dmax = i, d
		}
	}
	if dmax <= tol {
		return []pt{a, b}
	}
	l := dp(pts[:idx+1], tol)
	r := dp(pts[idx:], tol)
	return append(l[:len(l)-1], r...)
}

func segDist(p, a, b pt) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	l2 := dx*dx + dy*dy
	if l2 == 0 {
		return math.Hypot(p.X-a.X, p.Y-a.Y)
	}
	t := math.Max(0, math.Min(1, ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/l2))
	return math.Hypot(p.X-(a.X+t*dx), p.Y-(a.Y+t*dy))
}

// Placement puts a mask's pixels in the icon's 1024 square: scaled by S
// about its box's center, which goes to 512,512.
type Placement struct{ S, CX, CY float64 }

// PlaceSide sizes a symbol to have its longer side side points of the
// 1024 square, centered.
func PlaceSide(m *Mask, side float64) Placement {
	x0, y0, x1, y1, ok := m.Bounds()
	if !ok {
		return Placement{S: 1, CX: float64(m.W) / 2, CY: float64(m.H) / 2}
	}
	w, h := float64(x1-x0), float64(y1-y0)
	// Pixel i's center is at i: the box's center is half a pixel before
	// the middle of its edges.
	return Placement{S: side / math.Max(w, h), CX: (float64(x0)+float64(x1))/2 - 0.5, CY: (float64(y0)+float64(y1))/2 - 0.5}
}

// Map takes a point of the mask to the gem's square.
func (pl Placement) Map(x, y float64) (float64, float64) {
	return 512 + (x-pl.CX)*pl.S, 512 + (y-pl.CY)*pl.S
}

// PathData is the mask's outline as SVG path data in the gem's square.
func PathData(m *Mask, pl Placement) string {
	var b strings.Builder
	for _, loop := range contours(m) {
		loop = simplify(loop, 0.35)
		if len(loop) < 3 {
			continue
		}
		for i, p := range loop {
			x, y := pl.Map(p.X, p.Y)
			if i == 0 {
				b.WriteString("M")
			} else {
				b.WriteString(" L")
			}
			b.WriteString(strconv.FormatFloat(x, 'f', 1, 64))
			b.WriteByte(' ')
			b.WriteString(strconv.FormatFloat(y, 'f', 1, 64))
		}
		b.WriteString("Z")
	}
	return b.String()
}
