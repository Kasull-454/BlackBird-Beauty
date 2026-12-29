// BlackBird Beauty combines icon themes: for each context — apps,
// actions, folders… — the sets to take its icons from, in order, and a
// base set for the rest; it writes the result as two icon themes, light
// and dark. It shares SiC-tty's look.
package main

import (
	"log"
	"runtime/debug"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
)

func main() {
	// A soft ceiling: the analyses leave much garbage, which the collector
	// frees sooner as the heap nears it.
	debug.SetMemoryLimit(768 << 20)
	hostEnv() // in a Flatpak, the host's folders
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	// the app's group in chiyukiappsrc ([App][sic-blackbird-beauty])
	// chooses from the first window: born opaque or see-through as it says
	kde.SetAppID(appID)
	a := newApp()
	mygo.App.WhenReady(func() {
		a.setupMain()
		a.win = a.kapp.NewWindow(mygo.WindowOptions{
			Title:     "BlackBird Beauty",
			Width:     1180,
			Height:    760,
			MinWidth:  420,
			MinHeight: 420,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
		a.kapp.SetMenu(a.menu) // in Plasma's Global Menu, now that the window is there
		a.scan()
	})
	mygo.App.OnSecondInstance(func([]string, string) {
		if a.win != nil {
			a.win.Show()
			a.win.Focus()
		}
	})
	mygo.App.OnWindowAllClosed(func() { mygo.App.Quit() })
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
