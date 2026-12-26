package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"

	"blackbird/internal/pack"
)

type state struct {
	OutDir string `json:"outDir,omitempty"`
	// Dark shows the dark variant of the pack, else the light one.
	Dark          bool        `json:"dark,omitempty"`
	Recipe        pack.Recipe `json:"recipe"`
	WindowButtons string      `json:"windowButtons,omitempty"` // no longer used: kiriGO's buttons follow chiyukiappsrc
	// Style is the kiriGO style of the windows ("breeze", "darkly", "aurora"),
	// "" the user's (chiyukiappsrc, else the one like Plasma's).
	Style string `json:"style,omitempty"`
}

// App is BlackBird Beauty.
type App struct {
	win *mygo.Window
	// kapp is the main window's kiriGO app: the categories in its drawer,
	// ctxPage the category's icons.
	kapp    kirigo.App
	ctxPage *kirigo.Page

	st    state
	sets  []*pack.Set
	byKey map[string]*pack.Set
	// res are the recipe resolved, light and dark.
	res [2]*pack.Resolution

	loading bool
	ctx     string // the context shown
	query   string
	// filter keeps some of the context's icons: "" all, "chosen" those
	// chosen by hand, "apps" those the menu's apps ask for, "conflicts"
	// those two contexts give.
	filter   string
	appIcons map[string]bool
	// addOpen is the context whose list of sets to add is open.
	addOpen string
	// infoOpen shows the selected icon's details.
	infoOpen bool
	sel      string // the icon selected, by name
	grid     ui.GridState
	toast    string
	thumbs   map[string]any // a file's preview: *ui.SVG, *ui.Bitmap or nil

	// the settings window
	setWin   *mygo.Window
	kset     kirigo.App
	setPageK *kirigo.Page
	setPage  string

	// size is what the pack weighs, light and dark, worked out in the
	// background as the recipe changes; sizeGen tells the latest.
	size    int64
	sizeGen atomic.Int64

	generating atomic.Bool
	done       atomic.Int32
	total      atomic.Int32
	genStep    string

	// menu is the app's menu, which kiriGO publishes in Plasma's Global Menu.
	menu *mygo.Menu

	// post, in tests, takes what update runs on the main thread
	post func(func())
}

func newApp() *App {
	a := &App{ctx: "apps", byKey: map[string]*pack.Set{}, thumbs: map[string]any{}}
	a.load()
	return a
}

func configDir() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(d, "sic-blackbird-beauty")
}

func (a *App) load() {
	data, err := os.ReadFile(filepath.Join(configDir(), "state.json"))
	if err == nil {
		_ = json.Unmarshal(data, &a.st)
	}
	r := &a.st.Recipe
	if r.Name == "" {
		r.Name = "BlackBird Beauty"
	}
	if r.Contexts == nil {
		r.Contexts = map[string][]string{}
	}
	if r.Overrides == nil {
		r.Overrides = map[string]string{}
	}
	if a.st.OutDir == "" {
		a.st.OutDir = defaultOutDir()
	}
	a.st.Dark = a.st.Dark || err != nil
}

func (a *App) save() {
	_ = os.MkdirAll(configDir(), 0o755)
	data, _ := json.MarshalIndent(a.st, "", " ")
	_ = os.WriteFile(filepath.Join(configDir(), "state.json"), data, 0o644)
}

// defaultOutDir is the user's icons folder, where the packs show among the
// system's themes.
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

// scan reads the installed icon themes, in the background.
func (a *App) scan() {
	if a.loading {
		return
	}
	a.loading = true
	go func() {
		sets := pack.LoadSets(pack.LoadThemes())
		appIcons := pack.AppIcons()
		by := map[string]*pack.Set{}
		for _, s := range sets {
			by[s.Key] = s
		}
		// Read the sets' icons in the background, so that the views are
		// quick.
		for _, s := range sets {
			for _, t := range s.Variants {
				t.Icons("apps")
			}
		}
		a.update(func() {
			a.sets, a.byKey, a.appIcons = sets, by, appIcons
			a.thumbs = map[string]any{}
			a.loading = false
			a.resolve()
		})
	}()
}

// resolve works out the pack again, as the recipe changes, and what it
// weighs, in the background.
func (a *App) resolve() {
	for i := range a.res {
		a.res[i] = a.st.Recipe.Resolve(a.byKey, i == 1)
	}
	gen := a.sizeGen.Add(1)
	a.size = -1
	res, r, out := a.res, a.st.Recipe, a.st.OutDir
	go func() {
		var total int64
		for _, x := range res {
			total += r.Plan(x, out).Bytes
		}
		a.update(func() {
			if a.sizeGen.Load() == gen {
				a.size = total
			}
		})
	}()
}

// variant is the pack shown: 0 light, 1 dark.
func (a *App) variant() int {
	if a.st.Dark {
		return 1
	}
	return 0
}

// changed saves the recipe and works out the pack again.
func (a *App) changed() {
	a.save()
	a.resolve()
	if a.win != nil {
		a.win.Invalidate()
	}
	if a.setWin != nil {
		a.setWin.Invalidate()
	}
}

