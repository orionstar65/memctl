package tui

import (
	"context"
	"fmt"
	"time"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/service"
	"github.com/rivo/tview"
)

// watchDomainProgress polls the domain and content groups until workflow is terminal, updating tv.
func (a *App) watchDomainProgress(ctx context.Context, domainID string, tv *tview.TextView) error {
	interval := 2 * time.Second
	for {
		dom, err := a.client.GetDomain(ctx, domainID)
		if err != nil {
			return err
		}
		_, st, wf := service.DomainSnapshot(dom)
		progress, err := buildIngestionProgressText(ctx, a.client, domainID)
		if err != nil {
			progress = err.Error()
		}
		block := fmt.Sprintf("[::b]Domain[-] status=%s workflow=%s\n\n%s", st, wf, progress)
		a.app.QueueUpdateDraw(func() {
			tv.SetText(block)
		})
		if api.DomainIngestionWatchComplete(dom) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
}
