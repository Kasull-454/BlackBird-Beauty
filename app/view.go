package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"

	"blackbird/internal/pack"
)

const (
	recipeW    = 268
	inspectorW = 340
)

// The backdrops the pack is shown on: a light panel's and a dark one's.
var (
	backLight = ui.Hex("#f4f3f7")
	backDark  = ui.Hex("#1f1c26")
)

func (a *App) back() ui.Color {
	if a.st.Dark {
		return backDark
	}
	return backLight
}

func (a *App) view(c *ui.Context) {
	pal := paletteFor(c)
	c.SetTheme(themed(c, pal))
	a.syncMenu()
	if a.toast != "" {
		c.Toast(a.toast)
		a.toast = ""
	}
	win := windowBody(c, pal, !a.square)
	win.Children(func() {
		a.header(c, pal)
		ui.Row(c).Grow(1).MinHeight(0).Children(func() {
			if a.loading || a.res[0] == nil {
				ui.Column(c).Grow(1).Center().Gap(10).Children(func() {
					ui.Spinner(c).Size(18, 18)
					ui.Text(c, "Leggo i set di icone installati…").FontSize(13).TextColor(pal.TextMuted)
				})
				return
			}
			a.recipePane(c, pal)
			a.gridPane(c, pal)
			a.inspector(c, pal)
		})
	})
}

// windowBody fills the window with the card's color, rounded as SiC-tty's
// where the view draws the window's shape.
func windowBody(c *ui.Context, pal *palette, rounded bool) ui.Element {
	win := ui.Column(c).Fill().Background(pal.Card)
	if roundsWindows() && rounded {
		c.Root().Background(ui.Transparent)
		win.Radius(cardRadius).Clip()
	} else {
		c.Root().Background(pal.Card)
	}
	return win
}

func (a *App) header(c *ui.Context, pal *palette) {
	bar := a.bar(pal, a.win)
	head := ui.Row(c).Height(headerH).Shrink(0).AlignItems(ui.Center).Padding(0, bar.RightPad(10), 0, bar.LeftPad(headerLead)).Gap(10).DragWindow()
	// A right click on the header opens KWin's window menu, as on a title bar.
	if head.RightClicked() && kde.IsPlasma() {
		go kde.InvokeKWin(kde.ActionWindowMenu)
	}
	head.Children(func() {
		bar.Left(c)
		ui.Icon(c, birdIcon).Size(18, 18).TextColor(pal.Accent).Shrink(0)
		ui.Text(c, "BlackBird Beauty").FontSize(14).FontWeight(650).TextColor(pal.Text).SingleLine().Shrink(0)
		ui.Text(c, "Combina pacchetti icone").FontSize(12).TextColor(pal.TextMuted).SingleLine().Shrink(1).MinWidth(0).Ellipsis("…")
		ui.Spacer(c)
		ui.SearchField(c, &a.query).Placeholder("Cerca un'icona").Width(200).Shrink(1).MinWidth(120)
		a.variantSwitch(c, pal)
		if button(c, "fetch-sets", "Scarica set", "", false, pal) {
			a.fetchSets()
		}
		label := "Genera"
		switch {
		case a.generating.Load():
			label = "Genero il " + a.genStep + " " + itoa(int(a.done.Load())) + "/" + itoa(int(a.total.Load()))
		case a.size > 0:
			label = "Genera · " + mb(a.size)
		}
		if button(c, "generate", label, "", true, pal) && !a.generating.Load() && !a.loading {
			a.generate()
		}
		if quietIconButton(c, "settings", settingsIcon, "Impostazioni", pal).Tooltip("Impostazioni").Clicked() {
			a.openSettings()
		}
		bar.Right(c)
	})
}

