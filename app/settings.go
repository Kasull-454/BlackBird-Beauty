package main

import (
	_ "embed"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/controls"
	"github.com/Kasull-454/libchiyuki/kde"
)

// The settings window, as SiC-tty's: its pages on the left, each in a
// card of groups of rows.

//go:embed assets/icons/icon.png
var appIcon []byte

var appIconImage = sync.OnceValue(func() ui.ImageSource {
	img, err := ui.DecodeImage(appIcon)
	if err != nil {
		return nil
	}
	return img
})

type settingsPage struct {
	id, title string
	icon      *ui.SVG
}

var settingsPages = []settingsPage{
	{id: "general", title: "Generale", icon: gearIcon},
	{id: "appearance", title: "Aspetto", icon: paintbrushIcon},
	{id: "about", title: "Informazioni", icon: infoIcon},
}

func (a *App) openSettings() {
	if a.setWin != nil {
		a.setWin.Focus()
		return
	}
	a.setWin = newWindow(mygo.WindowOptions{
		Title:     "Impostazioni di BlackBird Beauty",
		Width:     860,
		Height:    640,
		MinWidth:  700,
		MinHeight: 480,
		StateKey:  "settings",
		Content:   ui.View(a.settingsView),
	})
	a.setSquare = a.setWin.IsMaximized()
	trackSquare(a.setWin, &a.setSquare)
	a.setWin.SetVibrancy(mygo.VibrancySidebar)
	a.setWin.OnClosed(func() { a.setWin = nil })
}

func (a *App) scrollOf(id string) *ui.ScrollState {
	if a.setScroll == nil {
		a.setScroll = map[string]*ui.ScrollState{}
	}
	sc := a.setScroll[id]
	if sc == nil {
		sc = &ui.ScrollState{}
		a.setScroll[id] = sc
	}
	return sc
}

func (a *App) settingsView(c *ui.Context) {
	pal := paletteFor(c)
	c.SetTheme(themed(c, pal))
	shape := ui.Column(c).Fill()
	if roundsWindows() && !a.setSquare {
		c.Root().Background(ui.Transparent)
		shape.Radius(cardRadius).Clip().LinearGradient(lookFor(c).base)
	} else {
		c.Root().LinearGradient(lookFor(c).base)
	}
	shape.Children(func() {
		row := ui.Row(c).Fill().AlignItems(ui.Stretch).LinearGradient(lookFor(c).glow)
		row.Children(func() {
			top := float32(18)
			if !ownControls {
				top = topBar
			}
			ui.Column(c).Width(212).Shrink(0).Padding(top, 10, 12, 10).Gap(2).DragWindow().Children(func() {
				ui.Text(c, "Impostazioni").FontSize(15).FontWeight(650).TextColor(pal.text).Padding(0, 10, 10, 10)
				for _, p := range settingsPages {
					a.settingsNav(c, pal, p)
				}
				ui.Spacer(c)
			})
			ui.Column(c).Grow(1).MinWidth(0).Padding(cardGap, cardGap, cardGap, 0).Children(func() {
				card := paned(ui.Column(c).Grow(1).MinHeight(0).Radius(cardRadius).Background(pal.card), pal).Clip()
				card.Children(func() {
					page := a.currentSettingsPage()
					bar := a.bar(pal, a.setWin)
					head := ui.Row(c).Height(headerH).Shrink(0).AlignItems(ui.Center).Padding(0, bar.RightPad(10), 0, bar.LeftPad(24)).DragWindow()
					if head.RightClicked() && kde.IsPlasma() {
						go kde.InvokeKWin(kde.ActionWindowMenu)
					}
					head.Children(func() {
						bar.Left(c)
						ui.Text(c, page.title).FontSize(15).FontWeight(650).TextColor(pal.text)
						ui.Spacer(c)
						bar.Right(c)
					})
					ui.Scroll(c.Key("page-"+page.id)).Grow(1).MinHeight(0).Padding(16, 24, 28, 24).
						TrackScroll(a.scrollOf(page.id)).Children(func() {
						ui.Column(c).Gap(22).MaxWidth(660).Children(func() {
							switch page.id {
							case "general":
								a.generalPage(c, pal)
							case "appearance":
								a.appearancePage(c, pal)
							case "about":
								a.aboutPage(c, pal)
							}
						})
					})
				})
			})
		})
	})
}

