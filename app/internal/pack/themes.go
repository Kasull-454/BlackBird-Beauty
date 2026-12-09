// Package pack combines icon themes: it reads the installed ones, groups
// them in sets with their light and dark variants, resolves a recipe —
// for each context, the sets to take its icons from, in order — and
// writes the result as two icon themes, light and dark, of copied files.
package pack

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Contexts, as the recipe knows them, in the order a name shared by two of
// them goes to the first.
var Contexts = []string{"apps", "places", "mimetypes", "devices", "status", "actions", "categories", "emblems", "emotes", "animations"}

// ContextLabel is a context's name, in Italian.
func ContextLabel(c string) string {
	return map[string]string{
		"apps": "App", "actions": "Azioni", "places": "Cartelle", "mimetypes": "Tipi di file",
		"devices": "Dispositivi", "status": "Stato", "categories": "Categorie", "emblems": "Emblemi",
		"emotes": "Emoticon", "animations": "Animazioni",
	}[c]
}

// contextName is the Context key a theme's index writes for a context.
var contextName = map[string]string{
	"apps": "Applications", "actions": "Actions", "places": "Places", "mimetypes": "MimeTypes",
	"devices": "Devices", "status": "Status", "categories": "Categories", "emblems": "Emblems",
	"emotes": "Emotes", "animations": "Animations",
}

// normContext reads a directory's context: its Context key, misspelled or
// not, else its path's words.
func normContext(ctx, path string) string {
	switch c := strings.ToLower(strings.TrimSpace(ctx)); {
	case strings.HasPrefix(c, "app"), c == "aplications":
		return "apps"
	case c == "actions", c == "places", c == "mimetypes", c == "devices", c == "status",
		c == "categories", c == "emblems", c == "emotes", c == "animations":
		return c
	case c == "filesystems":
		return "places"
	}
	for _, part := range strings.Split(strings.ToLower(path), "/") {
		switch part {
		case "apps", "applications":
			return "apps"
		case "actions", "places", "mimetypes", "devices", "status", "categories", "emblems", "emotes", "animations":
			return part
		case "mimes":
			return "mimetypes"
		case "panel":
			return "status"
		}
	}
	return ""
}

// Dir is a folder of icons of a theme, as its index describes it.
type Dir struct {
	Path    string // relative to the theme's folder
	Context string // normalized, "" if not one of Contexts
	Raw     map[string]string
	Scale   int
}

// Theme is an installed icon theme.
type Theme struct {
	Dir       string // its folder's name, as themes inherit it
	Root      string // its folder
	Name      string
	Inherits  []string
	Dirs      []*Dir
	Generated bool // made by BlackBird Beauty

	icons map[string]map[string][]*File // context → name → files, read once
}

// File is an icon's file in a theme's folder.
type File struct {
	Dir  *Dir
	Path string // absolute, as found
}

// marker is the key BlackBird Beauty writes in its packs' index.
const marker = "X-BlackBird-Beauty"

// roots are the folders icon themes are in: the user's first, as KDE looks.
func roots() []string {
	h, _ := os.UserHomeDir()
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		data = filepath.Join(h, ".local", "share")
	}
	return []string{filepath.Join(data, "icons"), filepath.Join(h, ".icons"), "/usr/local/share/icons", "/usr/share/icons"}
}