// variantSwitch shows the light pack or the dark one.
func (a *App) variantSwitch(c *ui.Context, pal *palette) {
	v := a.variant()
	seg := ui.SegmentedBase(c, &v, 2)
	seg.Track.Padding(2).Radius(8).Background(pal.Chip).Shrink(0).Children(func() {
		for i, ic := range []*ui.SVG{sunIcon, moonIcon} {
			s := seg.Segment(i).Size(30, 24).Radius(6).Center().Label([]string{"Pacchetto chiaro", "Pacchetto scuro"}[i]).
				Tooltip([]string{"Il pacchetto chiaro", "Il pacchetto scuro"}[i]).TextColor(pal.TextMuted).Cursor(ui.CursorPointer)
			if i == v {
				face(s, pal, pal.Control).TextColor(pal.Text)
			}
			s.Children(func() { ui.Icon(c, themeIcon(ic, 16)).Size(15, 15) })
		}
	})
	if dark := v == 1; dark != a.st.Dark {
		a.st.Dark = dark
		a.save()
	}
}

// recipePane is the pack and its contexts, to show one.
func (a *App) recipePane(c *ui.Context, pal *palette) {
	ui.Scroll(c.Key("recipe")).Width(recipeW).Shrink(0).AlignSelf(ui.Stretch).Padding(4, 10, 12, 14).Children(func() {
		ui.Text(c, "Pacchetto").FontSize(12).FontWeight(600).TextColor(pal.TextMuted).Margin(4, 0, 6, 4)
		ui.Text(c, a.st.Recipe.PackName(false)+" · "+a.st.Recipe.PackName(true)).FontSize(14).FontWeight(600).TextColor(pal.Text).Margin(0, 0, 0, 4)

		ui.Text(c, "Contesti").FontSize(12).FontWeight(600).TextColor(pal.TextMuted).Margin(16, 0, 6, 4)
		res := a.res[a.variant()]
		for _, ctx := range pack.Contexts {
			a.ctxRow(c, pal, ctx, res)
		}
	})
}

func (a *App) ctxRow(c *ui.Context, pal *palette, ctx string, res *pack.Resolution) {
	sel := ctx == a.ctx
	row := ui.ButtonBase(c.Key("ctx-"+ctx)).Column().AlignItems(ui.Stretch).Padding(8, 10).Gap(3).Radius(10).Label(pack.ContextLabel(ctx)).Cursor(ui.CursorPointer)
	bg := ui.Transparent
	switch {
	case sel:
		bg = pal.RowSelected
		chosen(row, pal)
	case row.Hovered():
		bg = pal.RowHover
	}
	row.Background(row.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	if (row.Pressed() || row.Clicked()) && !sel {
		a.ctx, a.sel = ctx, ""
	}
	row.Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, pack.ContextLabel(ctx)).FontSize(13.5).FontWeight(550).TextColor(pal.Text).Grow(1)
			ui.Text(c, itoa(len(res.Picks[ctx]))).FontSize(11.5).FontFeatures("tnum").TextColor(pal.TextFaint)
		})
		var parts []string
		for _, k := range a.ctxSets(ctx) {
			parts = append(parts, a.setName(k))
		}
		s := "nessun set"
		if len(parts) > 0 {
			s = strings.Join(parts, " → ")
		}
		ui.Text(c, s).FontSize(12).TextColor(pal.TextMuted).SingleLine().Ellipsis("…")
	})
}

// setChoices are the sets by the names the selects show, with their keys.
func (a *App) setChoices() (names, keys []string) {
	for _, s := range a.sets {
		names = append(names, s.Name)
		keys = append(keys, s.Key)
	}
	return
}

func (a *App) setName(key string) string {
	if s := a.byKey[key]; s != nil {
		return s.Name
	}
	return key + " (non installato)"
}

// visible are the shown context's icons the search and the filter keep.
func (a *App) visible() []*pack.Pick {
	q := strings.ToLower(strings.TrimSpace(a.query))
	res := a.res[a.variant()]
	conflicts := map[string]bool{}
	for _, n := range res.Conflicts {
		conflicts[n] = true
	}
	var out []*pack.Pick
	for _, p := range res.Picks[a.ctx] {
		if q != "" && !strings.Contains(strings.ToLower(p.Name), q) {
			continue
		}
		switch a.filter {
		case "chosen":
			if !p.Chosen {
				continue
			}
		case "apps":
			if !a.appIcons[p.Name] {
				continue
			}
		case "conflicts":
			if !conflicts[p.Name] {
				continue
			}
		}
		out = append(out, p)
	}
	return out
}

