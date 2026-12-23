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
)

func main() {
	// A soft ceiling: the analyses leave much garbage, which the collector
	// frees sooner as the heap nears it.
	debug.SetMemoryLimit(768 << 20)
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	a := newApp()
	mygo.App.WhenReady(func() {
		a.win = newWindow(mygo.WindowOptions{
			Title:     "BlackBird Beauty",
			Width:     1180,
			Height:    760,
			MinWidth:  760,
			MinHeight: 480,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
		a.square = a.win.IsMaximized() || a.win.IsFullScreen()
		trackSquare(a.win, &a.square)
		a.win.SetVibrancy(mygo.VibrancySidebar)
		a.setMenu()
		a.watchKDE()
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
