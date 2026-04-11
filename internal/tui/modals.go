package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/discovery"
	"bitbucket.org/pryoninc/memctl/internal/service"
	"github.com/rivo/tview"
)

func (a *App) openAddSources() {
	cid := a.selectedCollectionID()
	if cid == "" {
		a.modalError("Select a collection first.")
		return
	}

	col, err := a.client.GetCollection(a.ctx, cid)
	if err != nil {
		a.modalError(err.Error())
		return
	}
	title := api.StringField(api.UnwrapData(col), "display_name", "displayName")
	if title == "" {
		title = cid
	}
	dom, err := a.client.GetCollectionActiveDomain(a.ctx, cid)
	if err != nil {
		a.modalError(err.Error())
		return
	}
	ancestor, err := api.DomainIDFromCollectionDomain(dom)
	if err != nil {
		a.modalError(err.Error())
		return
	}

	var urlsText string
	var asRoot bool

	form := tview.NewForm().
		AddCheckbox("Treat each line as a root URL (discover children first)", false, func(checked bool) {
			asRoot = checked
		}).
		AddTextArea("Source URLs (one per line)", "", 60, 8, 0, func(s string) { urlsText = s }).
		AddButton("Submit", func() {
			lines := splitLines(urlsText)
			if len(lines) == 0 {
				return
			}
			a.pages.RemovePage("modal")
			if asRoot {
				go a.addSourcesDiscoverThenSubmit(cid, title, ancestor, lines)
				return
			}
			go a.runAddSourcesWithURLs(cid, title, ancestor, lines)
		}).
		AddButton("Cancel", func() {
			a.pages.RemovePage("modal")
			a.app.SetFocus(a.collectionList)
		})
	form.SetBorder(true).SetTitle(" Add sources — " + title + " ")

	a.pages.AddPage("modal", form, true, true)
	a.app.SetFocus(form)
}

func (a *App) addSourcesDiscoverThenSubmit(collectionID, title, ancestor string, roots []string) {
	ctx, cancel := context.WithTimeout(a.ctx, 60*time.Minute)
	defer cancel()

	opts := discoveryOptsFromConfig()
	var merged []string
	for _, root := range roots {
		res, err := discovery.DiscoverRoot(ctx, a.client, root, opts)
		if err != nil {
			a.app.QueueUpdateDraw(func() { a.modalError(err.Error()) })
			return
		}
		merged = append(merged, res.URLs...)
	}
	merged = discovery.DedupeURLs(merged)
	if len(merged) == 0 {
		a.app.QueueUpdateDraw(func() { a.modalError("discovery returned no URLs") })
		return
	}

	a.app.QueueUpdateDraw(func() {
		a.openDiscoveryURLPicker(a.pages, "discovery-pick", merged, func(selected []string) {
			go a.runAddSourcesWithURLs(collectionID, title, ancestor, selected)
		}, func() {
			a.app.SetFocus(a.collectionList)
		})
	})
}

