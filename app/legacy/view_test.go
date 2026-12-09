//go:build ignore

package main

import (
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"blackbird/internal/bb"
)

// TestSnapshots drives the window headless, with every installed app, and
// draws it into $SNAP_OUT; it generates the theme into a folder of its own.
func TestSnapshots(t *testing.T) {
	out := os.Getenv("SNAP_OUT")
	if out == "" {
		t.Skip("SNAP_OUT not set")
	}
	// The test's own settings, not the user's.
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	var mu sync.Mutex
	var pending []func()
	a := newApp()
	a.post = func(fn func()) { mu.Lock(); pending = append(pending, fn); mu.Unlock() }
	drain := func() {
		mu.Lock()
		fns := pending
		pending = nil
		mu.Unlock()
		for _, fn := range fns {
			fn()
		}
	}
	tt := ui.NewTester(a.view, 1180, 1400)
	tt.SetDark(true)
	a.openStart(false)
	a.scan()
	deadline := time.Now().Add(5 * time.Minute)
	for time.Now().Before(deadline) {
		drain()
		if !a.loading && len(a.items) > 0 && int(a.loaded.Load()) >= len(a.items) {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Logf("%d apps without an icon, %d covered, %d by path, %d palettes", len(a.items), a.covered, a.byPath, len(a.palettes))
	settle := func() {
		for range 40 {
			time.Sleep(100 * time.Millisecond)
			drain()
		}
		tt.Advance(time.Second)
		tt.Frame()
	}
	shot := func(name string) {
		settle()
		f, _ := os.Create(filepath.Join(out, name+".png"))
		png.Encode(f, tt.Image())
		f.Close()
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(label, ": ", err)
		}
		settle()
	}

	// The start screen: the rules, tried on the samples. No app selected,
	// so that the labels are the screen's alone.
	a.sel = -1
	shot("start")
	click("Quadrato")
	click("A colori")
	if a.st.Rules.Mode != ModeColor || a.st.Rules.Shape != ShapeRound {
		t.Fatalf("rules: %+v", a.st.Rules)
	}
	shot("start-color")
	click("Simbolo a gradiente")
	click("Da un set di icone")
	if a.st.Rules.Theme == "" {
		t.Fatalf("rules: %+v", a.st.Rules)
	}
	shot("start-set")
	click("Icona originale")
	click("Automatico")
	click("Applica")
	if a.startOpen || a.st.Rules != (Choice{Mode: ModeSymbol}) {
		t.Fatalf("after Applica: open %v, rules %+v", a.startOpen, a.st.Rules)
	}
	// A tall window: the panel shows all its controls.
	shot("grid-dark")

	// One app: its own choices over the rules.
	a.sel = 0
	it := a.items[0]
	settle()
	click("Da un set di icone")
	if a.st.Choices[it.app.Slug].Theme == "" {
		t.Fatalf("%s: %+v", it.app.Slug, a.st.Choices[it.app.Slug])
	}
	shot("app-set")
	click("Nessuno")
	shot("app-noshape")
	a.st.LightBack = true
	shot("grid-light")
	a.st.LightBack = false
	click("Ripristina")
	if !a.followsRules(it) {
		t.Fatalf("Ripristina: %+v", a.st.Choices[it.app.Slug])
	}

	// Resetta: Esc puts the rules back.
	a.sel = -1
	click("Resetta")
	if !a.startOpen {
		t.Fatal("Resetta did not open the start screen")
	}
	click("Cerchio")
	tt.Key(0, ui.KeyEscape)
	settle()
	if a.startOpen || a.st.Rules.Shape != "" {
		t.Fatalf("Esc: open %v, rules %+v", a.startOpen, a.st.Rules)
	}

	a.sel = 0

	// The theme, into a folder of the test's.
	a.st.OutDir = filepath.Join(out, "icons")
	a.generate(nil)
	for a.exporting.Load() {
		time.Sleep(50 * time.Millisecond)
		drain()
	}
	drain()
	t.Log(a.toast)
	ents, _ := os.ReadDir(filepath.Join(a.st.OutDir, bb.ThemeDir, "apps", "scalable"))
	if len(ents) == 0 {
		t.Fatal("no icon generated")
	}
	if _, err := os.Stat(filepath.Join(a.st.OutDir, bb.ThemeDir, "index.theme")); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d icons generated", len(ents))

	// The settings window.
	st := ui.NewTester(a.settingsView, 860, 640)
	st.SetDark(true)
	sshot := func(name string) {
		settle()
		st.Advance(time.Second)
		st.Frame()
		f, _ := os.Create(filepath.Join(out, name+".png"))
		png.Encode(f, st.Image())
		f.Close()
	}
	sshot("settings-general")
	if err := st.Click("Aspetto"); err != nil {
		t.Fatal(err)
	}
	if err := st.Click("XL"); err != nil {
		t.Fatal(err)
	}
	if a.controlScale() != 1.5 {
		t.Errorf("window buttons %q", a.st.WindowButtons)
	}
	sshot("settings-appearance")
	if err := st.Click("Informazioni"); err != nil {
		t.Fatal(err)
	}
	sshot("settings-about")
}