// filters keep some of the shown context's icons.
func (a *App) filters(c *ui.Context, pal *palette) {
	ids := []string{"", "chosen"}
	labels := []string{"Tutte", "Scelte a mano · " + itoa(a.chosenIn(a.ctx))}
	if a.ctx == "apps" {
		ids = append(ids, "apps")
		labels = append(labels, "App installate")
	}
	if n := len(a.res[a.variant()].Conflicts); n > 0 {
		ids = append(ids, "conflicts")
		labels = append(labels, "In conflitto · "+itoa(n))
	}
	if !slices.Contains(ids, a.filter) {
		a.filter = ""
	}
	ui.Row(c).Shrink(0).Padding(10, 12, 4, 12).Gap(10).AlignItems(ui.Center).Children(func() {
		segmented(c, "filter", &a.filter, ids, labels)
		ui.Spacer(c)
		ui.Text(c, itoa(len(a.visible()))+" icone").FontSize(12).FontFeatures("tnum").TextColor(pal.TextMuted)
	})
}

func (a *App) gridPane(c *ui.Context, pal *palette) {
	vis := a.visible()
	ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).AlignSelf(ui.Stretch).Margin(0, 8, 8, 0).Children(func() {
		a.filters(c, pal)
		a.gridArea(c, pal, vis)
		ui.Column(c).Shrink(0).Margin(8, 0, 0, 0).Children(func() {
			a.ctxSection(c, pal, a.ctx)
		})
	})
}

func (a *App) gridArea(c *ui.Context, pal *palette, vis []*pack.Pick) {
	ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Radius(cardRadius - 4).Clip().
		Background(a.back()).Children(func() {
		if len(vis) == 0 {
			ui.Column(c).Grow(1).Center().Children(func() {
				msg := "Nessuna icona in questo contesto."
				if a.query != "" {
					msg = "Nessuna icona con questo nome."
				}
				ui.Text(c, msg).FontSize(13).TextColor(ui.Hex("#8a8494"))
			})
			return
		}
		a.grid.Key = func(i int) any { return vis[i].Name }
		ui.GridView(c, &a.grid, len(vis), 104, 112, func(i int) {
			a.tile(c, pal, vis[i])
		}).Grow(1).MinHeight(0).Padding(8)
	})
}

func (a *App) tile(c *ui.Context, pal *palette, p *pack.Pick) {
	fg := ui.Hex("#2b2733")
	if a.st.Dark {
		fg = ui.Hex("#ece8f3")
	}
	sel := p.Name == a.sel
	t := ui.ButtonBase(c.Key("icon-"+p.Name)).Column().Grow(1).Margin(3).Padding(10, 4, 6, 4).Gap(5).Radius(10).
		AlignItems(ui.Center).Label(p.Name).Tooltip(p.Name + " · " + p.Theme.Name).Cursor(ui.CursorPointer)
	switch {
	case sel:
		t.Background(fg.Alpha(0.12)).Border(1.5, pal.Accent)
	case t.Hovered():
		t.Background(fg.Alpha(0.06))
	}
	if t.Clicked() {
		a.sel, a.infoOpen = p.Name, true
	}
	t.Children(func() {
		if p.Chosen {
			ui.Box(c).Absolute().Top(6).Right(6).Size(8, 8).Radius(4).Background(pal.Accent).Label("Scelta a mano")
		}
		a.preview(c, p, 48)
		ui.Text(c, p.Name).FontSize(11).TextColor(fg.Alpha(0.85)).SingleLine().Ellipsis("…").MaxWidth(92)
		from := p.Set.Name
		if p.Chosen {
			from = "a mano · " + from
		}
		ui.Text(c, from).FontSize(10).TextColor(fg.Alpha(0.45)).SingleLine().Ellipsis("…").MaxWidth(92)
	})
	// The icon's details, in a popover by it.
	if sel && a.infoOpen {
		open := true
		ui.Popover(c, t, &open, func() {
			ui.Scroll(c.Key("info-scroll")).Width(360).MaxHeight(340).Padding(4).Children(func() {
				a.iconInfo(c, pal)
			})
		})
		if !open {
			a.infoOpen = false
		}
	}
}

