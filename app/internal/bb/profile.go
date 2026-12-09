package bb

import (
	"image"
	"math"
	"math/rand/v2"
	"sort"
)

// Method is how a profile is drawn out of an icon in its colors.
type Method string

const (
	MethodAuto     Method = ""         // the first that works, in the order below
	MethodSymbolic Method = "symbolic" // the app's one-color icon: its shape
	MethodPlate    Method = "plate"    // what stands out of a plate of one color
	MethodMono     Method = "mono"     // the white or black drawing on a plate of many colors
	MethodCluster  Method = "cluster"  // the colors but the plate's, grouped
	MethodEdges    Method = "edges"    // the drawing's outlines, filled
	MethodAlpha    Method = "alpha"    // the whole logo's shape
)

// Methods are the ones a user can choose, in order.
var Methods = []Method{MethodAuto, MethodAlpha, MethodPlate, MethodMono, MethodCluster, MethodEdges}

// MethodLabel names a method in Italian.
func MethodLabel(m Method) string {
	switch m {
	case MethodAuto:
		return "Automatico"
	case MethodSymbolic:
		return "Monocromatica originale"
	case MethodPlate:
		return "Su piastra"
	case MethodMono:
		return "Bianco o nero"
	case MethodCluster:
		return "Gruppi di colore"
	case MethodEdges:
		return "Contorni"
	case MethodAlpha:
		return "Sagoma"
	}
	return string(m)
}

// Profile is a one-color symbol drawn out of an icon.
type Profile struct {
	Mask   *Mask
	Method Method
	body   *Mask
}

// lab is an image in CIE L*a*b*.
type lab struct {
	w, h    int
	L, A, B []float64
}

func toLab(img *image.NRGBA) *lab {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	l := &lab{w: w, h: h, L: make([]float64, w*h), A: make([]float64, w*h), B: make([]float64, w*h)}
	lin := func(v float64) float64 {
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	f := func(t float64) float64 {
		if t > 0.008856 {
			return math.Cbrt(t)
		}
		return 7.787*t + 16.0/116
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b, _ := pixel(img, x, y)
			r, g, b = lin(r), lin(g), lin(b)
			X := (0.412453*r + 0.357580*g + 0.180423*b) / 0.950456
			Y := 0.212671*r + 0.715160*g + 0.072169*b
			Z := (0.019334*r + 0.119193*g + 0.950227*b) / 1.088754
			fx, fy, fz := f(X), f(Y), f(Z)
			i := y*w + x
			l.L[i] = 116*fy - 16
			l.A[i] = 500 * (fx - fy)
			l.B[i] = 200 * (fy - fz)
		}
	}
	return l
}

func alphaMask(img *image.NRGBA, t float64) *Mask {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	m := NewMask(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			_, _, _, a := pixel(img, x, y)
			m.B[y*w+x] = a > t
		}
	}
	return m
}

// analysis is what every method needs of an icon.
type analysis struct {
	img                *image.NRGBA
	solid, body, inner *Mask
	ring               *Mask
	area               int
	solidity, extent   float64
	lab                *lab
}

func analyze(img *image.NRGBA) *analysis {
	an := &analysis{img: img}
	an.solid = alphaMask(img, 0.5)
	an.body = an.solid.FillHoles().Largest()
	an.area = an.body.Count()
	if an.area < 50 {
		return an
	}
	an.solidity = float64(an.area) / math.Max(an.body.HullArea(), 1)
	an.inner = an.body.Erode(6)
	an.ring = an.inner.AndNot(an.body.Erode(22)).And(an.solid)
	x0, y0, x1, y1, _ := an.body.Bounds()
	an.extent = float64(an.area) / float64((x1-x0)*(y1-y0))
	an.lab = toLab(img)
	return an
}

func (an *analysis) frac(m *Mask) float64 { return float64(m.Count()) / float64(an.area) }

// holesIn are the transparent parts inside the plate: part of the symbol.
func (an *analysis) holesIn() *Mask { return an.inner.AndNot(an.solid) }

