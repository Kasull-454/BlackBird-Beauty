// Package gem makes Moissanite's gem icons: it finds the installed apps and
// their icons, draws out of an icon a one-color profile, and sets a profile,
// or the icon in its colors, into the radiant-cut gem, dark (Chiyuki) and
// light (radiant).
package bb

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// App is an application of the menu: a desktop entry KDE shows.
type App struct {
	Slug    string
	Name    string
	Icon    string // the entry's Icon key
	Desktop string // the entry's file
	// Source is the icon file the gem is made from, Symbolic tells that it
	// is the app's own one-color icon.
	Source   string
	Symbolic bool
	// ColorSource is the icon in its colors, for an app whose Source is
	// its monochrome: where the BeautySolar preset takes its hue.
	ColorSource string
}

func home() string {
	h, _ := os.UserHomeDir()
	return h
}

func desktopDirs() []string {
	h := home()
	return []string{"/usr/share/applications", h + "/.local/share/applications",
		"/var/lib/flatpak/exports/share/applications", h + "/.local/share/flatpak/exports/share/applications"}
}

func iconRoots() []string {
	h := home()
	return []string{"/usr/share/icons", h + "/.local/share/icons", "/var/lib/flatpak/exports/share/icons",
		h + "/.local/share/flatpak/exports/share/icons", h + "/.icons", "/usr/share/pixmaps"}
}

// ownDirs hold the icons apps install, and the desktops' own themes: an
// icon anywhere else is a theme's that redraws the apps, used only when the
// app's own icon is missing, unless the settings choose that theme.
var ownDirs = []string{"/hicolor/", "/pixmaps/", "/breeze/", "/breeze-dark/", "/Adwaita/", "/AdwaitaLegacy/"}

func isRestyled(p string) bool {
	for _, d := range ownDirs {
		if strings.Contains(p, d) {
			return false
		}
	}
	// A picture at an icon folder's top is an app's own.
	dir := filepath.Dir(p)
	for _, r := range iconRoots() {
		if dir == r {
			return false
		}
	}
	return true
}

var slugStrip = regexp.MustCompile(`\(on [^)]*\)`)
var slugNon = regexp.MustCompile(`[^a-z0-9]+`)

// Slugify is a name made fit for a file name.
func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(slugStrip.ReplaceAllString(s, "")))
	s = strings.Trim(slugNon.ReplaceAllString(s, "-"), "-")
	if s == "" {
		return "app"
	}
	return s
}

func readEntry(path string) map[string]string { return readSection(path, "[Desktop Entry]") }

// readSection reads the keys of a section of an ini-like file.
func readSection(path, section string) map[string]string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	kv := map[string]string{}
	in := false
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			in = line == section
			continue
		}
		if !in || line == "" || line[0] == '#' {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		if _, seen := kv[k]; !seen {
			kv[k] = strings.TrimSpace(v)
		}
	}
	return kv
}

// IconIndex maps an icon's name to the files that draw it.
type IconIndex map[string][]string

// IndexIcons walks the icon themes and the pixmaps.
func IndexIcons() IconIndex {
	idx := IconIndex{}
	for _, r := range iconRoots() {
		walk(r, func(p string) {
			if isOwnExport(p) {
				return
			}
			ext := filepath.Ext(p)
			switch ext {
			case ".svg", ".png", ".svgz", ".xpm":
				n := strings.TrimSuffix(filepath.Base(p), ext)
				idx[n] = append(idx[n], p)
			}
		}, 0)
	}
	return idx
}

// isOwnExport tells a file of the theme Beauty BlackBird writes: never a
// source, or the icons would be made from themselves.
func isOwnExport(p string) bool { return strings.Contains(p, "/"+ThemeDir+"/") }

