package tui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// openDiscoveryURLPicker shows a scrollable list of discovered URLs with [x]/[ ] toggles (Space).
// onDone receives the subset the user left checked. onCancel is called if the user cancels.
func (a *App) openDiscoveryURLPicker(parent *tview.Pages, pageName string, urls []string, onDone func([]string), onCancel func()) {
	if len(urls) == 0 {
		if onCancel != nil {
			onCancel()
		}
		return
	}

	state := make([]bool, len(urls))
	for i := range state {
		state[i] = true
	}

	list := tview.NewList().ShowSecondaryText(false)
	refresh := func() {
		list.Clear()
		for i, u := range urls {
			mark := "[ ]"
			if state[i] {
				mark = "[x]"
			}
			list.AddItem(mark+" "+u, "", 0, nil)
		}
	}
	refresh()

	list.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		if ev.Key() == tcell.KeyRune && ev.Rune() == ' ' {
			i := list.GetCurrentItem()
			if i >= 0 && i < len(state) {
				state[i] = !state[i]
				refresh()
			}
			return nil
		}
		return ev
	})

	form := tview.NewForm().
		AddButton("Select all", func() {
			for i := range state {
				state[i] = true
			}
			refresh()
		}).
		AddButton("Select none", func() {
			for i := range state {
				state[i] = false
			}
			refresh()
		}).
		AddButton("Continue", func() {
			var out []string
			for i, on := range state {
				if on {
					out = append(out, urls[i])
				}
			}
			if len(out) == 0 {
				return
			}
			parent.RemovePage(pageName)
			if onDone != nil {
				onDone(out)
			}
		}).
		AddButton("Cancel", func() {
			parent.RemovePage(pageName)
			if onCancel != nil {
				onCancel()
			}
		})

	flex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(list, 0, 1, true).
		AddItem(form, 7, 0, false)
	flex.SetBorder(true).SetTitle(" Discovery preview — Space toggles, Continue submits ")

	parent.AddPage(pageName, flex, true, true)
	a.app.SetFocus(list)
}
