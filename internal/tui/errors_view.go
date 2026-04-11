package tui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"bitbucket.org/pryoninc/memctl/internal/service"
)

// openErrorViewerSummary shows a scrollable view: optional summary text plus failure JSON.
func (a *App) openErrorViewerSummary(title, summary string, failures []service.FailureItem, onClose func()) {
	raw, err := json.MarshalIndent(failures, "", "  ")
	if err != nil {
		a.modalError(err.Error())
		return
	}
	text := string(raw)
	if strings.TrimSpace(summary) != "" {
		text = summary + "\n\n" + text
	}
	defaultPath := filepath.Join(os.TempDir(), "memctl-errors.json")

	tv := tview.NewTextView().
		SetDynamicColors(true).
		SetText(text).
		SetScrollable(true)
	tv.SetBorder(true).SetTitle(" " + title + " [dim](E export · C copy · Esc close)[-] ")

	exportPath := defaultPath
	form := tview.NewForm().
		AddInputField("Export path", defaultPath, 64, nil, func(s string) { exportPath = s }).
		AddButton("Write file", func() {
			p := strings.TrimSpace(exportPath)
			if p == "" {
				p = defaultPath
			}
			if err := os.WriteFile(p, []byte(text+"\n"), 0o600); err != nil {
				a.modalError(err.Error())
				return
			}
		}).
		AddButton("Copy to clipboard", func() {
			if err := clipboard.WriteAll(text); err != nil {
				a.modalError(err.Error())
				return
			}
		}).
		AddButton("Close", func() {
			a.pages.RemovePage("errview")
			a.app.SetFocus(a.collectionList)
			if onClose != nil {
				onClose()
			}
		})

	flex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tv, 0, 1, true).
		AddItem(form, 11, 0, false)

	tv.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		switch ev.Key() {
		case tcell.KeyEsc:
			a.pages.RemovePage("errview")
			a.app.SetFocus(a.collectionList)
			if onClose != nil {
				onClose()
			}
			return nil
		}
		if ev.Key() == tcell.KeyRune {
			switch ev.Rune() {
			case 'e', 'E':
				p := strings.TrimSpace(exportPath)
				if p == "" {
					p = defaultPath
				}
				if err := os.WriteFile(p, []byte(text+"\n"), 0o600); err != nil {
					return ev
				}
				return nil
			case 'c', 'C':
				_ = clipboard.WriteAll(text)
				return nil
			}
		}
		return ev
	})

	a.pages.AddPage("errview", flex, true, true)
	a.app.SetFocus(tv)
}
