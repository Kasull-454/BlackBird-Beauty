//go:build ignore

package main

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"blackbird/internal/bb"
)

const inspectorW = 392

// The backdrops the icons are tried on: a dark panel's, as BeautySolar is
// made for, and a light one.
var (
	backDark  = ui.Hex("#1f1c26")
	backLight = ui.Hex("#eeecf2")
)

func (a *App) back() ui.Color {
	if a.st.LightBack {
		return backLight
	}
	return backDark
}

func (a *App) view(c *ui.Context) {
	pal := paletteFor(c)
	c.SetTheme(themed(c, pal))
	if a.toast != "" {
		c.Toast(a.toast)
		a.toast = ""
	}
	win := windowBody(c, pal, !a.square)
	win.Children(func() {
		a.header(c, pal)
		ui.Row(c).Grow(1).MinHeight(0).Children(func() {
			a.gridPane(c, pal)
			a.inspector(c, pal)
		})
	})
	a.startScreen(c, pal)
}

// windowBody fills the window with the card's color, rounded as SiC-tty's
// where the view draws the window's shape.
func windowBody(c *ui.Context, pal *palette, rounded bool) ui.Element {
	win := ui.Column(c).Fill().Background(pal.card)
	if roundsWindows() && rounded {
		c.Root().Background(ui.Transparent)
		win.Radius(cardRadius).Clip()
	} else {
		c.Root().Background(pal.card)
	}
	return win
}

func (a *App) header(c *ui.Context, pal *palette) {
	ui.Row(c).Height(headerH).Shrink(0).AlignItems(ui.Center).Padding(0, headerEnd(a.controlScale()), 0, headerLead).Gap(10).DragWindow().Children(func() {
		ui.Icon(c, birdIcon).Size(18, 18).TextColor(pal.accent).Shrink(0)
		ui.Text(c, "Beauty BlackBird").FontSize(14).FontWeight(650).TextColor(pal.text).SingleLine().Shrink(0)
		if !a.loading {
			s := itoa(len(a.items)) + " senza icona BeautySolar · " + itoa(a.covered) + " già coperte"
			if a.base == "" {
				s = "BeautySolar non è installato"
			}
			ui.Text(c, s).FontSize(12).TextColor(pal.textMuted).SingleLine().Shrink(1).MinWidth(0).Ellipsis("…")
		}
		ui.Spacer(c)
		ui.SearchField(c, &a.query).Placeholder("Cerca un'app").Width(200).Shrink(1).MinWidth(120)
		a.backSwitch(c, pal)
		if button(c, "reset-all", "Resetta", "", false, pal) {
			a.openStart(true)
		}
		label := "Genera tutto"
		if a.exporting.Load() {
			label = "Genero " + itoa(int(a.exported.Load())) + "/" + itoa(a.exportN)
		}
		if button(c, "generate-all", label, "", true, pal) && !a.exporting.Load() && !a.loading {
			a.generate(nil)
		}
		if quietIconButton(c, "settings", settingsIcon, "Impostazioni", pal).Tooltip("Impostazioni").Clicked() {
			a.openSettings()
		}
		windowControls(c, pal, a.win, a.controlScale())
	})
}

// backSwitch chooses the backdrop the icons are tried on.
func (a *App) backSwitch(c *ui.Context, pal *palette) {
	v := 0
	if a.st.LightBack {
		v = 1
	}
	seg := ui.SegmentedBase(c, &v, 2)
	seg.Track.Padding(2).Radius(8).Background(pal.chip).Shrink(0).Children(func() {
		for i, ic := range []*ui.SVG{moonIcon, sunIcon} {
			s := seg.Segment(i).Size(30, 24).Radius(6).Center().Label([]string{"Sfondo scuro", "Sfondo chiaro"}[i]).
				Tooltip([]string{"Prova le icone su sfondo scuro", "Prova le icone su sfondo chiaro"}[i]).TextColor(pal.textMuted).Cursor(ui.CursorPointer)
			if i == v {
				face(s, pal, pal.control).TextColor(pal.text)
			}
			s.Children(func() { ui.Icon(c, ic).Size(15, 15) })
		}
	})
	if light := v == 1; light != a.st.LightBack {
		a.st.LightBack = light
		a.save()
	}
}

