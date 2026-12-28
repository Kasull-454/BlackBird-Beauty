package main

// The windows are kiriGO's (libchiyuki/kirigo): the categories in the
// global drawer, the category's icons in a page, the icon chosen in a
// popover by it; the settings' pages in their own drawer.

import (
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/kirigo"

	"blackbird/internal/pack"
)

// ctxIcons are the categories' icons in the drawer, from the icon theme.
var ctxIcons = map[string]string{
	"apps": "applications-all", "places": "folder", "mimetypes": "text-x-generic", "devices": "drive-harddisk",
	"status": "dialog-information", "actions": "system-run", "categories": "applications-other",
	"emblems": "emblem-favorite", "emotes": "face-smile", "animations": "process-working",
}

// styleName is the kiriGO style the windows wear, as chiyukiappsrc chooses
// it for this app or for all of them: "" is the one like Plasma's.
func styleName() string {
	switch kde.Current().Prefs(appID).Style {
	case "breeze":
		return "Breeze"
	case "darkly":
		return "Darkly"
	case "aurora":
		return "Aurora"
	}
	return "Come Plasma"
}

// appID names the app's group in chiyukiappsrc: [App][sic-blackbird-beauty].
const appID = "sic-blackbird-beauty"

// palOf is the color scheme's colors as the palette BlackBird's own widgets
// draw with: the grid's tiles, the sets' rows, the settings' groups.
func palOf(p kirigo.Palette) *palette {
	white, black := ui.Hex("#ffffff"), ui.Hex("#000000")
	shadow := black.Alpha(0.12)
	if p.Dark {
		shadow = black.Alpha(0.35)
	}
	return &palette{
		Dark: p.Dark,
		Text: p.ViewText, TextMuted: p.MutedText, TextFaint: p.MutedText.Alpha(0.7),
		RowHover: p.Hover.Alpha(0.18), RowSelected: p.Accent.Alpha(0.22),
		Card: p.View, CardShadow: shadow, CardShadow2: shadow.Alpha(0.5), FloatShadow: shadow,
		Control: p.Button, ControlHover: p.Button.Mix(p.Hover, 0.18),
		Divider: p.Separator, Chip: p.ViewText.Alpha(0.06),
		Attention: p.Neutral, Danger: p.Negative, Accent: p.Accent, OK: p.Positive,
		Overlay: black.Alpha(0.3), Popover: p.Window.Mix(white, 0.02),
	}
}

// setupMain readies the main window's kiriGO app, before its window.
func (a *App) setupMain() {
	k := &a.kapp
	k.Title = "BlackBird Beauty"
	k.AppID = appID
	// The bird collapses and expands the sidebar, as StratoTanker's logo;
	// the choice is kept for the next start.
	k.Sidebar = kirigo.Sidebar{
		Collapsible: true, Collapsed: a.st.SidebarCollapsed,
		Logo: birdIcon, Title: "BlackBird Beauty", Footer: a.sidebarFooter,
		OnToggle: func(collapsed bool) {
			a.st.SidebarCollapsed = collapsed
			a.save()
		},
	}
	k.HeaderCenter = func(c *ui.Context) {
		ui.SearchField(c, &a.query).Placeholder("Cerca un'icona").Grow(1).MinWidth(120)
	}
	k.HeaderCenterWidth = 16 * kirigo.DefaultUnits.GridUnit
	k.Frame = a.frame
	a.ctxPage = &kirigo.Page{Key: "ctx", Bare: true, Content: a.ctxContent}
	k.Pages.ReplaceAll(a.ctxPage)
	k.Menu = a.buildMenu()
	k.MenuAtStart = true // the app's menu at the top left, beside the sidebar, as libchiyuki says
	a.menu = k.Menu
}

// view is the main window's view.
func (a *App) view(c *ui.Context) {
	a.kapp.Sidebar.Subtitle = a.st.Recipe.PackName(false) + " · " + a.st.Recipe.PackName(true)
	a.kapp.View(c)
}