func (an *analysis) plate(strict bool) (*Mask, bool) {
	if an.area < 50 || an.ring.Count() < 200 || (strict && an.solidity <= 0.9) {
		return nil, false
	}
	// A linear model of the plate's color, for plates in a gradient.
	var ata [3][3]float64
	var atb [3][3]float64
	ch := [3][]float64{an.lab.L, an.lab.A, an.lab.B}
	w := an.lab.w
	for i, in := range an.ring.B {
		if !in {
			continue
		}
		row := [3]float64{1, float64(i%w) / float64(w), float64(i/w) / float64(w)}
		for r := 0; r < 3; r++ {
			for c := 0; c < 3; c++ {
				ata[r][c] += row[r] * row[c]
			}
			for k := 0; k < 3; k++ {
				atb[k][r] += row[r] * ch[k][i]
			}
		}
	}
	var coef [3][3]float64
	for k := 0; k < 3; k++ {
		coef[k] = solve3(ata, atb[k])
	}
	de := make([]float64, len(an.solid.B))
	for i := range de {
		x, y := float64(i%w)/float64(w), float64(i/w)/float64(w)
		s := 0.0
		for k := 0; k < 3; k++ {
			d := ch[k][i] - (coef[k][0] + coef[k][1]*x + coef[k][2]*y)
			s += d * d
		}
		de[i] = math.Sqrt(s)
	}
	near, tot := 0, 0
	for i, in := range an.ring.B {
		if in {
			tot++
			if de[i] < 16 {
				near++
			}
		}
	}
	if strict && float64(near)/float64(tot) <= 0.75 {
		return nil, false
	}
	fg := NewMask(an.solid.W, an.solid.H)
	for i := range fg.B {
		fg.B[i] = de[i] > 20 && an.solid.B[i] && an.inner.B[i]
	}
	fg = fg.Or(an.holesIn()).Open(2)
	f := an.frac(fg)
	if strict && !(f > 0.03 && f < 0.8) {
		return nil, false
	}
	return fg, f > 0.005
}

func solve3(a [3][3]float64, b [3]float64) [3]float64 {
	det := func(m [3][3]float64) float64 {
		return m[0][0]*(m[1][1]*m[2][2]-m[1][2]*m[2][1]) - m[0][1]*(m[1][0]*m[2][2]-m[1][2]*m[2][0]) + m[0][2]*(m[1][0]*m[2][1]-m[1][1]*m[2][0])
	}
	d := det(a)
	if math.Abs(d) < 1e-12 {
		return [3]float64{b[0] / math.Max(a[0][0], 1), 0, 0}
	}
	var x [3]float64
	for c := 0; c < 3; c++ {
		m := a
		for r := 0; r < 3; r++ {
			m[r][c] = b[r]
		}
		x[c] = det(m) / d
	}
	return x
}

func (an *analysis) plateLike() bool { return an.solidity > 0.93 && an.extent > 0.7 }

func (an *analysis) mono(strict bool) (*Mask, bool) {
	if an.area < 50 || (strict && !an.plateLike()) {
		return nil, false
	}
	var best *Mask
	bestF := 0.0
	for _, light := range []bool{true, false} {
		c := NewMask(an.solid.W, an.solid.H)
		for i := range c.B {
			chroma := math.Hypot(an.lab.A[i], an.lab.B[i])
			if light {
				c.B[i] = chroma < 14 && an.lab.L[i] > 82
			} else {
				c.B[i] = chroma < 14 && an.lab.L[i] < 28
			}
		}
		fg := c.And(an.solid).And(an.inner).Open(2).Or(an.holesIn())
		f := an.frac(fg)
		if (!strict || (f > 0.04 && f < 0.6)) && f > bestF {
			best, bestF = fg, f
		}
	}
	return best, best != nil && bestF > 0.005
}