func (a *App) currentSettingsPage() settingsPage {
	for _, p := range settingsPages {
		if p.id == a.setPage {
			return p
		}
	}
	return settingsPages[0]
}

func (a *App) settingsNav(c *ui.Context, pal *palette, p settingsPage) {
	sel := a.currentSettingsPage().id == p.id
	item := ui.Row(c.Key("nav-"+p.id)).Height(32).Padding(0, 10).Gap(10).AlignItems(ui.Center).Radius(8).
		Cursor(ui.CursorPointer).Label(p.title)
	if pal.dark {
		item.Border(1, ui.Transparent)
	}
	bg := ui.Transparent
	switch {
	case sel:
		bg = pal.rowSelected
		chosen(item, pal)
	case item.Hovered():
		bg = pal.rowHover
	}
	item.Background(item.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	if (item.Pressed() || item.Clicked()) && !sel {
		a.setPage = p.id
	}
	item.Children(func() {
		ic := ui.Icon(c, themeIcon(p.icon, 16)).Size(15, 15).TextColor(pal.textMuted)
		if sel {
			ic.TextColor(pal.accent)
		}
		ui.Text(c, p.title).FontSize(13.5).TextColor(pal.text).SingleLine()
	})
}

func groupTitle(c *ui.Context, pal *palette, title string) {
	ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(pal.textMuted).Padding(0, 4)
}

// groupRows counts the rows of the group being built, so that a divider
// goes between them.
var groupRows int

func settingsGroup(c *ui.Context, pal *palette, title, note string, fn func()) {
	ui.Column(c).Gap(8).Children(func() {
		if title != "" {
			groupTitle(c, pal, title)
		}
		if fn != nil {
			groupRows = 0
			ui.Column(c).Radius(12).Background(pal.chip).Padding(4, 16).Children(fn)
		}
		if note != "" {
			ui.Text(c, note).FontSize(12).TextColor(pal.textFaint).LineHeight(1.4).Padding(0, 4)
		}
	})
}

func settingRow(c *ui.Context, pal *palette, label, detail string, control func()) {
	if groupRows++; groupRows > 1 {
		ui.Box(c).Height(1).Shrink(0).Background(pal.text.Alpha(0.07))
	}
	row := ui.Row(c.Key("row-"+label)).Padding(11, 0).Gap(16).AlignItems(ui.Center)
	row.Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, label).FontSize(13.5).TextColor(pal.text)
			if detail != "" {
				ui.Text(c, detail).FontSize(12).TextColor(pal.textMuted).LineHeight(1.35)
			}
		})
		ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(control)
	})
}

// segmented chooses one of ids into value: a soft track, the choice a
// lighter fill raised a hair. It reports a new choice.
func segmented(c *ui.Context, key string, value *string, ids, labels []string) bool {
	pal := paletteFor(c)
	i := max(slices.Index(ids, *value), 0)
	track, thumb := ui.RGBA(0, 0, 0, 0.06), ui.Hex("#ffffff")
	if pal.dark {
		track, thumb = ui.RGBA(255, 255, 255, 0.07), ui.RGBA(255, 255, 255, 0.2)
	}
	seg := ui.SegmentedBase(c.Key(key), &i, len(labels))
	seg.Track.Height(24).Padding(2).Radius(7).Background(track).AlignItems(ui.Center).Children(func() {
		for n, label := range labels {
			if n > 0 {
				sep := ui.Box(c).Width(1).Height(12).Shrink(0)
				if n != i && n-1 != i {
					sep.Background(pal.text.Alpha(0.14))
				}
			}
			s := seg.Segment(n).FillHeight().Padding(0, 12).Radius(5).Center().Cursor(ui.CursorPointer).Label(label)
			if n == i {
				s.Background(thumb)
				if pal.dark {
					s.Shadow(0, 1, 1, 0, ui.RGBA(0, 0, 0, 0.25))
				} else {
					s.Shadow(0, 0.5, 1.5, 0, ui.RGBA(0, 0, 0, 0.16)).Shadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.04))
				}
			}
			s.Children(func() {
				ui.Text(c, label).FontSize(12.5).SingleLine().TextColor(pal.text)
			})
		}
	})
	if ids[i] != *value {
		*value = ids[i]
		return true
	}
	return false
}