// best is the file of an icon to show at size: a scalable one, else the
// fixed one nearest at least size.
func best(files []*pack.File, size int) *pack.File {
	var pick *pack.File
	bestScore := 1 << 30
	for _, f := range files {
		s := 0
		raw := f.Dir.Raw
		switch {
		case strings.EqualFold(raw["Type"], "Scalable") || strings.HasSuffix(f.Path, ".svg") || strings.HasSuffix(f.Path, ".svgz"):
			s = 0
		default:
			n := atoiOr(raw["Size"], 16) * f.Dir.Scale
			if n >= size {
				s = 10 + n - size
			} else {
				s = 1000 + size - n
			}
		}
		if strings.HasSuffix(f.Path, ".xpm") {
			s += 5000
		}
		if s < bestScore {
			pick, bestScore = f, s
		}
	}
	return pick
}

func atoiOr(s string, def int) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return def
		}
		n = n*10 + int(r-'0')
	}
	if s == "" {
		return def
	}
	return n
}

// preview shows an icon of the pack as MyGo draws it: SVGs as they are,
// bitmaps as they are; read once.
func (a *App) preview(c *ui.Context, p *pack.Pick, size float32) {
	f := best(p.Theme.Icons(p.Context)[p.Name], int(size))
	if f == nil {
		ui.Box(c).Size(size, size)
		return
	}
	v, ok := a.thumbs[f.Path]
	if !ok {
		v = readPreview(f.Path)
		a.thumbs[f.Path] = v
	}
	switch x := v.(type) {
	case *ui.SVG:
		ui.Image(c, x).Size(size, size)
	case *ui.Bitmap:
		ui.Image(c, x).Size(size, size)
	default:
		ui.Box(c).Size(size, size).Center().Children(func() { ui.Text(c, "?").FontSize(12) })
	}
}

func readPreview(path string) any {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	switch filepath.Ext(path) {
	case ".svgz":
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil
		}
		if data, err = io.ReadAll(zr); err != nil {
			return nil
		}
		fallthrough
	case ".svg":
		if s, err := ui.ParseSVG(data); err == nil {
			return s
		}
	case ".png":
		if b, err := ui.DecodeBitmap(data); err == nil {
			return b
		}
	}
	return nil
}

func sectionLabel(c *ui.Context, pal *palette, s string) {
	ui.Text(c, s).FontSize(12).FontWeight(600).TextColor(pal.TextMuted).Margin(14, 0, 6, 2)
}

func hint(c *ui.Context, pal *palette, s string) {
	ui.Text(c, s).FontSize(12).TextColor(pal.TextMuted).LineHeight(1.4).Margin(8, 2, 0, 2)
}

