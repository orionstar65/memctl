package main

import (
	"context"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newInsightsMetadataFieldsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "metadata-fields",
		Short: "Insights-derived metadata fields (facets) for a collection group",
		Long:  "These are insights API metadata fields, not user-defined collection metadata (see memctl metadata).",
	}
	list := &cobra.Command{
		Use:   "list COLLECTION_GROUP_ID",
		Short: "List metadata field summaries (all pages)",
		Args:  cobra.ExactArgs(1),
		RunE:  runInsightsMetadataFieldsList,
	}
	list.Flags().String("sort", "", "sort direction: ASCENDING, DESCENDING, or leave unset")
	list.Flags().Int32("page-size", 100, "page size per request")
	cmd.AddCommand(list)
	get := &cobra.Command{
		Use:   "get COLLECTION_GROUP_ID METADATA_FIELD_ID",
		Short: "Get values for a metadata field",
		Args:  cobra.ExactArgs(2),
		RunE:  runInsightsMetadataFieldsGet,
	}
	get.Flags().String("search", "", "optional search filter on value text")
	cmd.AddCommand(get)
	full := &cobra.Command{
		Use:   "get-full COLLECTION_GROUP_ID METADATA_FIELD_ID",
		Short: "Full value rows with joined topics/keywords/documents (all pages)",
		Args:  cobra.ExactArgs(2),
		RunE:  runInsightsMetadataFieldsGetFull,
	}
	full.Flags().String("sort", "", "sort direction: ASCENDING or DESCENDING")
	full.Flags().String("filter", "", "optional filter expression")
	full.Flags().Int32("page-size", 100, "page size per request")
	cmd.AddCommand(full)
	return cmd
}

func runInsightsMetadataFieldsList(cmd *cobra.Command, args []string) error {
	sort, _ := cmd.Flags().GetString("sort")
	pageSize, _ := cmd.Flags().GetInt32("page-size")
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	items, err := client.ListAllInsightsMetadataFields(ctx, args[0], sort, pageSize)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), items)
}

func runInsightsMetadataFieldsGet(cmd *cobra.Command, args []string) error {
	search, _ := cmd.Flags().GetString("search")
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	data, err := client.GetInsightsMetadataField(ctx, args[0], args[1], search)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), data)
}

func runInsightsMetadataFieldsGetFull(cmd *cobra.Command, args []string) error {
	sort, _ := cmd.Flags().GetString("sort")
	filter, _ := cmd.Flags().GetString("filter")
	pageSize, _ := cmd.Flags().GetInt32("page-size")
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	items, err := client.ListAllInsightsMetadataFieldFull(ctx, args[0], args[1], sort, filter, pageSize)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), items)
}