// homeShort writes a path in the home with ~.
func homeShort(p string) string {
	if h, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, h+"/") {
		return "~" + p[len(h):]
	}
	return p
}

// --- Generale ---

func (a *App) generalPage(c *ui.Context, pal *palette) {
	r := a.st.Recipe
	settingsGroup(c, pal, "Pacchetti", "Ogni pacchetto è due temi di icone, chiaro e scuro, con i file copiati: "+
		"non dipendono dai set da cui vengono.", func() {
		settingRow(c, pal, "Cartella dei pacchetti", homeShort(a.st.OutDir), func() {
			if button(c, "open-out", "Apri", "", false, pal) {
				_ = os.MkdirAll(a.st.OutDir, 0o755)
				mygo.Shell.OpenPath(a.st.OutDir)
			}
			if button(c, "change-out-dir", "Cambia…", "", false, pal) {
				a.chooseOutDir(a.setWin)
			}
		})
		settingRow(c, pal, "Tema di icone del sistema", currentIconTheme(), func() {
			if button(c, "use-light", "Usa "+r.PackName(false), "", false, pal) {
				a.usePack(false)
			}
			if button(c, "use-dark", "Usa "+r.PackName(true), "", false, pal) {
				a.usePack(true)
			}
		})
	})
	settingsGroup(c, pal, "Set di icone", "Si installano dalla finestra di KDE; quando si chiude, li rileggo.", func() {
		settingRow(c, pal, "Set installati", itoa(len(a.sets)), func() {
			if button(c, "fetch-sets-2", "Scarica set", "", false, pal) {
				a.fetchSets()
			}
			if button(c, "rescan", "Rileggi", "", false, pal) {
				a.scan()
			}
		})
	})
}

// --- Aspetto ---

func (a *App) appearancePage(c *ui.Context, pal *palette) {
	if ownControls {
		settingsGroup(c, pal, "Finestra", "", func() {
			settingRow(c, pal, "Pulsanti della finestra", "S 80%, M 100%, L 125%, XL 150%", func() {
				if _, ok := controls.Scales[a.st.WindowButtons]; !ok {
					a.st.WindowButtons = "m"
				}
				if segmented(c, "window-buttons", &a.st.WindowButtons,
					[]string{"s", "m", "l", "xl"}, []string{"S", "M", "L", "XL"}) {
					a.changed()
				}
			})
		})
	}
}

// --- Informazioni ---

func (a *App) aboutPage(c *ui.Context, pal *palette) {
	ui.Column(c).Gap(10).AlignItems(ui.Center).Padding(24, 0).Children(func() {
		ui.Image(c, appIconImage()).Size(64, 64).Label("BlackBird Beauty")
		ui.Text(c, "BlackBird Beauty").FontSize(19).FontWeight(650).TextColor(pal.text)
		ui.Text(c, "Combina pacchetti icone").FontSize(13).TextColor(pal.textMuted)
		ui.Text(c, mygo.App.Version()).FontSize(12).TextColor(pal.textFaint)
	})
	settingsGroup(c, pal, "Riconoscimenti", "Ogni pacchetto elenca in CREDITS.md i set da cui viene, con le loro licenze.", func() {
		creditRow(c, pal, "Kasull-454", "Ideazione e progetto", "")
		creditRow(c, pal, "MyGo", "L'interfaccia", "github.com/egoist/mygo")
	})
}

func creditRow(c *ui.Context, pal *palette, name, what, link string) {
	settingRow(c, pal, name, what, func() {
		if link != "" {
			ui.Link(c, link, "https://"+link).FontSize(12.5)
		}
	})
}

// chooseOutDir asks for the folder the icons are exported into.
func (a *App) chooseOutDir(parent *mygo.Window) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: parent, Title: "Cartella dei pacchetti", DefaultPath: a.st.OutDir, Directory: true,
	})
	if err == nil && len(paths) > 0 {
		a.st.OutDir = filepath.Clean(paths[0])
		a.changed()
	}
}

// currentIconTheme is the system's icon theme, as KDE keeps it.
func currentIconTheme() string {
	out, err := exec.Command("kreadconfig6", "--file", "kdeglobals", "--group", "Icons", "--key", "Theme").Output()
	if err != nil {
		return ""
	}
	if t := strings.TrimSpace(string(out)); t != "" {
		return "Ora: " + t
	}
	return ""
}
