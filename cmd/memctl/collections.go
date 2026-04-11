package main

import (
	"context"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newCollectionsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "collections",
		Short: "List and inspect knowledge collections",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List collections (paginated server-side; all pages are fetched)",
		RunE:  runCollectionsList,
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "show COLLECTION_ID",
		Short: "Show collection detail, active domain, and content groups",
		Args:  cobra.ExactArgs(1),
		RunE:  runCollectionsShow,
	})
	cmd.AddCommand(newCollectionsCreateCmd())
	cmd.AddCommand(&cobra.Command{
		Use:   "delete COLLECTION_ID",
		Short: "Delete a collection",
		Args:  cobra.ExactArgs(1),
		RunE:  runCollectionsDelete,
	})
	return cmd
}

func runCollectionsList(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	items, err := client.ListAllCollections(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), items)
}

func runCollectionsShow(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	data, err := client.CollectionShow(ctx, args[0])
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), data)
}