func (an *analysis) cluster(strict bool) (*Mask, bool) {
	if an.area < 50 || (strict && !an.plateLike()) {
		return nil, false
	}
	pix := [][3]float64{}
	for i, in := range an.inner.B {
		if in && an.solid.B[i] {
			pix = append(pix, [3]float64{an.lab.L[i], an.lab.A[i], an.lab.B[i]})
		}
	}
	if len(pix) < 50 {
		return nil, false
	}
	rng := rand.New(rand.NewPCG(1, 2))
	rng.Shuffle(len(pix), func(i, j int) { pix[i], pix[j] = pix[j], pix[i] })
	sample := pix[:min(len(pix), 6000)]
	var best *Mask
	bestScore := math.Inf(1)
	ringN := an.ring.Count()
	for _, k := range []int{2, 3, 4} {
		cent := kmeans(sample, k, rng)
		n := len(an.solid.B)
		lbl := make([]int, n)
		for i := 0; i < n; i++ {
			p := [3]float64{an.lab.L[i], an.lab.A[i], an.lab.B[i]}
			lbl[i] = nearest(cent, p)
		}
		share := make([]float64, k)
		for i, in := range an.ring.B {
			if in {
				share[lbl[i]]++
			}
		}
		bg := map[int]bool{}
		bgShare := 0.0
		for c := range share {
			share[c] /= math.Max(float64(ringN), 1)
			if share[c] > 0.2 {
				bg[c] = true
				bgShare += share[c]
			}
		}
		fg := NewMask(an.solid.W, an.solid.H)
		for i := range fg.B {
			fg.B[i] = !bg[lbl[i]] && an.solid.B[i] && an.inner.B[i]
		}
		fg = fg.Or(an.holesIn()).Open(2)
		f := an.frac(fg)
		if strict && !(f > 0.05 && f < 0.7) {
			continue
		}
		if f < 0.005 {
			continue
		}
		score := math.Abs(f-0.3) + 0.4*(1-bgShare)
		if score < bestScore {
			best, bestScore = fg, score
		}
	}
	return best, best != nil
}

func kmeans(pts [][3]float64, k int, rng *rand.Rand) [][3]float64 {
	cent := [][3]float64{pts[rng.IntN(len(pts))]}
	d2 := make([]float64, len(pts))
	for len(cent) < k {
		sum := 0.0
		for i, p := range pts {
			d2[i] = dist2(p, cent[nearest(cent, p)])
			sum += d2[i]
		}
		if sum == 0 {
			cent = append(cent, pts[rng.IntN(len(pts))])
			continue
		}
		r := rng.Float64() * sum
		for i := range pts {
			r -= d2[i]
			if r <= 0 {
				cent = append(cent, pts[i])
				break
			}
		}
		if r > 0 {
			cent = append(cent, pts[len(pts)-1])
		}
	}
	lbl := make([]int, len(pts))
	for it := 0; it < 25; it++ {
		for i, p := range pts {
			lbl[i] = nearest(cent, p)
		}
		var sum = make([][3]float64, k)
		cnt := make([]int, k)
		for i, p := range pts {
			c := lbl[i]
			for j := 0; j < 3; j++ {
				sum[c][j] += p[j]
			}
			cnt[c]++
		}
		for c := range cent {
			if cnt[c] > 0 {
				for j := 0; j < 3; j++ {
					cent[c][j] = sum[c][j] / float64(cnt[c])
				}
			}
		}
	}
	return cent
}

func dist2(a, b [3]float64) float64 {
	d0, d1, d2 := a[0]-b[0], a[1]-b[1], a[2]-b[2]
	return d0*d0 + d1*d1 + d2*d2
}

func nearest(cent [][3]float64, p [3]float64) int {
	best, bd := 0, math.Inf(1)
	for c, q := range cent {
		if d := dist2(p, q); d < bd {
			best, bd = c, d
		}
	}
	return best
}