// walk visits the files under dir, following links to directories, as
// icon themes link their scaled sizes.
func walk(dir string, fn func(string), depth int) {
	if depth > 12 {
		return
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range ents {
		p := filepath.Join(dir, e.Name())
		t := e.Type()
		if t&fs.ModeSymlink != 0 {
			st, err := os.Stat(p)
			if err != nil {
				continue
			}
			if st.IsDir() {
				walk(p, fn, depth+1)
			} else {
				fn(p)
			}
			continue
		}
		if e.IsDir() {
			walk(p, fn, depth+1)
		} else {
			fn(p)
		}
	}
}

var sizeDir = regexp.MustCompile(`/(\d+)(?:x\d+)?(?:@(\d+)x)?/`)

// Themes are the icon themes chosen to draw the apps first, by their
// folders' names, in order.
type Themes []string

// of tells which of the themes p is in, or -1.
func (t Themes) of(p string) int {
	for i, th := range t {
		if th != "" && strings.Contains(p, "/"+th+"/") {
			return i
		}
	}
	return -1
}

// rank orders an icon's files: the chosen themes' first, then the app's
// own before a theme's, vectors before bitmaps, larger before smaller.
func rank(p string, t Themes) (int, int, int) {
	r := 0
	if i := t.of(p); i >= 0 {
		r = i - len(t)
	} else if isRestyled(p) {
		r = 1
	}
	vec := strings.HasSuffix(p, ".svg") || strings.HasSuffix(p, ".svgz")
	v := 1
	if vec {
		v = 0
	}
	size := 0
	if m := sizeDir.FindStringSubmatch(p); m != nil {
		size, _ = strconv.Atoi(m[1])
		if k, err := strconv.Atoi(m[2]); err == nil {
			size *= k
		}
	} else if vec {
		size = 512
	}
	return r, v, -size
}

func sortRanked(ps []string, t Themes) []string {
	out := []string{}
	for _, p := range ps {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			out = append(out, p)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a1, a2, a3 := rank(out[i], t)
		b1, b2, b3 := rank(out[j], t)
		if a1 != b1 {
			return a1 < b1
		}
		if a2 != b2 {
			return a2 < b2
		}
		return a3 < b3
	})
	return out
}

// Lookup finds the file of an icon by name, or path: in the chosen themes
// first, one-color before in colors, then the app's own, preferring its
// one-color version when the app has one.
func (idx IconIndex) Lookup(icon string, t Themes) (src string, symbolic bool) {
	base := icon
	var cands []string
	if strings.HasPrefix(icon, "/") {
		base = strings.TrimSuffix(filepath.Base(icon), filepath.Ext(icon))
		if st, err := os.Stat(icon); err == nil && !st.IsDir() {
			cands = append(cands, icon)
		}
		for _, ext := range []string{".png", ".svg", ".xpm"} {
			cands = append(cands, icon+ext)
		}
	}
	sym := sortRanked(idx[base+"-symbolic"], t)
	col := sortRanked(append(cands, idx[base]...), t)
	for i := range t {
		if len(sym) > 0 && t.of(sym[0]) == i {
			return sym[0], true
		}
		if len(col) > 0 && t.of(col[0]) == i {
			return col[0], false
		}
	}
	if len(sym) > 0 && !isRestyled(sym[0]) {
		return sym[0], true
	}
	if len(col) > 0 {
		return col[0], false
	}
	if len(sym) > 0 {
		return sym[0], true
	}
	return "", false
}