// frame sets the drawer and the pages for what the window shows now.
func (a *App) frame(c *ui.Context) {
	if a.toast != "" {
		c.Toast(a.toast)
		a.toast = ""
	}
	a.syncMenu()

	// The categories, each with its sets and how many icons it gives.
	a.kapp.Drawer = a.kapp.Drawer[:0]
	if !a.kapp.Sidebar.Collapsed { // collapsed, the icons alone, without a cut title
		a.kapp.Drawer = append(a.kapp.Drawer, kirigo.Action{Text: "Categorie", Heading: true})
	}
	var res *pack.Resolution
	if !a.loading {
		res = a.res[a.variant()]
	}
	for _, ctx := range pack.Contexts {
		var parts []string
		for _, k := range a.ctxSets(ctx) {
			parts = append(parts, a.setName(k))
		}
		sub := "nessun set"
		if len(parts) > 0 {
			sub = strings.Join(parts, " → ")
		}
		if res != nil {
			sub += " · " + itoa(len(res.Picks[ctx]))
		}
		a.kapp.Drawer = append(a.kapp.Drawer, kirigo.Action{
			Text: pack.ContextLabel(ctx), Icon: ctxIcons[ctx], Subtitle: sub, Checked: a.ctx == ctx, Key: ctx,
			Do: func() {
				if a.ctx != ctx {
					a.ctx, a.sel, a.infoOpen = ctx, "", false
				}
			},
		})
	}

	// The category's page, its actions in the header.
	a.ctxPage.Title = pack.ContextLabel(a.ctx)
	variant, vicon := "Mostra il pacchetto scuro", "weather-clear"
	if a.st.Dark {
		variant, vicon = "Mostra il pacchetto chiaro", "weather-clear-night"
	}
	gen := "Genera"
	switch {
	case a.generating.Load():
		gen = "Genero il " + a.genStep + " " + itoa(int(a.done.Load())) + "/" + itoa(int(a.total.Load()))
	case a.size > 0:
		gen = "Genera · " + mb(a.size)
	}
	a.ctxPage.Actions = []kirigo.Action{
		{Text: variant, Icon: vicon, Do: func() { a.setDark(!a.st.Dark) }},
		{Text: "Scarica set", Icon: "get-hot-new-stuff", Do: a.fetchSets},
		{Text: gen, Do: func() {
			if !a.generating.Load() && !a.loading {
				a.generate()
			}
		}},
	}
}

// toggleSidebar collapses the sidebar to its icons, or expands it (the
// View menu's entry); OnToggle keeps the choice.
func (a *App) toggleSidebar() {
	a.kapp.Sidebar.Toggle()
	if a.win != nil {
		a.win.Invalidate()
	}
}

// settingsEntry opens the settings from the drawer's foot: an entry with
// its icon and text, as StratoTanker's footer entries.
func (a *App) settingsEntry(c *ui.Context, p kirigo.Palette) {
	e := ui.ButtonBase(c.Key("settings-entry")).Height(34).Radius(6).Padding(0, 8).
		Label("Impostazioni").Tooltip("Impostazioni di BlackBird Beauty").Cursor(ui.CursorPointer)
	if e.Hovered() {
		e.Background(p.Hover.Alpha(0.3))
	}
	e.Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Grow(1).Children(func() {
			ui.Icon(c, themeIcon(settingsIcon, 16)).Size(16, 16).TextColor(p.Text)
			ui.Text(c, "Impostazioni").TextColor(p.Text).Grow(1).Ellipsis("…")
		})
	})
	if e.Clicked() {
		a.openSettings()
	}
}