func (a *App) runAddSourcesWithURLs(collectionID, title, ancestor string, urls []string) {
	ctx, cancel := context.WithTimeout(a.ctx, 60*time.Minute)
	defer cancel()

	if err := service.ValidateCodeName(a.defaultCode); err != nil {
		a.app.QueueUpdateDraw(func() { a.modalError(err.Error()) })
		return
	}

	fail := func(err error) {
		a.app.QueueUpdateDraw(func() { a.modalError(err.Error()) })
	}
	if len(urls) == 0 {
		fail(fmt.Errorf("at least one URL is required"))
		return
	}

	inputs := make([]service.SourceInput, 0, len(urls))
	for _, u := range urls {
		inputs = append(inputs, service.SourceInput{URL: u})
	}
	inputs = service.EnrichSourcesWithOrgServices(ctx, a.client, inputs)

	body, err := service.BuildNextVersionBody(service.NextVersionSpec{
		DisplayName:               title,
		CollectionID:              collectionID,
		AncestorKnowledgeDomainID: ancestor,
		CodeName:                  a.defaultCode,
		Mode:                      "INGEST_CHANGED_CONTENTS",
		Sources:                   inputs,
	})
	if err != nil {
		fail(err)
		return
	}
	raw, err := a.client.CreateNextVersionWithSources(ctx, body)
	if err != nil {
		fail(err)
		return
	}
	kid := api.ExtractKnowledgeDomainID(raw)
	if kid == "" {
		fail(fmt.Errorf("missing knowledge_domain_id"))
		return
	}

	tvReady := make(chan *tview.TextView, 1)
	go func() {
		tv := <-tvReady
		defer func() {
			a.app.QueueUpdateDraw(func() {
				a.pages.RemovePage("ingest-progress")
			})
		}()
		if err := a.watchDomainProgress(ctx, kid, tv); err != nil {
			a.app.QueueUpdateDraw(func() { a.modalError(err.Error()) })
			return
		}
		outcome, err := service.CollectIngestionOutcome(ctx, a.client, kid)
		if err != nil {
			a.app.QueueUpdateDraw(func() { a.modalError(err.Error()) })
			return
		}
		if outcome.ShouldActivate() {
			patch := map[string]any{
				"collection_id":       collectionID,
				"knowledge_domain_id": kid,
			}
			b, err := json.Marshal(patch)
			if err != nil {
				a.app.QueueUpdateDraw(func() { a.modalError(err.Error()) })
				return
			}
			if _, err := a.client.SetActiveDomain(ctx, collectionID, b); err != nil {
				a.app.QueueUpdateDraw(func() { a.modalError(err.Error()) })
				return
			}
		}

		summary := fmt.Sprintf("Added sources.\n%d succeeded, %d failed.", outcome.Ingested, outcome.Failed)
		if outcome.CLIExitCode() == 3 {
			summary += "\nPartial success (some failures)."
		}

		a.app.QueueUpdateDraw(func() {
			if len(outcome.Failures) > 0 {
				a.openErrorViewerSummary("Ingestion failures", summary, outcome.Failures, func() {
					_ = a.reloadCollections()
					a.showCollectionDetail(a.collectionList.GetCurrentItem())
				})
			} else {
				a.modalInfo(summary, func() {
					_ = a.reloadCollections()
					a.showCollectionDetail(a.collectionList.GetCurrentItem())
				})
			}
		})
	}()

	a.app.QueueUpdateDraw(func() {
		tv := tview.NewTextView().SetDynamicColors(true).SetScrollable(true)
		tv.SetBorder(true).SetTitle(" Ingestion progress ")
		flex := tview.NewFlex().AddItem(tv, 0, 1, true)
		a.pages.AddPage("ingest-progress", flex, true, true)
		a.app.SetFocus(tv)
		tvReady <- tv
	})
}

func (a *App) confirmDelete() {
	cid := a.selectedCollectionID()
	if cid == "" {
		a.modalError("Select a collection first.")
		return
	}
	name := ""
	i := a.collectionList.GetCurrentItem()
	if i >= 0 && i < len(a.collectionNames) {
		name = a.collectionNames[i]
	}
	m := tview.NewModal().
		SetText(fmt.Sprintf("Delete collection %q (%s)?", name, cid)).
		AddButtons([]string{"Delete", "Cancel"}).
		SetDoneFunc(func(idx int, label string) {
			a.pages.RemovePage("modal")
			if label == "Delete" {
				go a.doDelete(cid)
			} else {
				a.app.SetFocus(a.collectionList)
			}
		})
	a.pages.AddPage("modal", m, true, false)
	a.app.SetFocus(m)
}

func (a *App) doDelete(collectionID string) {
	err := a.client.DeleteCollection(a.ctx, collectionID)
	if err != nil {
		a.app.QueueUpdateDraw(func() { a.modalError(err.Error()) })
		return
	}
	a.app.QueueUpdateDraw(func() {
		a.modalInfo("Collection deleted.", func() { _ = a.reloadCollections() })
	})
}