// edges fills the outlines of the drawing inside region.
func (an *analysis) edges(region *Mask) (*Mask, bool) {
	if an.lab == nil {
		return nil, false
	}
	inner := region.FillHoles().Largest().Erode(10)
	if inner.Count() < 100 {
		return nil, false
	}
	w, h := an.lab.w, an.lab.h
	g := make([]float64, w*h)
	for _, ch := range [][]float64{an.lab.L, an.lab.A, an.lab.B} {
		at := func(x, y int) float64 { return ch[min(max(y, 0), h-1)*w+min(max(x, 0), w-1)] }
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				gx := (at(x+1, y-1) + 2*at(x+1, y) + at(x+1, y+1)) - (at(x-1, y-1) + 2*at(x-1, y) + at(x-1, y+1))
				gy := (at(x-1, y+1) + 2*at(x, y+1) + at(x+1, y+1)) - (at(x-1, y-1) + 2*at(x, y-1) + at(x+1, y-1))
				g[y*w+x] += math.Hypot(gx, gy)
			}
		}
	}
	vals := []float64{}
	for i, in := range inner.B {
		if in {
			vals = append(vals, g[i])
		}
	}
	sort.Float64s(vals)
	t := vals[int(float64(len(vals)-1)*0.85)]
	e := NewMask(w, h)
	for i := range e.B {
		e.B[i] = g[i] > t && inner.B[i]
	}
	fg := e.Close(3).FillHoles().Open(3)
	return fg, fg.Count() > 30
}

// isBlob tells that a mask is a plain shape, a plate with no drawing.
func isBlob(m *Mask) bool {
	n := m.Count()
	if n < 50 {
		return true
	}
	x0, y0, x1, y1, _ := m.Bounds()
	extent := float64(n) / float64((x1-x0)*(y1-y0))
	solidity := float64(n) / math.Max(m.HullArea(), 1)
	return solidity > 0.9 && extent > 0.7
}

// clean closes small gaps and drops specks and pinholes.
func clean(m *Mask) *Mask {
	m = m.Close(1)
	tot := max(m.Count(), 1)
	m = m.RemoveSmall(max(16, int(float64(tot)*0.004)))
	return m.FillSmallHoles(max(8, int(float64(tot)*0.002)))
}

// Extract draws a profile out of an icon: by method, or, with MethodAuto,
// the first that gives a drawing. A symbolic icon's profile is its shape.
func Extract(img *image.NRGBA, symbolic bool, method Method) *Profile {
	an := analyze(img)
	p := &Profile{body: an.body}
	if symbolic && (method == MethodAuto || method == MethodSymbolic) {
		p.Mask, p.Method = clean(an.solid), MethodSymbolic
		return p
	}
	try := func(m *Mask, ok bool, meth Method) bool {
		if ok && m != nil {
			p.Mask, p.Method = clean(m), meth
			return true
		}
		return false
	}
	switch method {
	case MethodAlpha, MethodSymbolic:
		p.Mask, p.Method = clean(an.solid), MethodAlpha
		return p
	case MethodPlate:
		if m, ok := an.plate(false); try(m, ok, MethodPlate) {
			return p
		}
	case MethodMono:
		if m, ok := an.mono(false); try(m, ok, MethodMono) {
			return p
		}
	case MethodCluster:
		if m, ok := an.cluster(false); try(m, ok, MethodCluster) {
			return p
		}
	case MethodEdges:
		region := an.solid
		if an.body != nil && an.area >= 50 {
			region = an.body
		}
		if m, ok := an.edges(region); try(m, ok, MethodEdges) {
			return p
		}
	default:
		if an.area >= 50 {
			if m, ok := an.plate(true); !try(m, ok, MethodPlate) {
				if m, ok := an.mono(true); !try(m, ok, MethodMono) {
					if m, ok := an.cluster(true); !try(m, ok, MethodCluster) {
						p.Mask, p.Method = clean(an.solid), MethodAlpha
					}
				}
			}
			if isBlob(p.Mask) {
				if m, ok := an.edges(p.Mask); ok && float64(m.Count()) > 0.03*float64(p.Mask.Count()) && !isBlob(clean(m)) {
					p.Mask, p.Method = clean(m), MethodEdges
				}
			}
			return p
		}
	}
	p.Mask, p.Method = clean(an.solid), MethodAlpha
	return p
}

// Inverted is the plate with the profile cut out of it.
func (p *Profile) Inverted() *Mask {
	if p.body == nil || p.body.Count() == 0 {
		return p.Mask.Not()
	}
	return clean(p.body.AndNot(p.Mask))
}