// sidebarFooter is the drawer's foot: the settings, and where the packs
// are written.
func (a *App) sidebarFooter(c *ui.Context, collapsed bool) {
	kp := a.kapp.Palette()
	pal := palOf(kp)
	// The muted lines in the text's color, fainter, as kiriGO's own: the
	// scheme's inactive text is all but lost on a translucent drawer.
	pal.TextMuted, pal.TextFaint = kp.Text.Alpha(0.7), kp.Text.Alpha(0.6)
	if collapsed {
		// In the middle of the collapsed sidebar, as SiC-tty's.
		ui.Column(c).FillWidth().AlignItems(ui.Center).Gap(4).Children(func() {
			if quietIconButton(c, "settings", themeIcon(settingsIcon, 16), "Impostazioni", pal).Tooltip("Impostazioni").Clicked() {
				a.openSettings()
			}
			if quietIconButton(c, "out-folder", folderIcon, "Cartella dei pacchetti", pal).Tooltip(homeShort(a.st.OutDir)).Clicked() {
				a.chooseOutDir(a.win)
			}
		})
		return
	}
	a.settingsEntry(c, kp)
	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, themeIcon(folderIcon, 16)).Size(15, 15).TextColor(pal.TextMuted).Shrink(0)
		p := homeShort(a.st.OutDir)
		ui.Text(c, p).FontSize(12).TextColor(pal.TextMuted).SingleLine().Ellipsis("…").Grow(1).MinWidth(0).Tooltip(p)
		if quietIconButton(c, "change-out", pencilIcon, "Cambia cartella", pal).Tooltip("Cambia la cartella dei pacchetti").Clicked() {
			a.chooseOutDir(a.win)
		}
	})
	if a.loading || a.res[0] == nil {
		return
	}
	if n := len(a.res[a.variant()].Conflicts); n > 0 {
		ui.Text(c, itoa(n)+" icone hanno lo stesso nome in due categorie: le tiene la prima nell'ordine App, Cartelle, Tipi di file…").
			FontSize(11).TextColor(pal.TextFaint).LineHeight(1.35)
	}
}

// ctxContent is the category's page: the filters, the grid of its icons,
// and its sets under them.
func (a *App) ctxContent(c *ui.Context, pc *kirigo.PageContext) {
	pal := palOf(pc.Palette)
	if a.loading || a.res[0] == nil {
		ui.Column(c).Grow(1).Center().Gap(10).Children(func() {
			ui.Spinner(c).Size(18, 18)
			ui.Text(c, "Leggo i set di icone installati…").FontSize(13).TextColor(pal.TextMuted)
		})
		return
	}
	vis := a.visible()
	ui.Column(c).Grow(1).MinHeight(0).Padding(0, 10, 10, 10).Children(func() {
		a.filters(c, pal)
		a.gridArea(c, pal, vis)
		ui.Column(c).Shrink(0).Margin(8, 0, 0, 0).Children(func() {
			a.ctxSection(c, pal, a.ctx)
		})
	})
}

// openSettings opens the settings' window, a kiriGO app of its own.
func (a *App) openSettings() {
	if a.setWin != nil {
		a.setWin.Focus()
		return
	}
	a.setupSettings()
	a.setWin = a.kset.NewWindow(mygo.WindowOptions{
		Title:     "Impostazioni di BlackBird Beauty",
		Width:     860,
		Height:    640,
		MinWidth:  560,
		MinHeight: 440,
		StateKey:  "settings",
		Content:   ui.View(a.settingsView),
	})
	a.setWin.OnClosed(func() { a.setWin = nil })
}

// setupSettings readies the settings' kiriGO app.
func (a *App) setupSettings() {
	k := &a.kset
	k.Title = "Impostazioni"
	k.AppID = appID
	if a.setPageK == nil {
		a.setPageK = &kirigo.Page{Key: "settings", Content: a.settingsContent}
	}
	k.Pages.ReplaceAll(a.setPageK)
	k.Frame = func(c *ui.Context) {
		page := a.currentSettingsPage()
		a.setPageK.Title = page.title
		k.Drawer = k.Drawer[:0]
		for _, p := range settingsPages {
			k.Drawer = append(k.Drawer, kirigo.Action{Text: p.title, Icon: p.themeIcon, Checked: p.id == page.id, Key: p.id,
				Do: func() { a.setPage = p.id }})
		}
	}
}

// settingsView is the settings' window's view.
func (a *App) settingsView(c *ui.Context) {
	if a.setPageK == nil {
		a.setupSettings()
	}
	a.kset.View(c)
}

// settingsContent is the settings page chosen in the drawer.
func (a *App) settingsContent(c *ui.Context, pc *kirigo.PageContext) {
	pal := palOf(pc.Palette)
	ui.Column(c).Gap(22).MaxWidth(660).Children(func() {
		switch a.currentSettingsPage().id {
		case "general":
			a.generalPage(c, pal)
		case "appearance":
			a.appearancePage(c, pal)
		case "about":
			a.aboutPage(c, pal)
		}
	})
}
