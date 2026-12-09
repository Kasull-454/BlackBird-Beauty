//go:build ignore

package main

import (
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"blackbird/internal/bb"
)

// How an icon is drawn: its symbol in the gradient, or the icon in its
// colors, as BeautySolar keeps some brands.
const (
	ModeSymbol = "symbol"
	ModeColor  = "color"
)

// The shapes behind the symbol, as the settings keep them; "" is chosen
// by the symbol.
const (
	ShapeAuto   = ""
	ShapeCircle = "circle"
	ShapeRound  = "round"
	ShapeNone   = "none"
)

// autoKey, in one app's choice, takes the automatic value over a rule
// that sets one: the app's own icon, the nearest palette, the shape the
// symbol asks.
const autoKey = "auto"

// Choice is how an icon is drawn. For the general rules, each field set
// is the rule; for one app, each field set overrides the rule.
type Choice struct {
	Mode string `json:"mode,omitempty"`
	// Theme is the icon set the symbol is taken from, by folder; "" the
	// app's own icon.
	Theme string `json:"theme,omitempty"`
	// Palette is one of BeautySolar's, by its colors; "" the nearest to
	// the icon's hue.
	Palette string `json:"palette,omitempty"`
	Shape   string `json:"shape,omitempty"`
}

// over is c with the fields o sets.
func (c Choice) over(o Choice) Choice {
	if o.Mode != "" {
		c.Mode = o.Mode
	}
	if o.Theme != "" {
		c.Theme = o.Theme
	}
	if o.Palette != "" {
		c.Palette = o.Palette
	}
	if o.Shape != "" {
		c.Shape = o.Shape
	}
	return c
}

type state struct {
	OutDir    string            `json:"outDir,omitempty"`
	LightBack bool              `json:"lightBack,omitempty"`
	Choices   map[string]Choice `json:"choices,omitempty"`
	Rules     Choice            `json:"rules,omitempty"`
	// Scale is the symbols' size, 1 BeautySolar's; 0 reads as 1.
	Scale float64 `json:"scale,omitempty"`
	// Theme and Theme2 are the icon themes the apps' icons are looked for
	// in first, by folder.
	Theme         string `json:"theme,omitempty"`
	Theme2        string `json:"theme2,omitempty"`
	WindowButtons string `json:"windowButtons,omitempty"`
}

func (st *state) scale() float64 {
	if st.Scale <= 0 {
		return 1
	}
	return st.Scale
}

// item is an app without an icon of BeautySolar's, and the icon made for it.
type item struct {
	app *bb.App
	// sample marks the apps the start screen tries the rules on.
	sample bool
	dead   atomic.Bool

	mu      sync.Mutex
	img     *image.NRGBA // the app's icon, 512 px
	profile *bb.Profile  // its symbol
	own     *image.NRGBA // the app's icon in its colors
	ownPath string
	tint    bb.Tint
	loadErr string
	src     source

	// Bitmaps, set on the main thread.
	ready   bool
	thumb   *ui.Bitmap    // the icon as the choice makes it
	options [2]*ui.Bitmap // as a symbol, in its colors
	shape   bb.Shape      // the shape it was drawn with
	palette string        // the palette it was drawn with
	orig    *ui.Bitmap
	gen     atomic.Int64
}

// source is the icon a choice takes the symbol from: from the app, or a
// theme.
type source struct {
	key       string
	mono      *bb.Profile
	color     *image.NRGBA
	colorPath string
}

// App is Beauty BlackBird.
type App struct {
	win    *mygo.Window
	square bool

	st       state
	idx      bb.IconIndex
	base     string // BeautySolar's folder
	palettes []bb.Palette
	items    []*item
	bySlug   map[string]*item
	covered  int // the apps BeautySolar draws
	byPath   int // the apps whose icon is a file, for later

	loading bool
	loaded  atomic.Int32
	sel     int
	grid    ui.GridState
	query   string
	toast   string
	themes  []bb.Theme
	rescan  bool

	// the start screen: open, the settings it opened with, and whether
	// Applica clears the choices made by hand
	startOpen    bool
	draft        *state
	resetChoices bool

	// the settings window
	setWin    *mygo.Window
	setSquare bool
	setPage   string
	setScroll map[string]*ui.ScrollState

	exporting atomic.Bool
	exported  atomic.Int32
	exportN   int
	exportErr string

	work chan func()
	// post, in tests, takes what update runs on the main thread
	post func(func())
}

