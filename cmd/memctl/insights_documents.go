package main

import (
	"context"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newInsightsDocumentsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "documents",
		Short: "Documents within an insights collection group",
	}
	list := &cobra.Command{
		Use:   "list COLLECTION_GROUP_ID",
		Short: "List documents (all pages)",
		Args:  cobra.ExactArgs(1),
		RunE:  runInsightsDocumentsList,
	}
	list.Flags().String("filter", "", "optional filter expression")
	list.Flags().String("order-by", "", "optional order_by string")
	list.Flags().Int32("page-size", 100, "page size per request")
	cmd.AddCommand(list)
	cmd.AddCommand(&cobra.Command{
		Use:   "get COLLECTION_GROUP_ID DOCUMENT_ID",
		Short: "Get document detail",
		Args:  cobra.ExactArgs(2),
		RunE:  runInsightsDocumentsGet,
	})
	chunks := &cobra.Command{
		Use:   "list-chunks COLLECTION_GROUP_ID DOCUMENT_ID",
		Short: "List chunks for a document",
		Args:  cobra.ExactArgs(2),
		RunE:  runInsightsDocumentsListChunks,
	}
	chunks.Flags().String("filter", "", "optional filter expression")
	cmd.AddCommand(chunks)
	return cmd
}

func runInsightsDocumentsList(cmd *cobra.Command, args []string) error {
	filter, _ := cmd.Flags().GetString("filter")
	orderBy, _ := cmd.Flags().GetString("order-by")
	pageSize, _ := cmd.Flags().GetInt32("page-size")
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	items, err := client.ListAllInsightsDocuments(ctx, args[0], orderBy, filter, pageSize)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), items)
}

func runInsightsDocumentsGet(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	data, err := client.GetInsightsDocument(ctx, args[0], args[1])
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), data)
}

func runInsightsDocumentsListChunks(cmd *cobra.Command, args []string) error {
	filter, _ := cmd.Flags().GetString("filter")
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	items, err := client.ListInsightsDocumentChunks(ctx, args[0], args[1], filter)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), items)
}
