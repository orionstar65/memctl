package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/discovery"
	"bitbucket.org/pryoninc/memctl/internal/service"
	"github.com/rivo/tview"
)

func (a *App) openCreateWizard() {
	var (
		name        string
		desc        string
		code        = a.defaultCode
		sourceLines string
		asRoot      bool
	)
	codeIdx := codeNameIndex(code)

	wizPages := tview.NewPages()

	status := tview.NewTextView().SetDynamicColors(true).SetWordWrap(true)
	status.SetBorder(true).SetTitle(" Step 3 — Ingest ")

	form1 := tview.NewForm().
		AddInputField("Name", "", 48, nil, func(s string) { name = s }).
		AddInputField("Description", "", 48, nil, func(s string) { desc = s }).
		AddDropDown("Code name", []string{"Ge", "Se", "Br"}, codeIdx, func(option string, _ int) {
			code = option
		}).
		AddButton("Next →", func() {
			if strings.TrimSpace(name) == "" {
				return
			}
			wizPages.SwitchToPage("sources")
		}).
		AddButton("Cancel", func() {
			a.pages.RemovePage("wizard")
			a.app.SetFocus(a.collectionList)
		})
	form1.SetBorder(true).SetTitle(" Step 1 — Title ")

	form2 := tview.NewForm().
		AddCheckbox("Treat each line as a root URL (discover children first)", false, func(checked bool) {
			asRoot = checked
		}).
		AddTextArea("Sources (one URL per line)", "", 60, 10, 0, func(text string) {
			sourceLines = text
		}).
		AddButton("← Back", func() {
			wizPages.SwitchToPage("title")
		}).
		AddButton("Start ingest", func() {
			lines := splitLines(sourceLines)
			if len(lines) == 0 {
				return
			}
			if asRoot {
				go a.wizardDiscoverThenIngest(wizPages, status, name, desc, code, lines)
				return
			}
			wizPages.SwitchToPage("ingest")
			status.SetText("Starting ingestion…")
			go a.runCreateIngest(status, name, desc, code, lines)
		}).
		AddButton("Cancel", func() {
			a.pages.RemovePage("wizard")
			a.app.SetFocus(a.collectionList)
		})
	form2.SetBorder(true).SetTitle(" Step 2 — Sources ")

	closeBtn := tview.NewForm().AddButton("Close", func() {
		a.pages.RemovePage("wizard")
		_ = a.reloadCollections()
		a.app.SetFocus(a.collectionList)
	})

	ingestPage := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(status, 0, 1, false).
		AddItem(closeBtn, 1, 0, true)

	wizPages.AddPage("title", form1, true, true)
	wizPages.AddPage("sources", form2, true, false)
	wizPages.AddPage("ingest", ingestPage, true, false)

	a.pages.AddPage("wizard", wizPages, true, true)
	a.app.SetFocus(form1)
}

func splitLines(s string) []string {
	var out []string
	for _, ln := range strings.Split(s, "\n") {
		ln = strings.TrimSpace(ln)
		if ln != "" {
			out = append(out, ln)
		}
	}
	return out
}

func (a *App) wizardDiscoverThenIngest(wizPages *tview.Pages, status *tview.TextView, name, desc, code string, roots []string) {
	ctx, cancel := context.WithTimeout(a.ctx, 60*time.Minute)
	defer cancel()

	opts := discoveryOptsFromConfig()
	var merged []string
	for _, root := range roots {
		res, err := discovery.DiscoverRoot(ctx, a.client, root, opts)
		if err != nil {
			a.app.QueueUpdateDraw(func() {
				a.modalError(err.Error())
			})
			return
		}
		merged = append(merged, res.URLs...)
	}
	merged = discovery.DedupeURLs(merged)
	if len(merged) == 0 {
		a.app.QueueUpdateDraw(func() {
			a.modalError("discovery returned no URLs")
		})
		return
	}

	a.app.QueueUpdateDraw(func() {
		a.openDiscoveryURLPicker(wizPages, "pick", merged, func(selected []string) {
			wizPages.SwitchToPage("ingest")
			status.SetText("Starting ingestion…")
			go a.runCreateIngest(status, name, desc, code, selected)
		}, func() {
			wizPages.SwitchToPage("sources")
		})
	})
}

func codeNameIndex(code string) int {
	switch strings.TrimSpace(code) {
	case "Se":
		return 1
	case "Br":
		return 2
	default:
		return 0
	}
}

func (a *App) runCreateIngest(status *tview.TextView, name, desc, code string, urls []string) {
	ctx, cancel := context.WithTimeout(a.ctx, 60*time.Minute)
	defer cancel()

	setStatus := func(s string) {
		a.app.QueueUpdateDraw(func() {
			status.SetText(s)
		})
	}

	fail := func(err error) {
		a.app.QueueUpdateDraw(func() {
			a.pages.RemovePage("wizard")
			a.modalError(err.Error())
		})
	}

	if len(urls) == 0 {
		fail(fmt.Errorf("at least one source URL is required"))
		return
	}
	if err := service.ValidateCodeName(code); err != nil {
		fail(err)
		return
	}

	inputs := make([]service.SourceInput, 0, len(urls))
	for _, u := range urls {
		inputs = append(inputs, service.SourceInput{URL: u})
	}
	setStatus("Resolving connectors…")
	inputs = service.EnrichSourcesWithOrgServices(ctx, a.client, inputs)

	spec := service.CreateCollectionSpec{
		Name:        name,
		Description: desc,
		CodeName:    code,
		Sources:     inputs,
	}
	body, err := service.BuildCreateWithSourcesBody(spec)
	if err != nil {
		fail(err)
		return
	}

	setStatus("Creating domain…")
	raw, err := a.client.CreateDomainWithSources(ctx, body)
	if err != nil {
		fail(err)
		return
	}
	kid := api.ExtractKnowledgeDomainID(raw)
	cid := api.ExtractCollectionID(raw)
	if kid == "" {
		fail(fmt.Errorf("missing knowledge_domain_id in response"))
		return
	}

	setStatus("Ingestion in progress…")
	if err := a.watchDomainProgress(ctx, kid, status); err != nil {
		fail(err)
		return
	}

	setStatus("Collecting results…")
	outcome, err := service.CollectIngestionOutcome(ctx, a.client, kid)
	if err != nil {
		fail(err)
		return
	}

	if outcome.ShouldActivate() && cid != "" {
		patch := map[string]any{
			"collection_id":       cid,
			"knowledge_domain_id": kid,
		}
		b, err := json.Marshal(patch)
		if err != nil {
			fail(err)
			return
		}
		if _, err := a.client.SetActiveDomain(ctx, cid, b); err != nil {
			fail(err)
			return
		}
	}

	summary := fmt.Sprintf("Done.\n%d succeeded, %d failed (of %d items).\n", outcome.Ingested, outcome.Failed, outcome.Ingested+outcome.Failed)
	if outcome.ShouldActivate() && cid != "" {
		summary += "Activated domain on collection.\n"
	} else if !outcome.ShouldActivate() {
		summary += "Not activated (no successful documents).\n"
	}
	if outcome.CLIExitCode() == 3 {
		summary += "\nCompleted with errors (partial success).\n"
	}

	a.app.QueueUpdateDraw(func() {
		status.SetText(summary)
		if len(outcome.Failures) > 0 {
			a.pages.RemovePage("wizard")
			a.openErrorViewerSummary("Ingestion failures", summary, outcome.Failures, func() {
				_ = a.reloadCollections()
			})
		}
	})
}
