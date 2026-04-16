package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/auth"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/spf13/viper"
)

// Run starts the interactive TUI (blocking).
func Run(ctx context.Context) error {
	client, err := api.NewClient(ctx)
	if err != nil {
		return err
	}
	app := &App{
		ctx:            ctx,
		client:         client,
		defaultCode:    viper.GetString("defaults.code_name"),
		collectionIDs:  []string{},
		pages:          tview.NewPages(),
		app:            tview.NewApplication(),
		mainFlex:       nil,
		collectionList: tview.NewList().ShowSecondaryText(false),
		detailView:     tview.NewTextView().SetDynamicColors(true).SetWordWrap(true),
		statusBar:      tview.NewTextView().SetDynamicColors(true),
	}
	if strings.TrimSpace(app.defaultCode) == "" {
		app.defaultCode = "Ge"
	}

	if err := app.initStatusBar(); err != nil {
		return err
	}

	app.collectionList.SetBorder(true).SetTitle(" Collections ")
	app.collectionList.SetSelectedFunc(func(i int, name, sec string, _ rune) {
		app.showCollectionDetail(i)
	})

	app.detailView.SetBorder(true).SetTitle(" Detail ")
	app.detailView.SetText("Select a collection.\n[yellow]N[white] new · [yellow]A[white] add sources · [yellow]R[white] refresh · [yellow]D[white] delete · [yellow]Q[white] quit")

	left := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(app.collectionList, 0, 1, true).
		AddItem(app.statusBar, 1, 0, false)

	app.mainFlex = tview.NewFlex().SetDirection(tview.FlexColumn).
		AddItem(left, 36, 0, true).
		AddItem(app.detailView, 0, 1, false)

	app.pages.AddPage("main", app.mainFlex, true, true)

	app.app.SetRoot(app.pages, true).SetFocus(app.collectionList)

	app.app.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		switch ev.Key() {
		case tcell.KeyCtrlC:
			app.app.Stop()
			return nil
		}
		// Global letter shortcuts apply only on the main screen. Otherwise they
		// steal keys from forms and text areas (e.g. "n" in a name, "r" in "Research").
		if name, _ := app.pages.GetFrontPage(); name != "main" {
			return ev
		}
		if ev.Key() == tcell.KeyRune {
			switch ev.Rune() {
			case 'q', 'Q':
				app.app.Stop()
				return nil
			case 'r', 'R':
				_ = app.reloadCollections()
				return nil
			case 'n', 'N':
				app.openCreateWizard()
				return nil
			case 'a', 'A':
				app.openAddSources()
				return nil
			case 'd', 'D':
				app.confirmDelete()
				return nil
			}
		}
		return ev
	})

	if err := app.reloadCollections(); err != nil {
		app.modalError(err.Error())
	}

	return app.app.Run()
}

// App holds TUI state.
type App struct {
	ctx             context.Context
	client          *api.Client
	defaultCode     string
	collectionIDs   []string
	collectionNames []string

	app            *tview.Application
	pages          *tview.Pages
	mainFlex       *tview.Flex
	collectionList *tview.List
	detailView     *tview.TextView
	statusBar      *tview.TextView
}

func (a *App) initStatusBar() error {
	base := auth.APIBaseURL()
	tok, _, err := auth.ResolveAccessToken(a.ctx)
	if err != nil {
		return err
	}
	u, err := auth.FetchCurrentUser(a.ctx, base, tok, nil)
	if err != nil {
		a.statusBar.SetText(fmt.Sprintf("[::b]%s[-] | user: [yellow]unknown[-] | code [steelblue]%s[-]", base, a.defaultCode))
		return nil
	}
	email := api.StringField(u, "email", "preferred_username", "name")
	if email == "" {
		email = "?"
	}
	a.statusBar.SetText(fmt.Sprintf("[::b]%s[-] | [steelblue]%s[-] | code [steelblue]%s[-]", base, email, a.defaultCode))
	return nil
}

func (a *App) reloadCollections() error {
	a.collectionIDs = nil
	a.collectionNames = nil
	a.collectionList.Clear()
	items, err := a.client.ListAllCollections(a.ctx)
	if err != nil {
		return err
	}
	for _, c := range items {
		d := api.UnwrapData(c)
		id := api.StringField(d, "collection_id", "collectionId", "kd_succession_id", "id")
		name := api.StringField(d, "display_name", "displayName", "name")
		if name == "" {
			name = id
		}
		if id == "" {
			continue
		}
		a.collectionIDs = append(a.collectionIDs, id)
		a.collectionNames = append(a.collectionNames, name)
		a.collectionList.AddItem(name, id, 0, nil)
	}
	if a.collectionList.GetItemCount() == 0 {
		a.detailView.SetText("No collections. Press [yellow]N[white] to create one.")
	} else {
		a.collectionList.SetCurrentItem(0)
		a.showCollectionDetail(0)
	}
	return nil
}

func (a *App) showCollectionDetail(idx int) {
	if idx < 0 || idx >= len(a.collectionIDs) {
		return
	}
	id := a.collectionIDs[idx]
	show, err := a.client.CollectionShow(a.ctx, id)
	if err != nil {
		a.detailView.SetText("Error: " + err.Error())
		return
	}
	b, err := json.MarshalIndent(show, "", "  ")
	if err != nil {
		a.detailView.SetText(err.Error())
		return
	}
	a.detailView.SetText(string(b))
}

func (a *App) selectedCollectionID() string {
	i := a.collectionList.GetCurrentItem()
	if i < 0 || i >= len(a.collectionIDs) {
		return ""
	}
	return a.collectionIDs[i]
}

func (a *App) modalError(msg string) {
	m := tview.NewModal().SetText(msg).AddButtons([]string{"OK"}).SetDoneFunc(func(_ int, _ string) {
		a.pages.RemovePage("modal")
		a.app.SetFocus(a.collectionList)
	})
	a.pages.AddPage("modal", m, true, false)
	a.app.SetFocus(m)
}

func (a *App) modalInfo(msg string, onClose func()) {
	m := tview.NewModal().SetText(msg).AddButtons([]string{"OK"}).SetDoneFunc(func(_ int, _ string) {
		a.pages.RemovePage("modal")
		a.app.SetFocus(a.collectionList)
		if onClose != nil {
			onClose()
		}
	})
	a.pages.AddPage("modal", m, true, false)
	a.app.SetFocus(m)
}
