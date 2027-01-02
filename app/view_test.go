package main

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
)

// TestSnapshots drives the window headless with the installed sets, draws
// it into $SNAP_OUT, and writes a pack into a folder of its own.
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
	a.setupMain()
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
	tt := ui.NewTester(a.view, 1280, 900)
	tt.SetDark(true)
	a.scan()
	for deadline := time.Now().Add(2 * time.Minute); time.Now().Before(deadline) && (a.loading || a.res[0] == nil); time.Sleep(50 * time.Millisecond) {
		drain()
	}
	t.Logf("%d sets", len(a.sets))
	settle := func() {
		for range 20 {
			time.Sleep(50 * time.Millisecond)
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

	shot("start")
	// A recipe: apps from Papirus then Breeze, folders from BeautySolar,
	// actions from Klassy.
	a.addSet("apps", "breeze")
	a.addSet("apps", "papirus")
	settle()
	click("Più su")
	if got := a.ctxSets("apps"); !slices.Equal(got, []string{"papirus", "breeze"}) {
		t.Fatalf("apps: %v", got)
	}
	a.addSet("places", "beautysolar")
	settle()
	click("Azioni")
	click("Aggiungi a Azioni")
	click("Aggiungi Klassy")
	if got := a.ctxSets("actions"); !slices.Equal(got, []string{"klassy"}) {
		t.Fatalf("actions: %v", got)
	}
	click("App")
	shot("apps-dark")
	// The bird collapses the sidebar and expands it.
	click("Riduci la barra laterale")
	if !a.kapp.Sidebar.Collapsed {
		t.Fatal("the bird did not collapse the sidebar")
	}
	shot("apps-collapsed-dark")
	click("Estendi la barra laterale")
	if a.kapp.Sidebar.Collapsed {
		t.Fatal("the bird did not expand the sidebar")
	}
	click("Cartelle")
	shot("places-dark")
	a.query, a.sel, a.infoOpen = "folder", "folder", true
	shot("places-folder-dark")
	// One icon from a set of its own, then back to the order.
	click("Alternativa Adwaita")
	if a.st.Recipe.Overrides["places/folder"] != "adwaita" {
		t.Fatalf("overrides: %v", a.st.Recipe.Overrides)
	}
	a.infoOpen = false
	a.query = ""
	settle()
	click("Scelte a mano · 1")
	if v := a.visible(); len(v) != 1 || v[0].Name != "folder" || !v[0].Chosen || v[0].Set.Key != "adwaita" {
		t.Fatalf("chosen: %v", v)
	}
	a.infoOpen = true
	shot("places-chosen-dark")
	click("Ripristina")
	if len(a.st.Recipe.Overrides) != 0 {
		t.Fatalf("Ripristina: %v", a.st.Recipe.Overrides)
	}
	a.filter = ""
	click("App")
	click("App installate")
	t.Logf("installed apps' icons: %d of %d", len(a.visible()), len(a.res[1].Picks["apps"]))
	shot("apps-installed-dark")
	a.filter = ""
	click("Cartelle")
	a.st.Dark = false
	shot("places-light")
	click("Azioni")
	shot("actions-light")
	a.query = "document"
	shot("actions-search-light")
	a.query = ""
	a.st.Dark = true

	// The pack, into a folder of the test's.
	for a.size < 0 {
		time.Sleep(50 * time.Millisecond)
		drain()
	}
	t.Logf("pack: %s", mb(a.size))
	a.st.OutDir = filepath.Join(out, "packs")
	// The packs weigh hundreds of megabytes: gone after the test.
	t.Cleanup(func() { os.RemoveAll(filepath.Join(out, "packs")) })
	a.generate()
	for a.generating.Load() {
		time.Sleep(50 * time.Millisecond)
		drain()
	}
	drain()
	t.Log(a.toast)
	for _, dark := range []bool{false, true} {
		dir := a.st.Recipe.PackDir(a.st.OutDir, dark)
		if b := filepath.Base(dir); b != "BlackBird-Light" && b != "BlackBird-Dark" {
			t.Errorf("pack folder %s", b)
		}
		if _, err := os.Stat(filepath.Join(dir, "index.theme")); err != nil {
			t.Fatal(err)
		}
	}

	// The settings: BlackBird's Generale, as kiriGO's window shows it (its
	// Aspetto and Informazioni are kiriGO's own).
	k := &kirigo.App{AppID: appID}
	k.Pages.Push(&kirigo.Page{Key: "general", Title: "Generale", Content: a.generalSection})
	st := ui.NewTester(k.View, 860, 640)
	st.SetDark(true)
	settle()
	st.Advance(time.Second)
	st.Frame()
	f, _ := os.Create(filepath.Join(out, "settings-general.png"))
	png.Encode(f, st.Image())
	f.Close()
}