// visible are the apps the search keeps.
func (a *App) visible() []int {
	q := strings.ToLower(strings.TrimSpace(a.query))
	out := make([]int, 0, len(a.items))
	for i, it := range a.items {
		if q == "" || strings.Contains(strings.ToLower(it.app.Name), q) || strings.Contains(it.app.Slug, q) {
			out = append(out, i)
		}
	}
	return out
}

func (a *App) gridPane(c *ui.Context, pal *palette) {
	ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).AlignSelf(ui.Stretch).Children(func() {
		if a.loading {
			ui.Column(c).Grow(1).Center().Gap(10).Children(func() {
				ui.Spinner(c).Size(18, 18)
				ui.Text(c, "Cerco le app senza icona BeautySolar…").FontSize(13).TextColor(pal.textMuted)
			})
			return
		}
		if len(a.items) == 0 {
			ui.Column(c).Grow(1).Center().Gap(8).Padding(24).Children(func() {
				ui.Text(c, "Tutte le app hanno già un'icona BeautySolar.").FontSize(14).TextColor(pal.text)
			})
			return
		}
		vis := a.visible()
		a.grid.Key = func(i int) any { return a.items[vis[i]].app.Slug }
		ui.GridView(c, &a.grid, len(vis), 124, 150, func(i int) {
			a.tile(c, pal, vis[i])
		}).Grow(1).MinHeight(0).Padding(4, 8, 8, 12)
		ui.Row(c).Shrink(0).Height(30).Padding(0, 16).Gap(8).AlignItems(ui.Center).Children(func() {
			if n, tot := int(a.loaded.Load()), len(a.items); n < tot {
				ui.Spinner(c).Size(11, 11)
				ui.Text(c, "Disegno le icone: "+itoa(n)+" di "+itoa(tot)).FontSize(12).TextColor(pal.textFaint)
			} else if a.byPath > 0 {
				ui.Text(c, itoa(a.byPath)+" app dichiarano l'icona come file: arriveranno con la prossima fase.").FontSize(12).TextColor(pal.textFaint)
			}
		})
	})
}

