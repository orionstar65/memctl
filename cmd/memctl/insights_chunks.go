package main

import (
	"context"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newInsightsChunksCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "chunks",
		Short: "Chunks within an insights collection group",
	}
	list := &cobra.Command{
		Use:   "list COLLECTION_GROUP_ID",
		Short: "List chunks (all pages)",
		Args:  cobra.ExactArgs(1),
		RunE:  runInsightsChunksList,
	}
	list.Flags().String("filter", "", "optional filter expression")
	list.Flags().Int32("page-size", 100, "page size per request")
	cmd.AddCommand(list)
	cmd.AddCommand(&cobra.Command{
		Use:   "get COLLECTION_GROUP_ID CHUNK_ID",
		Short: "Get chunk detail",
		Args:  cobra.ExactArgs(2),
		RunE:  runInsightsChunksGet,
	})
	return cmd
}

func runInsightsChunksList(cmd *cobra.Command, args []string) error {
	filter, _ := cmd.Flags().GetString("filter")
	pageSize, _ := cmd.Flags().GetInt32("page-size")
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	items, err := client.ListAllInsightsChunks(ctx, args[0], filter, pageSize)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), items)
}

func runInsightsChunksGet(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	data, err := client.GetInsightsChunk(ctx, args[0], args[1])
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), data)
}
