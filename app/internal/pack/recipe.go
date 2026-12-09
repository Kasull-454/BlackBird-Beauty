package pack

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// Recipe is a pack to make: for each context, the sets its icons come
// from, the first that has one.
type Recipe struct {
	Name     string              `json:"name,omitempty"`
	Contexts map[string][]string `json:"contexts,omitempty"` // context → set keys, in order
	// Overrides take one icon from a set of their own: "context/name" →
	// a set's key.
	Overrides map[string]string `json:"overrides,omitempty"`
}

// Pick is where one icon of the pack comes from.
type Pick struct {
	Name, Context string
	Set           *Set
	Theme         *Theme
	// Chosen is an icon chosen by hand, from a set of its own.
	Chosen bool
}

// OverrideKey is how the recipe keeps the choice of one icon.
func OverrideKey(ctx, name string) string { return ctx + "/" + name }

// Resolution is a recipe resolved for one variant: each context's icons,
// by name, and where they come from.
type Resolution struct {
	Dark      bool
	Picks     map[string][]*Pick // context → by name
	Conflicts []string           // names two contexts give, in the first's
}

// Resolve finds where each icon of the pack comes from, for the light or
// the dark variant.
func (r Recipe) Resolve(sets map[string]*Set, dark bool) *Resolution {
	res := &Resolution{Dark: dark, Picks: map[string][]*Pick{}}
	taken := map[string]string{} // name → the context that has it
	for _, ctx := range Contexts {
		picked := map[string]*Pick{}
		add := func(name string, s *Set, chosen bool) {
			t := s.Variant(dark)
			if !t.Has(ctx, name) {
				return
			}
			if other, ok := taken[name]; ok && other != ctx {
				res.Conflicts = append(res.Conflicts, name)
				return
			}
			taken[name] = ctx
			picked[name] = &Pick{Name: name, Context: ctx, Set: s, Theme: t, Chosen: chosen}
		}
		// The icons chosen one by one, first.
		for key, setKey := range r.Overrides {
			c, name, _ := strings.Cut(key, "/")
			if s := sets[setKey]; c == ctx && s != nil {
				add(name, s, true)
			}
		}
		for _, key := range r.Contexts[ctx] {
			s := sets[key]
			if s == nil {
				continue
			}
			for name := range s.Variant(dark).Icons(ctx) {
				if _, ok := picked[name]; !ok {
					add(name, s, false)
				}
			}
		}
		list := make([]*Pick, 0, len(picked))
		for _, p := range picked {
			list = append(list, p)
		}
		sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
		res.Picks[ctx] = list
	}
	sort.Strings(res.Conflicts)
	return res
}

// Natural is the set an icon comes from without a choice of its own: the
// first of the context's sets that has it.
func (r Recipe) Natural(sets map[string]*Set, ctx, name string, dark bool) *Set {
	for _, key := range r.Contexts[ctx] {
		if s := sets[key]; s != nil && s.Variant(dark).Has(ctx, name) {
			return s
		}
	}
	return nil
}

// Copied counts the icons the pack copies, in a context.
func (res *Resolution) Copied(ctx string) int { return len(res.Picks[ctx]) }

// Slug is the pack's name as a folder's.
func Slug(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.TrimSpace(name) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			dash = false
		case !dash && b.Len() > 0:
			b.WriteByte('-')
			dash = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		s = "BlackBird-Beauty"
	}
	return s
}

// PackBase is the pack's name: its variants are BlackBird Light and
// BlackBird Dark.
const PackBase = "BlackBird"

// PackDir is the folder a variant of the pack goes in, under root.
func (r Recipe) PackDir(root string, dark bool) string {
	v := "Light"
	if dark {
		v = "Dark"
	}
	return filepath.Join(root, PackBase+"-"+v)
}

// PackName is the name a variant of the pack shows.
func (r Recipe) PackName(dark bool) string {
	if dark {
		return PackBase + " Dark"
	}
	return PackBase + " Light"
}

// copyOp copies one file into the pack, or links it to a copy already
// there.
type copyOp struct {
	src, dst string
	link     string // the copy to link to, relative to dst's folder
	size     int64
}

// onDisk is what a file of size bytes takes on disk, in blocks of 4 KB.
func onDisk(size int64) int64 { return (size + 4095) / 4096 * 4096 }

// Plan is what writing a variant of the pack does.
type Plan struct {
	Dir, Name string
	Inherits  []string
	dirs      map[string]*Dir // the pack's folders → the set's they copy
	ops       []copyOp
	themes    map[string]*Theme // the themes it copies from
	Bytes     int64
	Files     int
}

// Plan works out a variant of the pack: its folders, the files to copy,
// and how much they weigh. The aliases a set keeps as links stay links
// within the pack, to one copy.
func (r Recipe) Plan(res *Resolution, root string) *Plan {
	p := &Plan{Dir: r.PackDir(root, res.Dark), Name: r.PackName(res.Dark), dirs: map[string]*Dir{}, themes: map[string]*Theme{}}
	p.Inherits = append(p.Inherits, "hicolor")
	seen := map[string]string{} // a file's real path → its copy in the pack
	for _, ctx := range Contexts {
		for _, pk := range res.Picks[ctx] {
			for _, f := range pk.Theme.Icons(ctx)[pk.Name] {
				rel := filepath.Join(ctx, pk.Theme.Dir, f.Dir.Path)
				p.dirs[rel] = f.Dir
				p.themes[pk.Theme.Dir] = pk.Theme
				real, err := filepath.EvalSymlinks(f.Path)
				if err != nil {
					continue
				}
				st, err := os.Stat(real)
				if err != nil || st.IsDir() {
					continue
				}
				dst := filepath.Join(rel, filepath.Base(f.Path))
				if first, ok := seen[real]; ok {
					link, err := filepath.Rel(filepath.Dir(dst), first)
					if err != nil {
						continue
					}
					p.ops = append(p.ops, copyOp{dst: dst, link: link})
				} else {
					seen[real] = dst
					p.ops = append(p.ops, copyOp{src: real, dst: dst, size: st.Size()})
					p.Bytes += onDisk(st.Size())
				}
				p.Files++
			}
		}
	}
	// Links after the files they point to.
	sort.SliceStable(p.ops, func(i, j int) bool { return p.ops[i].link == "" && p.ops[j].link != "" })
	return p
}