func (a *App) tile(c *ui.Context, pal *palette, i int) {
	it := a.items[i]
	selected := i == a.sel
	t := ui.ButtonBase(c.Key("tile-"+it.app.Slug)).Column().Grow(1).Margin(4).Padding(8, 6, 6, 6).Gap(6).Radius(12).
		AlignItems(ui.Center).Label(it.app.Name).Cursor(ui.CursorPointer)
	bg := ui.Transparent
	switch {
	case selected:
		bg = pal.rowSelected
		chosen(t, pal)
	case t.Hovered():
		bg = pal.rowHover
	}
	t.Background(t.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	if (t.Pressed() || t.Clicked()) && a.sel != i {
		a.sel = i
	}
	t.Children(func() {
		ui.Box(c).Size(96, 96).Shrink(0).Radius(18).Background(a.back()).Center().Children(func() {
			switch {
			case it.thumb != nil:
				ui.Image(c, it.thumb).Size(80, 80)
			case it.ready:
				ui.Icon(c, warningIcon).Size(18, 18).TextColor(pal.textFaint)
			default:
				ui.Spinner(c).Size(14, 14)
			}
			if !a.followsRules(it) {
				ui.Box(c).Absolute().Top(5).Right(5).Size(9, 9).Radius(4.5).Background(pal.accent).
					Border(1.5, pal.card).Label("Scelta a mano")
			}
		})
		ui.Text(c, it.app.Name).FontSize(12).TextColor(pal.text).SingleLine().Ellipsis("…").MaxWidth(110).TextAlign(ui.Center)
	})
}

func (a *App) selected() *item {
	if a.sel < 0 || a.sel >= len(a.items) {
		return nil
	}
	return a.items[a.sel]
}

func (a *App) inspector(c *ui.Context, pal *palette) {
	panel := ui.Column(c.Key("inspector")).Width(inspectorW).Shrink(0).AlignSelf(ui.Stretch).Margin(0, 8, 8, 0).Radius(cardRadius - 4).Clip()
	panel.LinearGradient(lookFor(c).base)
	raised(panel, pal)
	panel.Children(func() {
		it := a.selected()
		ui.Scroll(c.Key("inspector-scroll")).Grow(1).MinHeight(0).Padding(18, 18, 12, 18).Children(func() {
			if it == nil {
				ui.Text(c, "Scegli un'app a sinistra.").FontSize(13).TextColor(pal.textMuted)
				return
			}
			a.details(c, pal, it)
		})
		a.outFolder(c, pal)
	})
}

func sectionLabel(c *ui.Context, pal *palette, s string) {
	ui.Text(c, s).FontSize(12).FontWeight(600).TextColor(pal.textMuted).Margin(14, 0, 6, 2)
}

func hint(c *ui.Context, pal *palette, s string) {
	ui.Text(c, s).FontSize(12).TextColor(pal.textMuted).LineHeight(1.4).Margin(8, 2, 0, 2)
}

func (a *App) details(c *ui.Context, pal *palette, it *item) {
	ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(44, 44).Shrink(0).Children(func() {
			if it.orig != nil {
				ui.Image(c, it.orig).Size(44, 44)
			}
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, it.app.Name).FontSize(17).FontWeight(650).TextColor(pal.text).SingleLine().Ellipsis("…")
			sub := "Icona " + bb.IconName(it.app)
			if it.profile != nil {
				sub += " · simbolo: " + strings.ToLower(bb.MethodLabel(it.src.monoMethod()))
			}
			ui.Text(c, sub).FontSize(12).TextColor(pal.textMuted).SingleLine().Ellipsis("…")
		})
	})
	if it.app.Source != "" {
		ui.Text(c, it.app.Source).FontSize(11).TextColor(pal.textFaint).SingleLine().Ellipsis("…").Margin(8, 0, 0, 0).Tooltip(it.app.Source)
	}
	if it.loadErr != "" {
		ui.Row(c).Gap(8).Padding(10, 12).Radius(8).Background(pal.chip).Margin(10, 0, 0, 0).Children(func() {
			ui.Icon(c, warningIcon).Size(15, 15).TextColor(pal.attention).Shrink(0)
			ui.Text(c, "Non riesco a leggere l'icona: "+it.loadErr).FontSize(12.5).TextColor(pal.text).Grow(1).MinWidth(0)
		})
		return
	}
	a.previews(c, pal, it)
	a.setPanel(c, pal, it)
	if a.followsRules(it) {
		hint(c, pal, "Segue le regole della schermata iniziale (Resetta). Cambiando qui vale solo per lei; Ripristina torna alle regole.")
	}
	ui.Row(c).Gap(8).Margin(18, 0, 4, 0).Children(func() {
		if button(c, "generate-one", "Genera questa", "", false, pal) && !a.exporting.Load() {
			a.generate(it)
		}
		if !a.followsRules(it) && button(c, "reset", "Ripristina", "", false, pal) {
			a.setOwn(it, Choice{})
		}
	})
}

// previews are an app's icon on the dark backdrop and the light one.
func (a *App) previews(c *ui.Context, pal *palette, it *item) {
	ui.Row(c).Gap(12).Margin(14, 0, 0, 0).Justify(ui.Center).Children(func() {
		for i, bg := range []ui.Color{backDark, backLight} {
			ui.Column(c).Gap(4).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(160, 160).Radius(22).Background(bg).Center().Children(func() {
					if it.thumb != nil {
						ui.Image(c, it.thumb).Size(128, 128)
					} else {
						ui.Spinner(c).Size(16, 16)
					}
				})
				ui.Text(c, []string{"Su sfondo scuro", "Su sfondo chiaro"}[i]).FontSize(11.5).TextColor(pal.textFaint)
			})
		}
	})
}

