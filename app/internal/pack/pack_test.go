package pack

import (
	"os"
	"testing"
)

func TestSets(t *testing.T) {
	sets := LoadSets(LoadThemes())
	for _, s := range sets {
		t.Logf("%-28s %-26s light=%-28s dark=%-28s darkOnly=%v", s.Key, s.Name, s.Light.Dir, s.Dark.Dir, s.DarkOnly)
	}
}

// TestPack makes a pack into $PACK_OUT: apps from Papirus then Breeze,
// actions from Klassy, places from BeautySolar, the rest Breeze's.
func TestPack(t *testing.T) {
	out := os.Getenv("PACK_OUT")
	if out == "" {
		t.Skip("PACK_OUT not set")
	}
	by := map[string]*Set{}
	for _, s := range LoadSets(LoadThemes()) {
		by[s.Key] = s
	}
	r := Recipe{Name: "Prova Mista", Contexts: map[string][]string{
		"apps": {"papirus", "breeze"}, "actions": {"klassy"}, "places": {"beautysolar"},
	}}
	for _, dark := range []bool{false, true} {
		res := r.Resolve(by, dark)
		for _, c := range Contexts {
			t.Logf("dark %v %-10s copied %5d of %5d", dark, c, res.Copied(c), len(res.Picks[c]))
		}
		t.Logf("conflicts: %d", len(res.Conflicts))
		p := r.Plan(res, out)
		t.Logf("%s: %d files, %.1f MB", p.Name, p.Files, float64(p.Bytes)/1e6)
		if err := p.Write(nil); err != nil {
			t.Fatal(err)
		}
	}
}