// ctxSets are the sets a context takes its icons from, in order.
func (a *App) ctxSets(ctx string) []string { return a.st.Recipe.Contexts[ctx] }

func (a *App) setCtxSets(ctx string, keys []string) {
	if len(keys) == 0 {
		delete(a.st.Recipe.Contexts, ctx)
	} else {
		a.st.Recipe.Contexts[ctx] = keys
	}
	a.changed()
}

func (a *App) addSet(ctx, key string) {
	keys := a.ctxSets(ctx)
	if !slices.Contains(keys, key) {
		a.setCtxSets(ctx, append(slices.Clone(keys), key))
	}
}

func (a *App) moveSet(ctx string, i, d int) {
	keys := slices.Clone(a.ctxSets(ctx))
	j := i + d
	if j < 0 || j >= len(keys) {
		return
	}
	keys[i], keys[j] = keys[j], keys[i]
	a.setCtxSets(ctx, keys)
}

func (a *App) removeSet(ctx string, i int) {
	keys := slices.Clone(a.ctxSets(ctx))
	a.setCtxSets(ctx, slices.Delete(keys, i, i+1))
}

// plans are what generating writes, light and dark.
func (a *App) plans() [2]*pack.Plan {
	var ps [2]*pack.Plan
	for i, res := range a.res {
		if res != nil {
			ps[i] = a.st.Recipe.Plan(res, a.st.OutDir)
		}
	}
	return ps
}

// generate writes the pack, light and dark, in the background.
func (a *App) generate() {
	if a.generating.Load() || a.res[0] == nil {
		return
	}
	ps := a.plans()
	a.generating.Store(true)
	a.done.Store(0)
	a.total.Store(0)
	go func() {
		var err error
		for i, p := range ps {
			a.update(func() { a.genStep = []string{"chiaro", "scuro"}[i] })
			err = p.Write(func(done, total int) {
				a.done.Store(int32(done))
				a.total.Store(int32(total))
				a.update(func() {})
			})
			if err != nil {
				break
			}
		}
		a.update(func() {
			a.generating.Store(false)
			if err != nil {
				a.toast = "Non riesco a generare il pacchetto: " + err.Error()
				return
			}
			a.toast = ps[0].Name + " e " + ps[1].Name + " generati in " + homeShort(a.st.OutDir)
		})
	}()
}

// fetchSets opens KDE's window to download icon themes; as it closes, the
// sets are read again.
func (a *App) fetchSets() {
	cmd := exec.Command("knewstuff-dialog6", "icons.knsrc")
	if err := cmd.Start(); err != nil {
		a.toast = "Non riesco ad aprire la finestra di KDE: scarica i set da Impostazioni di sistema → Colori e temi → Icone."
		return
	}
	go func() {
		_ = cmd.Wait()
		a.update(func() { a.scan() })
	}()
}

// useDark tells that the system's colors are dark: the pack's variant to
// use.
func useDark() bool {
	out, err := exec.Command("kreadconfig6", "--file", "kdeglobals", "--group", "General", "--key", "ColorScheme").Output()
	return err == nil && containsFold(string(out), "dark")
}

// usePack makes a variant of the pack the system's icon theme, through
// Plasma's own tool.
func (a *App) usePack(dark bool) {
	dir := a.st.Recipe.PackDir(a.st.OutDir, dark)
	if _, err := os.Stat(filepath.Join(dir, "index.theme")); err != nil {
		a.toast = "Prima genera il pacchetto: non c'è ancora."
		return
	}
	if err := exec.Command("/usr/libexec/plasma-changeicons", filepath.Base(dir)).Run(); err != nil {
		a.toast = "Non riesco a cambiare il tema di icone: sceglilo in Impostazioni di sistema → Colori e temi → Icone."
		return
	}
	a.toast = a.st.Recipe.PackName(dark) + " è ora il tema di icone del sistema."
}

func itoa(n int) string { return strconv.Itoa(n) }

// mb writes a size in megabytes.
func mb(b int64) string {
	if b < 1e6 {
		return strconv.FormatInt(b/1000, 10) + " kB"
	}
	return strconv.FormatFloat(float64(b)/1e6, 'f', 0, 64) + " MB"
}

func containsFold(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}

// choose takes one icon from a set of its own; the set the order gives it
// anyway takes the choice away.
func (a *App) choose(ctx, name, key string) {
	r := &a.st.Recipe
	k := pack.OverrideKey(ctx, name)
	if n := r.Natural(a.byKey, ctx, name, a.st.Dark); n != nil && n.Key == key {
		delete(r.Overrides, k)
	} else {
		r.Overrides[k] = key
	}
	a.changed()
}

// unchoose gives one icon back to the order of its context's sets.
func (a *App) unchoose(ctx, name string) {
	delete(a.st.Recipe.Overrides, pack.OverrideKey(ctx, name))
	a.changed()
}

// chosenIn counts the icons chosen by hand in a context.
func (a *App) chosenIn(ctx string) int {
	n := 0
	for k := range a.st.Recipe.Overrides {
		if strings.HasPrefix(k, ctx+"/") {
			n++
		}
	}
	return n
}
