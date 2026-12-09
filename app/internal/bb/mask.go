package bb

import (
	"math"
	"sort"
)

// Mask is a square of pixels, each in or out.
type Mask struct {
	W, H int
	B    []bool
}

func NewMask(w, h int) *Mask { return &Mask{W: w, H: h, B: make([]bool, w*h)} }

func (m *Mask) Clone() *Mask {
	return &Mask{W: m.W, H: m.H, B: append([]bool(nil), m.B...)}
}

func (m *Mask) Count() int {
	n := 0
	for _, v := range m.B {
		if v {
			n++
		}
	}
	return n
}

func (m *Mask) And(o *Mask) *Mask {
	r := NewMask(m.W, m.H)
	for i := range m.B {
		r.B[i] = m.B[i] && o.B[i]
	}
	return r
}

func (m *Mask) Or(o *Mask) *Mask {
	r := NewMask(m.W, m.H)
	for i := range m.B {
		r.B[i] = m.B[i] || o.B[i]
	}
	return r
}

func (m *Mask) AndNot(o *Mask) *Mask {
	r := NewMask(m.W, m.H)
	for i := range m.B {
		r.B[i] = m.B[i] && !o.B[i]
	}
	return r
}

func (m *Mask) Not() *Mask {
	r := NewMask(m.W, m.H)
	for i := range m.B {
		r.B[i] = !m.B[i]
	}
	return r
}

// Bounds is the box of the pixels in: x0, y0 inclusive, x1, y1 exclusive.
func (m *Mask) Bounds() (x0, y0, x1, y1 int, ok bool) {
	x0, y0, x1, y1 = m.W, m.H, -1, -1
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			if m.B[y*m.W+x] {
				x0, y0 = min(x0, x), min(y0, y)
				x1, y1 = max(x1, x), max(y1, y)
			}
		}
	}
	if x1 < 0 {
		return 0, 0, 0, 0, false
	}
	return x0, y0, x1 + 1, y1 + 1, true
}

const inf = 1e20

// edt1 is Felzenszwalb and Huttenlocher's squared distance transform of a
// line of samples f, into d.
func edt1(f, d []float64, v []int, z []float64) {
	n := len(f)
	k := 0
	v[0] = 0
	z[0] = math.Inf(-1)
	z[1] = math.Inf(1)
	for q := 1; q < n; q++ {
		p := v[k]
		s := ((f[q] + float64(q*q)) - (f[p] + float64(p*p))) / float64(2*q-2*p)
		for s <= z[k] {
			k--
			p = v[k]
			s = ((f[q] + float64(q*q)) - (f[p] + float64(p*p))) / float64(2*q-2*p)
		}
		k++
		v[k] = q
		z[k] = s
		z[k+1] = math.Inf(1)
	}
	k = 0
	for q := 0; q < n; q++ {
		for z[k+1] < float64(q) {
			k++
		}
		p := v[k]
		d[q] = float64((q-p)*(q-p)) + f[p]
	}
}

// distTo is, for each pixel, the squared distance to the nearest pixel of
// set; with edges, the image's border counts as one of set.
func distTo(set *Mask, edges bool) []float64 {
	w, h := set.W, set.H
	g := make([]float64, w*h)
	for i, v := range set.B {
		if v {
			g[i] = 0
		} else {
			g[i] = inf
		}
	}
	n := max(w, h)
	f, d, z := make([]float64, n), make([]float64, n), make([]float64, n+1)
	v := make([]int, n)
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			f[y] = g[y*w+x]
		}
		edt1(f[:h], d[:h], v[:h], z[:h+1])
		for y := 0; y < h; y++ {
			g[y*w+x] = d[y]
		}
	}
	for y := 0; y < h; y++ {
		copy(f[:w], g[y*w:(y+1)*w])
		edt1(f[:w], d[:w], v[:w], z[:w+1])
		copy(g[y*w:(y+1)*w], d[:w])
	}
	if edges {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				e := float64(min(x+1, y+1, w-x, h-y))
				if e*e < g[y*w+x] {
					g[y*w+x] = e * e
				}
			}
		}
	}
	return g
}

