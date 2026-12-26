package main

import (
	"os"
	"strconv"

	"github.com/egoist/mygo"

	"blackbird/internal/pack"
)

// The app's menu: kiriGO publishes it in Plasma's Global Menu and in the
// header's application menu button, and puts it in GTK's menu bar, hidden,
// for its shortcuts.

// buildMenu is the app's menu: File, Visualizza, Pacchetto, Aiuto.
func (a *App) buildMenu() *mygo.Menu {
	do := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) {
			fn()
			a.redraw()
		}
	}
	r := a.st.Recipe
	var cats []*mygo.MenuItem
	for i, ctx := range pack.Contexts {
		it := &mygo.MenuItem{ID: "ctx-" + ctx, Label: pack.ContextLabel(ctx), Type: mygo.MenuItemRadio,
			Checked: a.ctx == ctx, Click: do(func() { a.ctx, a.sel, a.infoOpen = ctx, "", false })}
		if i < 10 {
			it.Accelerator = "CmdOrCtrl+" + strconv.Itoa((i+1)%10)
		}
		cats = append(cats, it)
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: "File", Submenu: []*mygo.MenuItem{
			{Label: "Genera i pacchetti", Accelerator: "CmdOrCtrl+G", Click: do(a.generate)},
			{Label: "Scarica set…", Click: do(a.fetchSets)},
			{Label: "Rileggi i set", Accelerator: "F5", Click: do(a.scan)},
			mygo.Separator(),
			{Label: "Apri la cartella dei pacchetti", Click: do(func() {
				_ = os.MkdirAll(a.st.OutDir, 0o755)
				mygo.Shell.OpenPath(a.st.OutDir)
			})},
			mygo.Separator(),
			{Label: "Impostazioni…", Accelerator: "CmdOrCtrl+,", Click: do(a.openSettings)},
			mygo.Separator(),
			{Role: mygo.RoleQuit, Label: "Esci", Accelerator: "CmdOrCtrl+Q"},
		}},
		{Label: "Visualizza", Submenu: []*mygo.MenuItem{
			{ID: "light", Label: "Pacchetto chiaro", Type: mygo.MenuItemRadio, Checked: !a.st.Dark,
				Click: do(func() { a.setDark(false) })},
			{ID: "dark", Label: "Pacchetto scuro", Type: mygo.MenuItemRadio, Checked: a.st.Dark,
				Click: do(func() { a.setDark(true) })},
			mygo.Separator(),
			{Label: "Categoria", Submenu: cats},
			mygo.Separator(),
			{Label: "Riduci o estendi la barra laterale", Accelerator: "CmdOrCtrl+B",
				Click: func(*mygo.MenuItem, *mygo.Window) { a.toggleSidebar() }},
			{Role: mygo.RoleToggleFullScreen, Label: "Schermo intero", Accelerator: "F11"},
		}},
		{Label: "Pacchetto", Submenu: []*mygo.MenuItem{
			{Label: "Usa " + r.PackName(false) + " come tema di icone", Click: do(func() { a.usePack(false) })},
			{Label: "Usa " + r.PackName(true) + " come tema di icone", Click: do(func() { a.usePack(true) })},
		}},
		{Label: "Aiuto", Submenu: []*mygo.MenuItem{
			{Label: "Informazioni su BlackBird Beauty", Click: do(func() {
				a.setPage = "about"
				a.openSettings()
				if a.setWin != nil {
					a.setWin.Invalidate()
				}
			})},
		}},
	})
}

// syncMenu keeps the menu's radio items on what the window shows, as the
// variant or the category change from the window itself.
func (a *App) syncMenu() {
	if a.menu == nil {
		return
	}
	changed := false
	set := func(id string, on bool) {
		if it := a.menu.ItemByID(id); it != nil && it.Checked != on {
			it.SetChecked(on)
			changed = true
		}
	}
	set("light", !a.st.Dark)
	set("dark", a.st.Dark)
	for _, ctx := range pack.Contexts {
		set("ctx-"+ctx, a.ctx == ctx)
	}
	if changed && a.kapp.Window != nil {
		a.kapp.SetMenu(a.menu) // the same menu again: Plasma reads its items anew
	}
}

// setDark shows the dark or the light pack.
func (a *App) setDark(dark bool) {
	if a.st.Dark != dark {
		a.st.Dark = dark
		a.save()
	}
}

// redraw draws the windows again, after a menu's action.
func (a *App) redraw() {
	for _, w := range []*mygo.Window{a.win, a.setWin} {
		if w != nil {
			w.Invalidate()
		}
	}
}