// setPanel chooses how an icon is drawn: for one app, or the general
// rules for none, with the same controls. sample is the app the rules'
// tiles show.
func (a *App) setPanel(c *ui.Context, pal *palette, it *item) {
	ch := a.choiceFor(it)
	own := a.own(it)
	set := func(fn func(*Choice)) {
		o := own
		fn(&o)
		a.setOwn(it, o)
	}
	// auto is an automatic value for a field: for one app over a rule
	// that sets it, said so.
	auto := func(rule string) string {
		if it != nil && rule != "" {
			return autoKey
		}
		return ""
	}
	show := it
	if show == nil {
		if s := a.samples(); len(s) > 0 {
			show = s[0]
		}
	}

	sectionLabel(c, pal, "Resa")
	ui.Row(c).Gap(8).Children(func() {
		for i, name := range []string{"Simbolo a gradiente", "A colori"} {
			m := []string{ModeSymbol, ModeColor}[i]
			a.optionTile(c, pal, show, i, name, ch.Mode == m, func() {
				if ch.Mode != m {
					set(func(o *Choice) { o.Mode = m })
				}
			})
		}
	})

	sectionLabel(c, pal, "Simbolo da")
	src := 0
	if ch.Theme != "" {
		src = 1
	}
	if ui.Segmented(c.Key("symbol-source"), &src, "Icona originale", "Da un set di icone").Changed() {
		if src == 0 {
			set(func(o *Choice) { o.Theme = auto(a.st.Rules.Theme) })
		} else if t := a.defaultSet(); t != "" {
			set(func(o *Choice) { o.Theme = t })
		}
	}
	if src == 1 {
		names, byDir, dirOf := a.themeChoices()
		cur, ok := byDir[ch.Theme]
		if !ok {
			cur = ch.Theme
			names = append(names, cur)
		}
		ui.Column(c).Margin(8, 0, 0, 0).Children(func() {
			if ui.Select(c.Key("symbol-set"), &cur, names).Label("Set di icone").Grow(1).Changed() {
				if d := dirOf[cur]; d != "" {
					set(func(o *Choice) { o.Theme = d })
				}
			}
		})
		hint(c, pal, "Dal set prendo la sua monocromatica, se c'è, se no il profilo della sua icona a colori; quello che il set non ha resta dell'app.")
	}

	if ch.Mode == ModeSymbol {
		sectionLabel(c, pal, "Sfondo")
		shape := ch.Shape
		labels := []string{"Automatico", "Cerchio", "Quadrato", "Nessuno"}
		if it != nil && ch.Shape == ShapeAuto {
			labels[0] = "Auto · " + map[bb.Shape]string{bb.ShapeCircle: "cerchio", bb.ShapeRound: "quadrato", bb.ShapeNone: "nessuno"}[it.shape]
		}
		if segmented(c, "shape", &shape, []string{ShapeAuto, ShapeCircle, ShapeRound, ShapeNone}, labels) {
			if shape == ShapeAuto {
				shape = auto(a.st.Rules.Shape)
			}
			set(func(o *Choice) { o.Shape = shape })
		}
	}

	sectionLabel(c, pal, "Tavolozza")
	a.swatches(c, pal, it, ch, func(key string) {
		if key == "" {
			key = auto(a.st.Rules.Palette)
		}
		set(func(o *Choice) { o.Palette = key })
	})
}