func newApp() *App {
	a := &App{sel: -1, bySlug: map[string]*item{}, work: make(chan func(), 4096)}
	a.load()
	// Six at most: each analyzes an icon in pictures of many megabytes.
	for range min(6, max(2, runtime.NumCPU()-1)) {
		go func() {
			for fn := range a.work {
				fn()
			}
		}()
	}
	return a
}

func configDir() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(d, "sic-blackbird")
}

func (a *App) load() {
	data, err := os.ReadFile(filepath.Join(configDir(), "state.json"))
	if err == nil {
		_ = json.Unmarshal(data, &a.st)
	}
	if a.st.Choices == nil {
		a.st.Choices = map[string]Choice{}
	}
	if a.st.OutDir == "" {
		a.st.OutDir = defaultOutDir()
	}
}

func (a *App) save() {
	_ = os.MkdirAll(configDir(), 0o755)
	data, _ := json.MarshalIndent(a.st, "", " ")
	_ = os.WriteFile(filepath.Join(configDir(), "state.json"), data, 0o644)
}

// defaultOutDir is the user's icons folder, where the theme shows among
// the system's.
func defaultOutDir() string {
	d := os.Getenv("XDG_DATA_HOME")
	if d == "" {
		d = filepath.Join(os.Getenv("HOME"), ".local", "share")
	}
	return filepath.Join(d, "icons")
}

func (a *App) update(fn func()) {
	switch {
	case a.post != nil:
		a.post(fn)
	case a.win != nil:
		a.win.Update(func() {
			fn()
			if a.setWin != nil {
				a.setWin.Invalidate()
			}
		})
	}
}

// themePrefs are the icon themes chosen to look for the apps' icons in
// first.
func (a *App) themePrefs() bb.Themes {
	var t bb.Themes
	for _, th := range []string{a.st.Theme, a.st.Theme2} {
		if th != "" {
			t = append(t, th)
		}
	}
	return t
}

// scan finds the apps BeautySolar lacks and draws their icons, in the
// background; again, as the themes change, keeping the selection.
func (a *App) scan() {
	if a.loading {
		a.rescan = true
		return
	}
	a.loading = true
	prefs := a.themePrefs()
	keep := ""
	if it := a.selected(); it != nil {
		keep = it.app.Slug
	}
	go func() {
		idx := bb.IndexIcons()
		base := bb.BaseDir()
		palettes := bb.Palettes(base)
		themes := bb.ListThemes()
		var items []*item
		covered, byPath := 0, 0
		for _, ap := range bb.ListApps(idx, prefs) {
			switch {
			case strings.HasPrefix(ap.Icon, "/"):
				byPath++
			case idx.HasIcon(bb.IconName(ap), bb.Base):
				covered++
			default:
				items = append(items, &item{app: ap})
			}
		}
		for i := range min(4, len(items)) {
			items[i].sample = true
		}
		a.update(func() {
			for _, it := range a.items {
				it.dead.Store(true)
			}
			a.idx, a.base, a.palettes, a.themes = idx, base, palettes, themes
			a.items, a.covered, a.byPath = items, covered, byPath
			a.bySlug = map[string]*item{}
			a.sel = -1
			for i, it := range items {
				a.bySlug[it.app.Slug] = it
				if it.app.Slug == keep {
					a.sel = i
				}
			}
			a.loading = false
			a.loaded.Store(0)
			if a.sel < 0 && len(items) > 0 {
				a.sel = 0
			}
			for _, it := range items {
				a.refresh(it, true)
			}
			if a.rescan {
				// The themes changed as it looked.
				a.rescan = false
				a.scan()
			}
		})
	}()
}

// choiceFor is how an app's icon is drawn: the rules, with its own
// choices over them; for none, the rules.
func (a *App) choiceFor(it *item) Choice {
	ch := Choice{Mode: ModeSymbol}.over(a.st.Rules)
	if it != nil {
		ch = ch.over(a.st.Choices[it.app.Slug])
	}
	for _, f := range []*string{&ch.Theme, &ch.Palette, &ch.Shape} {
		if *f == autoKey {
			*f = ""
		}
	}
	return ch
}

// own is the choice made for one app, or the rules for none.
func (a *App) own(it *item) Choice {
	if it == nil {
		return a.st.Rules
	}
	return a.st.Choices[it.app.Slug]
}