func readIndex(path string) (map[string]map[string]string, []string) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil
	}
	defer f.Close()
	secs := map[string]map[string]string{}
	var order []string
	cur := ""
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || line[0] == '#' {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			cur = line[1 : len(line)-1]
			if secs[cur] == nil {
				secs[cur] = map[string]string{}
				order = append(order, cur)
			}
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok || cur == "" {
			continue
		}
		k = strings.TrimSpace(k)
		if _, seen := secs[cur][k]; !seen {
			secs[cur][k] = strings.TrimSpace(v)
		}
	}
	return secs, order
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// LoadThemes reads the installed icon themes: those with folders of icons,
// the user's over the system's of the same name.
func LoadThemes() []*Theme {
	seen := map[string]bool{"default": true}
	var out []*Theme
	for _, r := range roots() {
		ents, _ := os.ReadDir(r)
		for _, e := range ents {
			name := e.Name()
			if seen[name] {
				continue
			}
			root := filepath.Join(r, name)
			secs, _ := readIndex(filepath.Join(root, "index.theme"))
			head := secs["Icon Theme"]
			if head == nil || head["Directories"] == "" {
				continue
			}
			seen[name] = true
			t := &Theme{Dir: name, Root: root, Name: head["Name"], Inherits: splitList(head["Inherits"]),
				Generated: strings.EqualFold(head[marker], "true")}
			if t.Name == "" {
				t.Name = name
			}
			for _, p := range append(splitList(head["Directories"]), splitList(head["ScaledDirectories"])...) {
				raw := secs[p]
				if raw == nil {
					continue
				}
				d := &Dir{Path: p, Context: normContext(raw["Context"], p), Raw: raw, Scale: 1}
				if s, err := strconv.Atoi(raw["Scale"]); err == nil && s > 0 {
					d.Scale = s
				}
				t.Dirs = append(t.Dirs, d)
			}
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

var iconExt = map[string]bool{".svg": true, ".svgz": true, ".png": true, ".xpm": true}

// Icons are a theme's icons of a context, by name: read once, with all
// their files.
func (t *Theme) Icons(ctx string) map[string][]*File {
	if t.icons == nil {
		t.icons = map[string]map[string][]*File{}
		for _, d := range t.Dirs {
			if d.Context == "" {
				continue
			}
			m := t.icons[d.Context]
			if m == nil {
				m = map[string][]*File{}
				t.icons[d.Context] = m
			}
			dir := filepath.Join(t.Root, d.Path)
			ents, _ := os.ReadDir(dir)
			for _, e := range ents {
				ext := filepath.Ext(e.Name())
				if !iconExt[ext] || e.IsDir() {
					continue
				}
				n := strings.TrimSuffix(e.Name(), ext)
				m[n] = append(m[n], &File{Dir: d, Path: filepath.Join(dir, e.Name())})
			}
		}
	}
	return t.icons[ctx]
}

// Has tells that the theme has an icon by that name, in that context.
func (t *Theme) Has(ctx, name string) bool { return len(t.Icons(ctx)[name]) > 0 }

// Set is a family of themes: one drawing, in its light and dark variants.
type Set struct {
	Key      string // the family's name
	Name     string
	Light    *Theme // for the light pack
	Dark     *Theme // for the dark pack
	Variants []*Theme
	// DarkOnly marks a set with one variant, made for dark panels: in the
	// light pack its icons may show little contrast.
	DarkOnly bool
}

var variantRE = regexp.MustCompile(`(?i)([-_ ]?)(dark|light)\b`)

// family is a theme's family name, its "dark" and "light" taken out, and
// the variant it is.
func family(t *Theme) (key, variant string) {
	m := variantRE.FindStringSubmatchIndex(t.Dir)
	if m == nil {
		return strings.ToLower(t.Dir), ""
	}
	variant = strings.ToLower(t.Dir[m[4]:m[5]])
	key = t.Dir[:m[0]] + t.Dir[m[1]:]
	key = strings.Trim(strings.ToLower(key), "-_ ")
	return key, variant
}

// LoadSets groups the themes in sets, the packs BlackBird Beauty made left
// out.
func LoadSets(themes []*Theme) []*Set {
	by := map[string]*Set{}
	var order []string
	for _, t := range themes {
		if t.Generated || t.Dir == "hicolor" || len(t.Dirs) == 0 {
			continue
		}
		key, _ := family(t)
		s := by[key]
		if s == nil {
			s = &Set{Key: key}
			by[key] = s
			order = append(order, key)
		}
		s.Variants = append(s.Variants, t)
	}
	var out []*Set
	for _, k := range order {
		s := by[k]
		var plain, dark, light *Theme
		for _, t := range s.Variants {
			switch _, v := family(t); v {
			case "dark":
				dark = t
			case "light":
				light = t
			default:
				plain = t
			}
		}
		switch {
		case plain == nil && dark != nil:
			plain = dark
		case plain == nil:
			plain = light
		}
		s.Name = plain.Name
		if len(s.Variants) > 1 {
			// The family's name: "Dark" and "Light" taken out.
			s.Name = strings.Trim(strings.Join(strings.Fields(variantRE.ReplaceAllString(plain.Name, "$1")), " "), "-_ ")
			s.Name = strings.ReplaceAll(s.Name, "--", "-")
		}
		s.Light, s.Dark = light, dark
		if s.Light == nil {
			s.Light = plain
		}
		if s.Dark == nil {
			s.Dark = plain
		}
		// One variant only, made for dark panels: its name, or the
		// Breeze it inherits, says so.
		if len(s.Variants) == 1 {
			_, v := family(plain)
			s.DarkOnly = v == "dark" || (len(plain.Inherits) > 0 && strings.EqualFold(plain.Inherits[0], "breeze-dark"))
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// Variant is the set's theme for a variant: light false, dark true.
func (s *Set) Variant(dark bool) *Theme {
	if dark {
		return s.Dark
	}
	return s.Light
}