// swatches choose one of BeautySolar's palettes, or the one nearest the
// icon's hue.
func (a *App) swatches(c *ui.Context, pal *palette, it *item, ch Choice, pick func(string)) {
	ui.Row(c).Wrap().Gap(6).Children(func() {
		auto := ui.ButtonBase(c.Key("pal-auto")).Height(30).Padding(0, 10).Radius(15).Center().Label("Tavolozza automatica").
			Tooltip("La più vicina alla tinta dell'icona").Cursor(ui.CursorPointer)
		if ch.Palette == "" {
			auto.Background(pal.rowSelected).Border(1.5, pal.accent)
		} else {
			auto.Background(pal.chip).Border(1.5, ui.Transparent)
		}
		if auto.Clicked() && ch.Palette != "" {
			pick("")
		}
		auto.Children(func() {
			ui.Text(c, "Automatica").FontSize(12).TextColor(pal.text)
		})
		cur := ch.Palette
		if cur == "" && it != nil {
			cur = it.palette
		}
		for _, p := range a.palettes {
			key := p.Key()
			stops := make([]ui.GradientStop, len(p.Stops))
			for i, s := range p.Stops {
				stops[i] = ui.GradientStop{Color: ui.Hex(s.Hex()), At: float32(s.At)}
			}
			b := ui.ButtonBase(c.Key("pal-"+key)).Size(30, 30).Radius(15).Label("Tavolozza " + key).Tooltip(key).Cursor(ui.CursorPointer)
			b.LinearGradient(ui.LinearGradient{Angle: 225, Stops: stops})
			switch {
			case key == ch.Palette:
				b.Border(2.5, pal.text)
			case key == cur:
				b.Border(1.5, pal.text.Alpha(0.5))
			}
			if b.Clicked() && key != ch.Palette {
				pick(key)
			}
		}
	})
}

// defaultSet is the icon set "Da un set" starts from: BeautyBeam, if
// there, then Papirus.
func (a *App) defaultSet() string {
	for _, want := range []string{"BeautyBeam", "Papirus"} {
		for _, th := range a.themes {
			if th.Dir == want {
				return want
			}
		}
	}
	if len(a.themes) > 0 {
		return a.themes[0].Dir
	}
	return ""
}

func (a *App) optionTile(c *ui.Context, pal *palette, it *item, i int, name string, on bool, fn func()) {
	t := ui.ButtonBase(c.Key("opt-"+itoa(i))).Column().Grow(1).Basis(0).Padding(8, 4, 8, 4).Gap(6).Radius(10).
		AlignItems(ui.Center).Label(name).Cursor(ui.CursorPointer)
	bg := pal.chip
	if t.Hovered() {
		bg = pal.rowHover.Mix(pal.chip, 0.3)
	}
	if on {
		bg = pal.rowSelected
		t.Border(1.5, pal.accent)
	} else {
		t.Border(1.5, ui.Transparent)
	}
	t.Background(t.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	if t.Clicked() {
		fn()
	}
	t.Children(func() {
		ui.Box(c).Size(84, 84).Radius(14).Background(a.back()).Center().Children(func() {
			if it != nil && it.options[i] != nil {
				ui.Image(c, it.options[i]).Size(70, 70)
			} else {
				ui.Spinner(c).Size(14, 14)
			}
		})
		fg := pal.textMuted
		if on {
			fg = pal.text
		}
		ui.Text(c, name).FontSize(12).FontWeight(550).TextColor(fg).SingleLine()
	})
}

// outFolder is where the theme is written, at the panel's foot.
func (a *App) outFolder(c *ui.Context, pal *palette) {
	ui.Row(c).Shrink(0).Height(44).Padding(0, 12, 0, 16).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, folderIcon).Size(15, 15).TextColor(pal.textMuted).Shrink(0)
		p := homeShort(a.st.OutDir) + "/" + bb.ThemeDir
		ui.Text(c, p).FontSize(12).TextColor(pal.textMuted).SingleLine().Ellipsis("…").Grow(1).MinWidth(0).Tooltip(p)
		if quietIconButton(c, "change-out", pencilIcon, "Cambia cartella", pal).Tooltip("Cambia la cartella delle icone").Clicked() {
			a.chooseOutDir(a.win)
		}
	})
}