// setOwn changes the choice made for one app, or the rules for none, and
// draws again what it changes.
func (a *App) setOwn(it *item, ch Choice) {
	if it == nil {
		a.st.Rules = ch
		a.changed()
		a.refreshAll()
		return
	}
	if ch == (Choice{}) {
		delete(a.st.Choices, it.app.Slug)
	} else {
		a.st.Choices[it.app.Slug] = ch
	}
	a.changed()
	a.refresh(it, false)
}

// followsRules tells that an app has no choice of its own.
func (a *App) followsRules(it *item) bool { return a.st.Choices[it.app.Slug] == (Choice{}) }

// paletteFor is the palette a choice draws an app with.
func (a *App) paletteFor(ch Choice, tint bb.Tint) bb.Palette {
	if ch.Palette != "" {
		if p, ok := bb.ParsePalette(ch.Palette); ok {
			return p
		}
	}
	return bb.Nearest(a.palettes, tint.Hue)
}

func shapeOf(key string, m *bb.Mask) bb.Shape {
	switch key {
	case ShapeCircle:
		return bb.ShapeCircle
	case ShapeRound:
		return bb.ShapeRound
	case ShapeNone:
		return bb.ShapeNone
	}
	return bb.AutoShape(m)
}

// refresh draws an app's icon again, in the background; first loads its
// icon as well.
func (a *App) refresh(it *item, first bool) {
	gen := it.gen.Add(1)
	ch := a.choiceFor(it)
	idx, sc, palettes := a.idx, a.st.scale(), a.palettes
	a.work <- func() {
		if it.gen.Load() != gen || it.dead.Load() {
			return
		}
		it.mu.Lock()
		defer it.mu.Unlock()
		loadItem(it)
		if it.img == nil {
			a.update(func() {
				it.ready = true
				if first && !it.dead.Load() {
					a.loaded.Add(1)
				}
			})
			return
		}
		prepareSource(it, ch.Theme, idx)
		pal := bb.Nearest(palettes, it.tint.Hue)
		if p, ok := bb.ParsePalette(ch.Palette); ok && ch.Palette != "" {
			pal = p
		}
		shape := shapeOf(ch.Shape, it.src.mono.Mask)
		sym := bb.Icon{Mask: it.src.mono.Mask, Palette: pal, Shape: shape, Scale: sc}
		col := bb.Icon{Color: it.src.color, Palette: pal, Scale: sc}
		opts := [2]image.Image{sym.Render(128), col.Render(128)}
		chosen := sym
		if ch.Mode == ModeColor {
			chosen = col
		}
		thumb := chosen.Render(192)
		orig := it.own
		a.update(func() {
			if it.gen.Load() != gen {
				return
			}
			for i := range opts {
				it.options[i] = ui.NewBitmap(opts[i])
			}
			it.thumb = ui.NewBitmap(thumb)
			it.shape, it.palette = shape, pal.Key()
			if it.orig == nil {
				it.orig = ui.NewBitmap(orig)
			}
			if first && !it.ready && !it.dead.Load() {
				a.loaded.Add(1)
			}
			it.ready = true
		})
	}
}

// loadItem reads an app's icon once: its symbol, and it in its colors.
// Called with it.mu held.
func loadItem(it *item) {
	if it.img != nil || it.loadErr != "" {
		return
	}
	if it.app.Source == "" {
		it.loadErr = "nessuna icona installata"
		return
	}
	img, err := bb.Load(it.app.Source, 512)
	if err != nil {
		it.loadErr = err.Error()
		return
	}
	it.img = img
	it.profile = bb.Extract(img, it.app.Symbolic, bb.MethodAuto)
	it.own, it.ownPath = img, it.app.Source
	if it.app.Symbolic && it.app.ColorSource != "" {
		if c, err := bb.Load(it.app.ColorSource, 512); err == nil {
			it.own, it.ownPath = c, it.app.ColorSource
		}
	}
	it.tint = bb.TintOf(it.own, it.app.Slug)
}

// prepareSource finds and loads the icon a choice takes from theme, if it
// is not loaded already: the theme's monochrome, else the profile of its
// icon in colors, and its icon in colors; what the theme lacks, the
// app's. Called with it.mu held.
func prepareSource(it *item, theme string, idx bb.IconIndex) {
	if it.src.key == theme && it.src.mono != nil {
		return
	}
	it.src = source{key: theme, mono: it.profile, color: it.own, colorPath: it.ownPath}
	name := bb.IconName(it.app)
	if theme == "" || name == "" {
		return
	}
	var col *image.NRGBA
	if p := idx.InTheme(name, theme); p != "" {
		if img, err := bb.Load(p, 512); err == nil {
			col = img
			it.src.color, it.src.colorPath = img, p
		}
	}
	if p := idx.InTheme(name+"-symbolic", theme); p != "" {
		if img, err := bb.Load(p, 512); err == nil {
			it.src.mono = bb.Extract(img, true, bb.MethodAuto)
			return
		}
	}
	if col != nil {
		it.src.mono = bb.Extract(col, false, bb.MethodAuto)
	}
}