// Names lists the icons whose name holds q, one-color ones first, for
// picking a symbol by hand.
func (idx IconIndex) Names(q string, limit int) []string {
	q = strings.ToLower(strings.TrimSpace(q))
	var sym, other []string
	for n := range idx {
		if q != "" && !strings.Contains(strings.ToLower(n), q) {
			continue
		}
		if strings.HasSuffix(n, "-symbolic") {
			sym = append(sym, n)
		} else {
			other = append(other, n)
		}
	}
	sort.Strings(sym)
	sort.Strings(other)
	out := append(sym, other...)
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// Best is the preferred file of an icon name.
func (idx IconIndex) Best(name string, t Themes) string {
	if ps := sortRanked(idx[name], t); len(ps) > 0 {
		return ps[0]
	}
	return ""
}

// ListApps returns the apps of the menu, by name, with their icons.
func ListApps(idx IconIndex, t Themes) []*App {
	seen := map[string]bool{}
	var apps []*App
	for _, d := range desktopDirs() {
		files, _ := filepath.Glob(filepath.Join(d, "*.desktop"))
		sort.Strings(files)
		for _, f := range files {
			e := readEntry(f)
			if e == nil {
				continue
			}
			if t, ok := e["Type"]; ok && t != "Application" {
				continue
			}
			if strings.EqualFold(e["NoDisplay"], "true") || strings.EqualFold(e["Hidden"], "true") {
				continue
			}
			if osi := e["OnlyShowIn"]; osi != "" && !strings.Contains(osi, "KDE") {
				continue
			}
			if strings.Contains(e["NotShowIn"], "KDE") {
				continue
			}
			icon, name := e["Icon"], e["Name"]
			if icon == "" || name == "" {
				continue
			}
			slug := Slugify(name)
			if seen[slug] {
				continue
			}
			seen[slug] = true
			a := &App{Slug: slug, Name: slugStrip.ReplaceAllString(name, ""), Icon: icon, Desktop: f}
			a.Name = strings.TrimSpace(a.Name)
			a.Source, a.Symbolic = idx.Lookup(icon, t)
			if a.Symbolic {
				base := icon
				if strings.HasPrefix(icon, "/") {
					base = strings.TrimSuffix(filepath.Base(icon), filepath.Ext(icon))
				}
				a.ColorSource = idx.Best(base, t)
			}
			apps = append(apps, a)
		}
	}
	sort.Slice(apps, func(i, j int) bool { return strings.ToLower(apps[i].Name) < strings.ToLower(apps[j].Name) })
	return apps
}

// Theme is an icon theme installed: its folder's name and its own.
type Theme struct{ Dir, Name string }

// ListThemes finds the icon themes, without the cursors' and the
// fallbacks', by name.
func ListThemes() []Theme {
	seen := map[string]bool{"hicolor": true, "default": true, "locolor": true}
	var out []Theme
	for _, r := range iconRoots() {
		ents, _ := os.ReadDir(r)
		for _, e := range ents {
			if seen[e.Name()] || e.Name() == ThemeDir {
				continue
			}
			kv := readSection(filepath.Join(r, e.Name(), "index.theme"), "[Icon Theme]")
			if kv == nil || kv["Directories"] == "" || strings.EqualFold(kv["Hidden"], "true") {
				continue
			}
			seen[e.Name()] = true
			name := kv["Name"]
			if name == "" {
				name = e.Name()
			}
			out = append(out, Theme{Dir: e.Name(), Name: name})
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// DistroLogo is the name of the distribution's logo icon.
func DistroLogo(idx IconIndex) (icon, name string) {
	kv := readOSRelease()
	name = kv["NAME"]
	if name == "" {
		name = "Linux"
	}
	for _, n := range []string{"distributor-logo", kv["LOGO"], "start-here"} {
		if n != "" && len(idx[n]) > 0 {
			return n, name
		}
	}
	return "", name
}

// DesktopLogo is the name of the desktop's logo icon.
func DesktopLogo(idx IconIndex) (icon, name string) {
	de := strings.ToUpper(os.Getenv("XDG_CURRENT_DESKTOP"))
	cands := []string{"start-here-kde-plasma", "start-here-kde", "kde"}
	name = "KDE Plasma"
	switch {
	case strings.Contains(de, "GNOME"):
		cands, name = []string{"org.gnome.Settings", "gnome-logo", "start-here-gnome"}, "GNOME"
	case strings.Contains(de, "XFCE"):
		cands, name = []string{"xfce4-logo", "org.xfce.panel"}, "Xfce"
	case strings.Contains(de, "COSMIC"):
		cands, name = []string{"com.system76.CosmicSettings"}, "COSMIC"
	}
	for _, n := range cands {
		if len(idx[n]) > 0 {
			return n, name
		}
	}
	return "", name
}

func readOSRelease() map[string]string {
	kv := map[string]string{}
	for _, p := range []string{"/etc/os-release", "/usr/lib/os-release"} {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
			if ok {
				kv[k] = strings.Trim(v, `"'`)
			}
		}
		break
	}
	return kv
}

// InTheme is the best file of an icon in one theme only, or "".
func (idx IconIndex) InTheme(icon, theme string) string {
	base := icon
	if strings.HasPrefix(icon, "/") {
		base = strings.TrimSuffix(filepath.Base(icon), filepath.Ext(icon))
	}
	t := Themes{theme}
	for _, p := range sortRanked(idx[base], t) {
		if t.of(p) == 0 {
			return p
		}
	}
	return ""
}