// owned tells that a folder is a pack BlackBird Beauty wrote, safe to write
// over.
func owned(dir string) bool {
	secs, _ := readIndex(filepath.Join(dir, "index.theme"))
	return secs != nil && strings.EqualFold(secs["Icon Theme"][marker], "true")
}

// Write writes the variant of the pack anew: a folder BlackBird Beauty did
// not write is never written over. progress reports the files done.
func (p *Plan) Write(progress func(done, total int)) error {
	if _, err := os.Stat(p.Dir); err == nil {
		if !owned(p.Dir) {
			return fmt.Errorf("%s esiste già e non è un pacchetto di BlackBird Beauty: non lo tocco", p.Dir)
		}
		if err := os.RemoveAll(p.Dir); err != nil {
			return err
		}
	}
	for rel := range p.dirs {
		if err := os.MkdirAll(filepath.Join(p.Dir, rel), 0o755); err != nil {
			return err
		}
	}
	for i, op := range p.ops {
		dst := filepath.Join(p.Dir, op.dst)
		var err error
		if op.link != "" {
			err = os.Symlink(op.link, dst)
		} else {
			err = copyFile(op.src, dst)
		}
		if err != nil && !os.IsExist(err) {
			return err
		}
		if progress != nil && (i%200 == 0 || i == len(p.ops)-1) {
			progress(i+1, len(p.ops))
		}
	}
	if err := p.writeCredits(); err != nil {
		return err
	}
	return p.writeIndex()
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// attrOrder is the order a folder's keys go in the index.
var attrOrder = []string{"Size", "Scale", "MinSize", "MaxSize", "Threshold", "Type"}

func (p *Plan) writeIndex() error {
	var dirs, scaled []string
	for rel, d := range p.dirs {
		if d.Scale > 1 {
			scaled = append(scaled, rel)
		} else {
			dirs = append(dirs, rel)
		}
	}
	sort.Strings(dirs)
	sort.Strings(scaled)
	var b strings.Builder
	fmt.Fprintf(&b, "[Icon Theme]\nName=%s\nComment=Combinato con BlackBird Beauty\nInherits=%s\nExample=folder\nFollowsColorScheme=true\n%s=true\n",
		p.Name, strings.Join(p.Inherits, ","), marker)
	fmt.Fprintf(&b, "Directories=%s\n", strings.Join(dirs, ","))
	if len(scaled) > 0 {
		fmt.Fprintf(&b, "ScaledDirectories=%s\n", strings.Join(scaled, ","))
	}
	for _, rel := range append(dirs, scaled...) {
		d := p.dirs[rel]
		fmt.Fprintf(&b, "\n[%s]\nContext=%s\n", rel, contextName[d.Context])
		for _, k := range attrOrder {
			if v, ok := d.Raw[k]; ok {
				fmt.Fprintf(&b, "%s=%s\n", k, v)
			}
		}
	}
	return os.WriteFile(filepath.Join(p.Dir, "index.theme"), []byte(b.String()), 0o644)
}

// writeCredits lists the sets the pack takes from, and copies their
// licenses beside.
func (p *Plan) writeCredits() error {
	var names []string
	for n := range p.themes {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("# " + p.Name + "\n\nCombinato con BlackBird Beauty, per uso personale, dai temi di icone:\n\n")
	for _, n := range names {
		t := p.themes[n]
		fmt.Fprintf(&b, "- **%s** (`%s`)", t.Name, t.Dir)
		var lic []string
		ents, _ := os.ReadDir(t.Root)
		for _, e := range ents {
			up := strings.ToUpper(e.Name())
			if e.IsDir() || !(strings.HasPrefix(up, "COPYING") || strings.HasPrefix(up, "LICENSE") || strings.HasPrefix(up, "AUTHORS") ||
				strings.HasPrefix(up, "CREDITS") || strings.HasPrefix(up, "LICENSE NOTICE")) {
				continue
			}
			dst := filepath.Join(p.Dir, "credits", t.Dir)
			if err := os.MkdirAll(dst, 0o755); err != nil {
				return err
			}
			if err := copyFile(filepath.Join(t.Root, e.Name()), filepath.Join(dst, e.Name())); err == nil {
				lic = append(lic, "credits/"+t.Dir+"/"+e.Name())
			}
		}
		if len(lic) > 0 {
			b.WriteString(": " + strings.Join(lic, ", "))
		}
		b.WriteString("\n")
	}
	b.WriteString("\nOgni tema resta sotto la sua licenza. Alcuni autori chiedono di non ripubblicare i loro temi con un altro nome.\n")
	return os.WriteFile(filepath.Join(p.Dir, "CREDITS.md"), []byte(b.String()), 0o644)
}