// Erode keeps the pixels a disk of radius r around fits inside m.
func (m *Mask) Erode(r float64) *Mask {
	d := distTo(m.Not(), true)
	out := NewMask(m.W, m.H)
	for i := range out.B {
		out.B[i] = m.B[i] && d[i] > r*r
	}
	return out
}

// Dilate adds the pixels within r of m.
func (m *Mask) Dilate(r float64) *Mask {
	d := distTo(m, false)
	out := NewMask(m.W, m.H)
	for i := range out.B {
		out.B[i] = d[i] <= r*r
	}
	return out
}

func (m *Mask) Open(r float64) *Mask  { return m.Erode(r).Dilate(r) }
func (m *Mask) Close(r float64) *Mask { return m.Dilate(r).Erode(r) }

// FillHoles fills what the border cannot reach through pixels out.
func (m *Mask) FillHoles() *Mask {
	w, h := m.W, m.H
	reach := make([]bool, w*h)
	stack := []int{}
	push := func(i int) {
		if !m.B[i] && !reach[i] {
			reach[i] = true
			stack = append(stack, i)
		}
	}
	for x := 0; x < w; x++ {
		push(x)
		push((h-1)*w + x)
	}
	for y := 0; y < h; y++ {
		push(y * w)
		push(y*w + w - 1)
	}
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		x, y := i%w, i/w
		if x > 0 {
			push(i - 1)
		}
		if x < w-1 {
			push(i + 1)
		}
		if y > 0 {
			push(i - w)
		}
		if y < h-1 {
			push(i + w)
		}
	}
	out := NewMask(w, h)
	for i := range out.B {
		out.B[i] = !reach[i]
	}
	return out
}

// label numbers the 4-connected parts of m from 1, and gives their sizes.
func (m *Mask) label() ([]int32, []int) {
	w, h := m.W, m.H
	lab := make([]int32, w*h)
	sizes := []int{0}
	stack := []int{}
	for s := range m.B {
		if !m.B[s] || lab[s] != 0 {
			continue
		}
		id := int32(len(sizes))
		n := 0
		lab[s] = id
		stack = append(stack[:0], s)
		for len(stack) > 0 {
			i := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			n++
			x, y := i%w, i/w
			visit := func(j int) {
				if m.B[j] && lab[j] == 0 {
					lab[j] = id
					stack = append(stack, j)
				}
			}
			if x > 0 {
				visit(i - 1)
			}
			if x < w-1 {
				visit(i + 1)
			}
			if y > 0 {
				visit(i - w)
			}
			if y < h-1 {
				visit(i + w)
			}
		}
		sizes = append(sizes, n)
	}
	return lab, sizes
}

// Largest keeps m's largest part.
func (m *Mask) Largest() *Mask {
	lab, sizes := m.label()
	best := 0
	for i := 1; i < len(sizes); i++ {
		if best == 0 || sizes[i] > sizes[best] {
			best = i
		}
	}
	out := NewMask(m.W, m.H)
	if best == 0 {
		return out
	}
	for i := range out.B {
		out.B[i] = lab[i] == int32(best)
	}
	return out
}

// RemoveSmall drops the parts of m of fewer than n pixels.
func (m *Mask) RemoveSmall(n int) *Mask {
	lab, sizes := m.label()
	out := NewMask(m.W, m.H)
	for i := range out.B {
		out.B[i] = lab[i] != 0 && sizes[lab[i]] >= n
	}
	return out
}

// FillSmallHoles fills the holes of m of fewer than n pixels.
func (m *Mask) FillSmallHoles(n int) *Mask {
	holes := m.FillHoles().AndNot(m)
	small := holes.AndNot(holes.RemoveSmall(n))
	return m.Or(small)
}

