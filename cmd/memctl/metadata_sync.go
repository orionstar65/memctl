package main

import (
	"context"
	"fmt"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/metadata"
	"bitbucket.org/pryoninc/memctl/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newMetadataSyncCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sync COLLECTION",
		Short: "POST :syncMetadata for a collection",
		Args:  cobra.ExactArgs(1),
		RunE:  runMetadataSyncMetadata,
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "query-extraction COLLECTION",
		Short: "POST :syncMetadataQueryExtraction for a collection",
		Args:  cobra.ExactArgs(1),
		RunE:  runMetadataSyncQueryExtraction,
	})
	return cmd
}

func runMetadataSyncMetadata(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	cid, err := metadata.ResolveCollectionID(ctx, client, args[0])
	if err != nil {
		return exitValidation(err)
	}
	body := []byte(fmt.Sprintf(`{"collectionId":%q}`, cid))
	resp, err := client.SyncCollectionMetadataFields(ctx, cid, body)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), resp)
}

func runMetadataSyncQueryExtraction(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	cid, err := metadata.ResolveCollectionID(ctx, client, args[0])
	if err != nil {
		return exitValidation(err)
	}
	body := []byte(fmt.Sprintf(`{"collectionId":%q}`, cid))
	resp, err := client.SyncCollectionMetadataQueryExtraction(ctx, cid, body)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), resp)
}
