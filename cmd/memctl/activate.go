package main

import (
	"context"
	"encoding/json"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"github.com/spf13/cobra"
)

func newActivateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "activate COLLECTION_ID KNOWLEDGE_DOMAIN_ID",
		Short: "Set the active knowledge domain on a collection",
		Args:  cobra.ExactArgs(2),
		RunE:  runActivate,
	}
}

func runActivate(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	patch := map[string]any{
		"collection_id":       args[0],
		"knowledge_domain_id": args[1],
	}
	b, err := json.Marshal(patch)
	if err != nil {
		return err
	}
	if _, err := client.SetActiveDomain(ctx, args[0], b); err != nil {
		return mapAPIErr(err)
	}
	return nil
}

func newRollbackCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rollback COLLECTION_ID",
		Short: "Restore the previous active domain on a collection",
		Args:  cobra.ExactArgs(1),
		RunE:  runRollback,
	}
}

func runRollback(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	if _, err := client.RestoreActiveDomain(ctx, args[0], []byte("{}")); err != nil {
		return mapAPIErr(err)
	}
	return nil
}