// HullArea is the area of the convex hull of m's pixels.
func (m *Mask) HullArea() float64 {
	type pt struct{ x, y float64 }
	var pts []pt
	for y := 0; y < m.H; y++ {
		first, last := -1, -1
		for x := 0; x < m.W; x++ {
			if m.B[y*m.W+x] {
				if first < 0 {
					first = x
				}
				last = x
			}
		}
		if first >= 0 {
			pts = append(pts, pt{float64(first) - 0.5, float64(y) - 0.5}, pt{float64(first) - 0.5, float64(y) + 0.5},
				pt{float64(last) + 0.5, float64(y) - 0.5}, pt{float64(last) + 0.5, float64(y) + 0.5})
		}
	}
	if len(pts) < 3 {
		return float64(len(pts))
	}
	sort.Slice(pts, func(i, j int) bool {
		if pts[i].x != pts[j].x {
			return pts[i].x < pts[j].x
		}
		return pts[i].y < pts[j].y
	})
	cross := func(o, a, b pt) float64 { return (a.x-o.x)*(b.y-o.y) - (a.y-o.y)*(b.x-o.x) }
	hull := make([]pt, 0, 2*len(pts))
	for _, p := range pts {
		for len(hull) >= 2 && cross(hull[len(hull)-2], hull[len(hull)-1], p) <= 0 {
			hull = hull[:len(hull)-1]
		}
		hull = append(hull, p)
	}
	lo := len(hull) + 1
	for i := len(pts) - 2; i >= 0; i-- {
		p := pts[i]
		for len(hull) >= lo && cross(hull[len(hull)-2], hull[len(hull)-1], p) <= 0 {
			hull = hull[:len(hull)-1]
		}
		hull = append(hull, p)
	}
	area := 0.0
	for i := 0; i < len(hull)-1; i++ {
		area += hull[i].x*hull[i+1].y - hull[i+1].x*hull[i].y
	}
	return math.Abs(area) / 2
}

// Field is a square of values, as a blurred mask or an image's channel.
type Field struct {
	W, H int
	V    []float64
}

func (m *Mask) Field() *Field {
	f := &Field{W: m.W, H: m.H, V: make([]float64, len(m.B))}
	for i, b := range m.B {
		if b {
			f.V[i] = 1
		}
	}
	return f
}

// Blur blurs f with a gaussian of sigma.
func (f *Field) Blur(sigma float64) *Field {
	if sigma <= 0 {
		return f
	}
	r := int(math.Ceil(sigma * 3))
	k := make([]float64, 2*r+1)
	sum := 0.0
	for i := -r; i <= r; i++ {
		k[i+r] = math.Exp(-float64(i*i) / (2 * sigma * sigma))
		sum += k[i+r]
	}
	for i := range k {
		k[i] /= sum
	}
	w, h := f.W, f.H
	tmp := make([]float64, w*h)
	out := &Field{W: w, H: h, V: make([]float64, w*h)}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			s := 0.0
			for i := -r; i <= r; i++ {
				xx := min(max(x+i, 0), w-1)
				s += k[i+r] * f.V[y*w+xx]
			}
			tmp[y*w+x] = s
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			s := 0.0
			for i := -r; i <= r; i++ {
				yy := min(max(y+i, 0), h-1)
				s += k[i+r] * tmp[yy*w+x]
			}
			out.V[y*w+x] = s
		}
	}
	return out
}

// At samples f at (x, y) between pixels, 0 outside.
func (f *Field) At(x, y float64) float64 {
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := x-x0, y-y0
	get := func(xi, yi int) float64 {
		if xi < 0 || yi < 0 || xi >= f.W || yi >= f.H {
			return 0
		}
		return f.V[yi*f.W+xi]
	}
	ix, iy := int(x0), int(y0)
	return (get(ix, iy)*(1-fx)+get(ix+1, iy)*fx)*(1-fy) + (get(ix, iy+1)*(1-fx)+get(ix+1, iy+1)*fx)*fy
}
