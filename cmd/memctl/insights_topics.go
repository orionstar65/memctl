package main

import (
	"context"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newInsightsTopicsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "topics",
		Short: "Topics within an insights collection group",
	}
	list := &cobra.Command{
		Use:   "list COLLECTION_GROUP_ID",
		Short: "List topics (all pages)",
		Args:  cobra.ExactArgs(1),
		RunE:  runInsightsTopicsList,
	}
	list.Flags().Int32("page-size", 100, "page size per request")
	cmd.AddCommand(list)
	cmd.AddCommand(&cobra.Command{
		Use:   "get COLLECTION_GROUP_ID TOPIC_ID",
		Short: "Get topic detail",
		Args:  cobra.ExactArgs(2),
		RunE:  runInsightsTopicsGet,
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "hierarchy COLLECTION_GROUP_ID",
		Short: "Topic hierarchy tree",
		Args:  cobra.ExactArgs(1),
		RunE:  runInsightsTopicsHierarchy,
	})
	patch := &cobra.Command{
		Use:   "update-label COLLECTION_GROUP_ID TOPIC_ID",
		Short: "Update topic display label",
		Args:  cobra.ExactArgs(2),
		RunE:  runInsightsTopicsUpdateLabel,
	}
	patch.Flags().String("label", "", "new label (required)")
	_ = patch.MarkFlagRequired("label")
	cmd.AddCommand(patch)
	docs := &cobra.Command{
		Use:   "list-documents COLLECTION_GROUP_ID TOPIC_ID",
		Short: "List documents for a topic",
		Args:  cobra.ExactArgs(2),
		RunE:  runInsightsTopicsListDocuments,
	}
	docs.Flags().String("filter", "", "optional filter expression")
	cmd.AddCommand(docs)
	return cmd
}

func runInsightsTopicsList(cmd *cobra.Command, args []string) error {
	pageSize, _ := cmd.Flags().GetInt32("page-size")
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	items, err := client.ListAllInsightsTopics(ctx, args[0], pageSize)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), items)
}

func runInsightsTopicsGet(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	data, err := client.GetInsightsTopic(ctx, args[0], args[1])
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), data)
}

func runInsightsTopicsHierarchy(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	data, err := client.GetInsightsTopicHierarchy(ctx, args[0])
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), data)
}

func runInsightsTopicsUpdateLabel(cmd *cobra.Command, args []string) error {
	label, _ := cmd.Flags().GetString("label")
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	data, err := client.UpdateInsightsTopicLabel(ctx, args[0], args[1], label)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), data)
}

func runInsightsTopicsListDocuments(cmd *cobra.Command, args []string) error {
	filter, _ := cmd.Flags().GetString("filter")
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	items, err := client.ListInsightsTopicDocuments(ctx, args[0], args[1], filter)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), items)
}
