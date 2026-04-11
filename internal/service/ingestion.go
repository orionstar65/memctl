package service

import (
	"context"
	"fmt"
	"os"
	"time"

	"bitbucket.org/pryoninc/memctl/internal/api"
)

// WatchOptions configures polling for domain ingestion.
type WatchOptions struct {
	PollInterval time.Duration
	OnTick       func(domain map[string]any)
}

// WatchDomain polls GET /domains/{id} until workflow_status is terminal or ctx cancelled.
func WatchDomain(ctx context.Context, client *api.Client, domainID string, opts WatchOptions) error {
	if opts.PollInterval <= 0 {
		opts.PollInterval = 2 * time.Second
	}
	for {
		dom, err := client.GetDomain(ctx, domainID)
		if err != nil {
			return err
		}
		if opts.OnTick != nil {
			opts.OnTick(dom)
		} else {
			printDomainStatus(os.Stdout, dom)
		}
		wf := workflowStatus(dom)
		if api.DomainWorkflowTerminal(wf) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(opts.PollInterval):
		}
	}
}

func workflowStatus(m map[string]any) string {
	d := api.UnwrapData(m)
	return api.StringField(d, "workflow_status", "workflowStatus")
}

func printDomainStatus(out *os.File, dom map[string]any) {
	d := api.UnwrapData(dom)
	id := api.StringField(d, "knowledge_domain_id", "knowledgeDomainId")
	wf := api.StringField(d, "workflow_status", "workflowStatus")
	st := api.StringField(d, "status")
	fmt.Fprintf(out, "domain %s status=%s workflow=%s\n", id, st, wf)
}

// DomainSnapshot is a minimal view for status output.
func DomainSnapshot(dom map[string]any) (id, status, workflow string) {
	d := api.UnwrapData(dom)
	return api.StringField(d, "knowledge_domain_id", "knowledgeDomainId"),
		api.StringField(d, "status"),
		api.StringField(d, "workflow_status", "workflowStatus")
}