// inspector lists the sets each context takes its icons from, in order:
// the whole recipe at a glance.
func (a *App) inspector(c *ui.Context, pal *palette) {
	panel := ui.Column(c.Key("inspector")).Width(inspectorW).Shrink(0).AlignSelf(ui.Stretch).Margin(0, 8, 8, 0).Radius(cardRadius - 4).Clip()
	panel.LinearGradient(lookFor(c).Base)
	raised(panel, pal)
	panel.Children(func() {
		ui.Scroll(c.Key("inspector-scroll")).Grow(1).MinHeight(0).Padding(14, 14, 12, 14).Children(func() {
			ui.Text(c, "Set per categoria").FontSize(15).FontWeight(650).TextColor(pal.Text).Margin(4, 2, 2, 2)
			ui.Text(c, "Ogni icona viene dal primo set che ce l'ha.").
				FontSize(11.5).TextColor(pal.TextMuted).Margin(0, 2, 10, 2)
			res := a.res[a.variant()]
			ui.Column(c).Gap(2).Children(func() {
				for _, ctx := range pack.Contexts {
					sel := ctx == a.ctx
					row := ui.ButtonBase(c.Key("ov-"+ctx)).Column().AlignItems(ui.Stretch).Padding(7, 10).Gap(3).Radius(9).
						Label("Mostra " + pack.ContextLabel(ctx)).Cursor(ui.CursorPointer)
					switch {
					case sel:
						chosen(row.Background(pal.RowSelected), pal)
					case row.Hovered():
						row.Background(pal.RowHover)
					}
					if row.Clicked() && !sel {
						a.ctx, a.sel, a.infoOpen = ctx, "", false
					}
					row.Children(func() {
						ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
							ui.Text(c, pack.ContextLabel(ctx)).FontSize(13).FontWeight(600).TextColor(pal.Text).Grow(1)
							ui.Text(c, itoa(len(res.Picks[ctx]))).FontSize(11).FontFeatures("tnum").TextColor(pal.TextFaint)
						})
						keys := a.ctxSets(ctx)
						if len(keys) == 0 {
							ui.Text(c, "nessun set").FontSize(12).TextColor(pal.TextFaint)
						}
						for i, k := range keys {
							ui.Text(c, itoa(i+1)+". "+a.setName(k)).FontSize(12).TextColor(pal.TextMuted).SingleLine().Ellipsis("…")
						}
						if n := a.chosenIn(ctx); n > 0 {
							ui.Text(c, itoa(n)+" scelte a mano").FontSize(11.5).TextColor(pal.Accent)
						}
					})
				}
			})
			if n := len(res.Conflicts); n > 0 {
				hint(c, pal, itoa(n)+" icone hanno lo stesso nome in due categorie: le tiene la prima nell'ordine App, Cartelle, Tipi di file, Dispositivi, Stato, Azioni…")
			}
		})
		a.outFolder(c, pal)
	})
}

// ctxSection is a context's sets, in order, with the button to add one;
// the context shown stands out.
func (a *App) ctxSection(c *ui.Context, pal *palette, ctx string) {
	keys := a.ctxSets(ctx)
	dark := a.variant() == 1
	box := ui.Column(c.Key("sec-"+ctx)).Padding(8, 8, 8, 10).Gap(6).Radius(10).Background(pal.Chip)
	box.Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			head := ui.ButtonBase(c.Key("head-" + ctx)).Row().Grow(1).MinWidth(0).Gap(8).AlignItems(ui.Center).Justify(ui.Start).
				Label("Mostra " + pack.ContextLabel(ctx)).Cursor(ui.CursorPointer)
			if head.Clicked() && a.ctx != ctx {
				a.ctx, a.sel = ctx, ""
			}
			head.Children(func() {
				ui.Text(c, pack.ContextLabel(ctx)).FontSize(13.5).FontWeight(600).TextColor(pal.Text)
				res := a.res[a.variant()]
				ui.Text(c, itoa(len(res.Picks[ctx]))).FontSize(11).FontFeatures("tnum").TextColor(pal.TextFaint)
			})
			a.addButton(c, pal, ctx, keys, dark)
		})
		if len(keys) == 0 {
			ui.Text(c, "Nessun set: aggiungine uno per prendere le icone di questa categoria.").FontSize(12).TextColor(pal.TextMuted).Margin(0, 0, 0, 2)
			return
		}
		for i, k := range keys {
			ui.Row(c.Key("set-"+ctx+"-"+k)).Gap(4).AlignItems(ui.Center).Padding(3, 4, 3, 8).Radius(8).Background(pal.Card.Alpha(0.55)).Children(func() {
				ui.Text(c, itoa(i+1)+".").FontSize(12).FontFeatures("tnum").TextColor(pal.TextFaint).Shrink(0)
				ui.Column(c).Grow(1).MinWidth(0).Children(func() {
					ui.Text(c, a.setName(k)).FontSize(12.5).TextColor(pal.Text).SingleLine().Ellipsis("…")
					if s := a.byKey[k]; s != nil {
						detail := s.Variant(dark).Dir + " · " + itoa(len(s.Variant(dark).Icons(ctx)))
						if s.DarkOnly && !dark {
							detail += " · solo scuro"
						}
						ui.Text(c, detail).FontSize(10.5).TextColor(pal.TextFaint).SingleLine().Ellipsis("…")
					}
				})
				if i > 0 && quietIconButton(c, "up-"+ctx+"-"+k, upIcon, "Più su", pal).Tooltip("Più su").Clicked() {
					a.moveSet(ctx, i, -1)
				}
				if i < len(keys)-1 && quietIconButton(c, "down-"+ctx+"-"+k, downIcon, "Più giù", pal).Tooltip("Più giù").Clicked() {
					a.moveSet(ctx, i, 1)
				}
				if quietIconButton(c, "remove-"+ctx+"-"+k, closeIcon, "Togli "+a.setName(k), pal).Tooltip("Togli").Clicked() {
					a.removeSet(ctx, i)
				}
			})
		}
	})
}

