//go:build ignore

package main

import (
	"encoding/json"
	"math"

	"github.com/egoist/mygo/ui"
)

// The start screen: it opens with the app, and with Resetta. It holds the
// general rules, tried on a few apps: how the icons are drawn, where the
// symbols come from, the palette, the shape, the scale, and the themes the
// apps' icons are looked for in. Changes show on those apps alone; Applica
// (Invio) applies them to every app and saves them, Annulla (Esc) puts
// back those it opened with.

// openStart opens the start screen; fromReset proposes to clear the
// choices made by hand too.
func (a *App) openStart(fromReset bool) {
	if a.startOpen {
		return
	}
	d := a.st
	d.Choices = make(map[string]Choice, len(a.st.Choices))
	for k, v := range a.st.Choices {
		d.Choices[k] = v
	}
	a.draft = &d
	a.startOpen = true
	a.resetChoices = fromReset && len(a.st.Choices) > 0
}

// applyStart closes the start screen applying its settings to every app.
func (a *App) applyStart() {
	if a.draft == nil {
		return
	}
	old := *a.draft
	a.draft, a.startOpen = nil, false
	if a.resetChoices {
		a.st.Choices = map[string]Choice{}
	}
	a.resetChoices = false
	a.save()
	switch {
	case old.Theme != a.st.Theme || old.Theme2 != a.st.Theme2:
		a.scan()
	case stateKey(old) != stateKey(a.st):
		a.refreshAll()
	}
}

// cancelStart closes the start screen putting back the settings it
// opened with.
func (a *App) cancelStart() {
	if a.draft == nil {
		return
	}
	a.st = *a.draft
	a.draft, a.startOpen, a.resetChoices = nil, false, false
	for _, it := range a.samples() {
		a.refresh(it, false)
	}
}

// stateKey tells two settings apart.
func stateKey(st state) string {
	data, _ := json.Marshal(st)
	return string(data)
}

func (a *App) startScreen(c *ui.Context, pal *palette) {
	if !a.startOpen {
		return
	}
	panel := ui.DialogBase(c, &a.startOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(pal.overlay)
		panel.Width(760).MaxWidthPercent(94).MaxHeightPercent(92).Radius(cardRadius).Clip().
			LinearGradient(lookFor(c).base)
		floating(panel, pal)
		panel.Children(func() {
			ui.Column(c).Fill().LinearGradient(lookFor(c).glow).Children(func() {
				a.startHeader(c, pal)
				ui.Scroll(c.Key("start-scroll")).Grow(1).MinHeight(0).Padding(4, 24, 16, 24).Children(func() {
					ui.Column(c).Gap(22).Children(func() {
						a.startBody(c, pal)
					})
				})
				a.startFooter(c, pal)
			})
		})
	})
	switch {
	case panel.Dismissed():
		a.cancelStart()
	case a.startOpen && panel.Shortcut(0, ui.KeyEnter):
		a.applyStart()
	}
}

// startHeader shows the apps the rules are tried on, by the title.
func (a *App) startHeader(c *ui.Context, pal *palette) {
	ui.Column(c).Shrink(0).Padding(22, 24, 14, 24).Gap(14).Children(func() {
		ui.Column(c).Gap(5).Children(func() {
			ui.Text(c, "Le icone che mancano a BeautySolar").FontSize(19).FontWeight(650).TextColor(pal.text)
			ui.Text(c, "Le regole per tutte le app, provate su alcune. Invio le applica.").FontSize(12.5).TextColor(pal.textMuted)
		})
		ui.Row(c).Gap(10).Children(func() {
			for _, it := range a.samples() {
				ui.Column(c).Gap(5).AlignItems(ui.Center).Width(112).Children(func() {
					ui.Box(c).Size(96, 96).Radius(18).Background(a.back()).Center().Children(func() {
						if it.thumb != nil {
							ui.Image(c, it.thumb).Size(80, 80)
						} else {
							ui.Spinner(c).Size(14, 14)
						}
					})
					ui.Text(c, it.app.Name).FontSize(11.5).TextColor(pal.textMuted).SingleLine().Ellipsis("…").MaxWidth(112)
				})
			}
			if a.loading {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Spinner(c).Size(14, 14)
					ui.Text(c, "Cerco le app…").FontSize(12).TextColor(pal.textMuted)
				})
			}
		})
	})
}

func (a *App) startBody(c *ui.Context, pal *palette) {
	ui.Column(c).Children(func() {
		groupTitle(c, pal, "Le app senza icona BeautySolar")
		ui.Column(c).Margin(-8, 0, 0, 0).Children(func() {
			a.setPanel(c, pal, nil)
		})
		n := 0
		for _, it := range a.items {
			if a.followsRules(it) {
				n++
			}
		}
		if !a.loading {
			hint(c, pal, "Valgono per le "+itoa(n)+" app che non hai scelto a mano.")
		}
	})
	a.scaleSection(c, pal)
	a.themesSection(c, pal)
	if n := len(a.draftChoices()); n > 0 {
		settingsGroup(c, pal, "Scelte fatte a mano", "", func() {
			settingRow(c, pal, "Azzera le scelte fatte a mano", itoa(n)+" app hanno scelte tutte loro: azzerate, seguono queste regole.", func() {
				toggle(c.Key("reset-choices"), &a.resetChoices, pal)
			})
		})
	}
}

// draftChoices are the choices made by hand, as the start screen found
// them.
func (a *App) draftChoices() map[string]Choice {
	if a.draft != nil {
		return a.draft.Choices
	}
	return a.st.Choices
}

func (a *App) startFooter(c *ui.Context, pal *palette) {
	ui.Row(c).Shrink(0).Padding(12, 24, 18, 24).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "Esc annulla").FontSize(12).TextColor(pal.textFaint)
		ui.Spacer(c)
		if button(c, "start-cancel", "Annulla", "", false, pal) {
			a.cancelStart()
		}
		if defaultButton(c, "start-apply", "Applica", "⏎", true, pal) {
			a.applyStart()
		}
	})
}

// scaleSection sizes the symbols: 100% is the size of BeautySolar's.
func (a *App) scaleSection(c *ui.Context, pal *palette) {
	settingsGroup(c, pal, "Scala del simbolo", "100% è la misura dei simboli di BeautySolar: nel quadrato 6–122 su 128 "+
		"senza sfondo, sette decimi di quello con lo sfondo.", func() {
		pct := math.Round(a.st.scale() * 100)
		settingRow(c, pal, "Scala", itoa(int(pct))+"%", func() {
			if ui.StepSlider(c.Key("scale"), &pct, 60, 130, 1).Label("Scala del simbolo").Width(220).Changed() {
				a.setScale(math.Round(pct))
			}
			if button(c, "scale-100", "100%", "", false, pal) {
				a.setScale(100)
			}
		})
	})
}

func (a *App) setScale(p float64) {
	if p == 100 {
		a.st.Scale = 0
	} else {
		a.st.Scale = p / 100
	}
	a.changed()
	a.refreshAll()
}