// refreshAll draws every icon again; while the start screen is open, only
// the ones it shows.
func (a *App) refreshAll() {
	for _, it := range a.items {
		if a.draft == nil || it.sample {
			a.refresh(it, false)
		}
	}
}

// samples are the apps the start screen tries the rules on.
func (a *App) samples() []*item {
	var out []*item
	for _, it := range a.items {
		if it.sample {
			out = append(out, it)
		}
	}
	return out
}

// generate writes the icons into the theme: all anew, or one app's.
func (a *App) generate(only *item) {
	if a.exporting.Load() {
		return
	}
	if a.base == "" {
		a.toast = "BeautySolar non è installato: Beauty BlackBird lo completa, non lo sostituisce."
		return
	}
	items := a.items
	if only != nil {
		items = []*item{only}
	}
	dir := a.st.OutDir
	if err := bb.BeginTheme(dir, only == nil); err != nil {
		a.toast = "Non riesco a scrivere il tema: " + err.Error()
		return
	}
	a.exporting.Store(true)
	a.exported.Store(0)
	a.exportN = len(items)
	a.exportErr = ""
	var wg sync.WaitGroup
	var errMu sync.Mutex
	for _, it := range items {
		ch := a.choiceFor(it)
		idx, sc, palettes := a.idx, a.st.scale(), a.palettes
		wg.Add(1)
		a.work <- func() {
			defer wg.Done()
			defer func() { a.exported.Add(1); a.update(func() {}) }()
			it.mu.Lock()
			defer it.mu.Unlock()
			loadItem(it)
			if it.img == nil {
				return
			}
			prepareSource(it, ch.Theme, idx)
			pal := bb.Nearest(palettes, it.tint.Hue)
			if p, ok := bb.ParsePalette(ch.Palette); ok && ch.Palette != "" {
				pal = p
			}
			ic := bb.Icon{Mask: it.src.mono.Mask, Palette: pal, Shape: shapeOf(ch.Shape, it.src.mono.Mask), Scale: sc}
			if ch.Mode == ModeColor {
				// Sharper, for the SVG's embedded picture.
				big := it.src.color
				if it.src.colorPath != "" {
					if img, err := bb.Load(it.src.colorPath, 384); err == nil {
						big = img
					}
				}
				ic = bb.Icon{Color: big, Palette: pal, Scale: sc}
			}
			data, err := ic.SVG(it.app.Name)
			if err == nil {
				err = bb.WriteIcon(dir, bb.IconName(it.app), data)
			}
			if err != nil {
				errMu.Lock()
				a.exportErr = it.app.Name + ": " + err.Error()
				errMu.Unlock()
			}
		}
	}
	go func() {
		wg.Wait()
		a.update(func() {
			a.exporting.Store(false)
			where := bb.ThemeName + ", in " + homeShort(dir)
			switch {
			case a.exportErr != "":
				a.toast = "Generazione con errori: " + a.exportErr
			case only != nil:
				a.toast = only.app.Name + " generata nel tema " + where
			default:
				a.toast = itoa(a.exportN) + " icone generate nel tema " + where
			}
		})
	}()
}

func itoa(n int) string { return strconv.Itoa(n) }

// themeChoices are the icon themes by the names the selects show, with
// their folders.
func (a *App) themeChoices() (names []string, byDir, dirOf map[string]string) {
	byDir, dirOf = map[string]string{}, map[string]string{}
	count := map[string]int{}
	for _, th := range a.themes {
		count[th.Name]++
	}
	for _, th := range a.themes {
		n := th.Name
		if count[n] > 1 {
			n += " (" + th.Dir + ")"
		}
		names = append(names, n)
		byDir[th.Dir] = n
		dirOf[n] = th.Dir
	}
	return
}

// monoMethod is how the source's symbol was found.
func (s source) monoMethod() bb.Method {
	if s.mono == nil {
		return bb.MethodAuto
	}
	return s.mono.Method
}