// addButton adds a set to a context: those with icons of it, in a popover.
func (a *App) addButton(c *ui.Context, pal *palette, ctx string, keys []string, dark bool) {
	b := ui.ButtonBase(c.Key("add-"+ctx)).Row().Height(24).Padding(0, 8).Gap(4).Radius(7).AlignItems(ui.Center).
		Label("Aggiungi a " + pack.ContextLabel(ctx)).Cursor(ui.CursorPointer).TextColor(pal.Text)
	face(b, pal, pal.Control)
	if b.Hovered() {
		b.Background(pal.ControlHover)
	}
	if b.Clicked() {
		if a.addOpen == ctx {
			a.addOpen = ""
		} else {
			a.addOpen = ctx
		}
	}
	b.Children(func() {
		ui.Icon(c, themeIcon(plusIcon, 16)).Size(12, 12)
		ui.Text(c, "Aggiungi").FontSize(12)
	})
	open := a.addOpen == ctx
	ui.Popover(c, b, &open, func() {
		ui.Column(c).Width(260).MaxHeight(380).Children(func() {
			ui.Scroll(c.Key("add-list-" + ctx)).MaxHeight(380).Children(func() {
				n := 0
				for _, s := range a.sets {
					cnt := len(s.Variant(dark).Icons(ctx))
					if slices.Contains(keys, s.Key) || cnt == 0 {
						continue
					}
					n++
					e := ui.ButtonBase(c.Key("pick-"+ctx+"-"+s.Key)).Row().Padding(6, 10).Gap(8).Radius(6).AlignItems(ui.Center).
						Label("Aggiungi " + s.Name).Cursor(ui.CursorPointer)
					if e.Hovered() {
						e.Background(pal.RowHover)
					}
					if e.Clicked() {
						a.addOpen = ""
						a.addSet(ctx, s.Key)
					}
					e.Children(func() {
						ui.Text(c, s.Name).FontSize(13).TextColor(pal.Text).Grow(1).SingleLine().Ellipsis("…")
						ui.Text(c, itoa(cnt)).FontSize(11.5).FontFeatures("tnum").TextColor(pal.TextFaint)
					})
				}
				if n == 0 {
					ui.Text(c, "Nessun altro set ha icone di questa categoria.").FontSize(12).TextColor(pal.TextMuted).Padding(6, 10)
				}
			})
		})
	})
	if !open && a.addOpen == ctx {
		a.addOpen = ""
	}
}

