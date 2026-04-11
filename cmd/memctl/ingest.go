package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/service"
	"github.com/spf13/cobra"
)

func newIngestCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ingest",
		Short: "Inspect ingestion progress for a knowledge domain",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "status KNOWLEDGE_DOMAIN_ID",
		Short: "Print current domain JSON",
		Args:  cobra.ExactArgs(1),
		RunE:  runIngestStatus,
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "watch KNOWLEDGE_DOMAIN_ID",
		Short: "Poll domain status until workflow completes",
		Args:  cobra.ExactArgs(1),
		RunE:  runIngestWatch,
	})
	return cmd
}

func runIngestStatus(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	dom, err := client.GetDomain(ctx, args[0])
	if err != nil {
		return mapAPIErr(err)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(dom)
}

func runIngestWatch(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	defer cancel()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	return service.WatchDomain(ctx, client, args[0], service.WatchOptions{
		PollInterval: 2 * time.Second,
		OnTick: func(dom map[string]any) {
			id, st, wf := service.DomainSnapshot(dom)
			fmt.Printf("[%s] status=%s workflow=%s\n", id, st, wf)
		},
	})
}