// iconInfo is the icon selected: where it comes from, and the sets that
// have it too.
func (a *App) iconInfo(c *ui.Context, pal *palette) {
	var p *pack.Pick
	for _, x := range a.res[a.variant()].Picks[a.ctx] {
		if x.Name == a.sel {
			p = x
		}
	}
	if p == nil {
		return
	}
	ui.Row(c).AlignItems(ui.Center).Margin(0, 0, 6, 2).Children(func() {
		ui.Text(c, "Icona selezionata").FontSize(12).FontWeight(600).TextColor(pal.TextMuted).Grow(1)
		if quietIconButton(c, "close-icon", closeIcon, "Chiudi l'icona", pal).Tooltip("Chiudi").Clicked() {
			a.infoOpen = false
		}
	})
	ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
		for i, bg := range []ui.Color{backLight, backDark} {
			res := a.res[i]
			var q *pack.Pick
			for _, x := range res.Picks[a.ctx] {
				if x.Name == a.sel {
					q = x
				}
			}
			ui.Box(c).Size(84, 84).Radius(14).Background(bg).Center().Children(func() {
				if q != nil {
					a.preview(c, q, 64)
				}
			})
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, p.Name).FontSize(13).FontWeight(600).TextColor(pal.Text)
			from := "da " + p.Theme.Name
			ui.Text(c, from).FontSize(12).TextColor(pal.TextMuted)
		})
	})
	if p.Chosen {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Margin(10, 0, 0, 0).Children(func() {
			ui.Text(c, "Scelta a mano, sopra l'ordine dei set.").FontSize(12).TextColor(pal.TextMuted).Grow(1)
			if button(c, "unchoose", "Ripristina", "", false, pal) {
				a.unchoose(a.ctx, p.Name)
			}
		})
	}
	a.alternatives(c, pal, p)
}

// alternatives are the icon as every set that has it draws it: clicking
// one takes the icon from it.
func (a *App) alternatives(c *ui.Context, pal *palette, p *pack.Pick) {
	dark := a.variant() == 1
	var sets []*pack.Set
	for _, s := range a.sets {
		if s.Variant(dark).Has(a.ctx, p.Name) {
			sets = append(sets, s)
		}
	}
	sectionLabel(c, pal, "Prendila da ("+itoa(len(sets))+")")
	fg := ui.Hex("#2b2733")
	if dark {
		fg = ui.Hex("#ece8f3")
	}
	ui.Row(c).Wrap().Gap(6).Children(func() {
		for _, s := range sets {
			on := s == p.Set
			t := ui.ButtonBase(c.Key("alt-"+s.Key)).Column().Width(96).Padding(8, 4, 6, 4).Gap(4).Radius(10).AlignItems(ui.Center).
				Background(a.back()).Label("Alternativa " + s.Name).Tooltip(s.Name + " · " + s.Variant(dark).Dir).Cursor(ui.CursorPointer)
			if on {
				t.Border(2, pal.Accent)
			} else if t.Hovered() {
				t.Border(1.5, fg.Alpha(0.3))
			} else {
				t.Border(1.5, ui.Transparent)
			}
			if t.Clicked() && !on {
				a.choose(a.ctx, p.Name, s.Key)
			}
			t.Children(func() {
				a.preview(c, &pack.Pick{Name: p.Name, Context: a.ctx, Set: s, Theme: s.Variant(dark)}, 40)
				ui.Text(c, s.Name).FontSize(10.5).TextColor(fg.Alpha(0.75)).SingleLine().Ellipsis("…").MaxWidth(88)
			})
		}
	})
}

// outFolder is where the packs are written, at the panel's foot.
func (a *App) outFolder(c *ui.Context, pal *palette) {
	ui.Row(c).Shrink(0).Height(44).Padding(0, 12, 0, 16).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, themeIcon(folderIcon, 16)).Size(15, 15).TextColor(pal.TextMuted).Shrink(0)
		p := homeShort(a.st.OutDir)
		ui.Text(c, p).FontSize(12).TextColor(pal.TextMuted).SingleLine().Ellipsis("…").Grow(1).MinWidth(0).Tooltip(p)
		if quietIconButton(c, "change-out", pencilIcon, "Cambia cartella", pal).Tooltip("Cambia la cartella dei pacchetti").Clicked() {
			a.chooseOutDir(a.win)
		}
	})
}
