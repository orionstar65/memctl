package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newInsightsCollectionGroupsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "collection-groups",
		Short: "Insights collection groups: list, CRUD, ingest",
	}
	list := &cobra.Command{
		Use:   "list",
		Short: "List all collection groups (paginated until exhaust)",
		RunE:  runInsightsCollectionGroupsList,
	}
	list.Flags().Int32("page-size", 100, "page size for each list request")
	cmd.AddCommand(list)
	cmd.AddCommand(&cobra.Command{
		Use:   "get COLLECTION_GROUP_ID",
		Short: "Show collection group summary/detail from API",
		Args:  cobra.ExactArgs(1),
		RunE:  runInsightsCollectionGroupsGet,
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "get-full COLLECTION_GROUP_ID",
		Short: "Full response: pending job or complete insights results",
		Args:  cobra.ExactArgs(1),
		RunE:  runInsightsCollectionGroupsGetFull,
	})
	create := &cobra.Command{
		Use:   "create",
		Short: "Create a collection group",
		RunE:  runInsightsCollectionGroupsCreate,
	}
	create.Flags().String("display-name", "", "display name (required)")
	create.Flags().String("collection-ids", "", "comma-separated knowledge collection UUIDs (required)")
	_ = create.MarkFlagRequired("display-name")
	_ = create.MarkFlagRequired("collection-ids")
	cmd.AddCommand(create)
	update := &cobra.Command{
		Use:   "update COLLECTION_GROUP_ID",
		Short: "Patch display name and/or collection membership (field mask from flags)",
		Args:  cobra.ExactArgs(1),
		RunE:  runInsightsCollectionGroupsUpdate,
	}
	update.Flags().String("display-name", "", "new display name")
	update.Flags().String("collection-ids", "", "comma-separated collection UUIDs (replaces membership when set)")
	cmd.AddCommand(update)
	cmd.AddCommand(&cobra.Command{
		Use:   "delete COLLECTION_GROUP_ID",
		Short: "Delete a collection group",
		Args:  cobra.ExactArgs(1),
		RunE:  runInsightsCollectionGroupsDelete,
	})
	ingest := &cobra.Command{
		Use:   "ingest COLLECTION_GROUP_ID",
		Short: "Trigger insights ingestion (optional Insights JSON config file)",
		Args:  cobra.ExactArgs(1),
		RunE:  runInsightsCollectionGroupsIngest,
	}
	ingest.Flags().String("config", "", "optional path to JSON file for InsightsConfig (parameters/clustering/research)")
	cmd.AddCommand(ingest)
	return cmd
}

func runInsightsCollectionGroupsList(cmd *cobra.Command, args []string) error {
	pageSize, _ := cmd.Flags().GetInt32("page-size")
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	items, err := client.ListAllInsightsCollectionGroups(ctx, pageSize)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), items)
}

func runInsightsCollectionGroupsGet(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	data, err := client.GetInsightsCollectionGroup(ctx, args[0])
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), data)
}

func runInsightsCollectionGroupsGetFull(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	data, err := client.GetInsightsCollectionGroupFull(ctx, args[0])
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), data)
}

func runInsightsCollectionGroupsCreate(cmd *cobra.Command, args []string) error {
	display, _ := cmd.Flags().GetString("display-name")
	idsStr, _ := cmd.Flags().GetString("collection-ids")
	ids := parseCommaSeparated(idsStr)
	if len(ids) == 0 {
		return fmt.Errorf("--collection-ids must list at least one UUID")
	}
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	data, err := client.CreateInsightsCollectionGroup(ctx, display, ids)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), data)
}

func runInsightsCollectionGroupsUpdate(cmd *cobra.Command, args []string) error {
	display, _ := cmd.Flags().GetString("display-name")
	idsStr, _ := cmd.Flags().GetString("collection-ids")
	var displayPtr *string
	if strings.TrimSpace(display) != "" {
		displayPtr = &display
	}
	var idsPtr *[]string
	if cmd.Flags().Changed("collection-ids") {
		ids := parseCommaSeparated(idsStr)
		if len(ids) == 0 {
			return fmt.Errorf("when set, --collection-ids must list at least one UUID")
		}
		idsPtr = &ids
	}
	body, err := api.BuildUpdateCollectionGroupBody(args[0], displayPtr, idsPtr)
	if err != nil {
		return err
	}
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	data, err := client.UpdateInsightsCollectionGroup(ctx, args[0], body)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), data)
}

func runInsightsCollectionGroupsDelete(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	if err := client.DeleteInsightsCollectionGroup(ctx, args[0]); err != nil {
		return mapAPIErr(err)
	}
	return nil
}

func runInsightsCollectionGroupsIngest(cmd *cobra.Command, args []string) error {
	configPath, _ := cmd.Flags().GetString("config")
	var rawCfg []byte
	var err error
	if configPath != "" {
		rawCfg, err = os.ReadFile(configPath)
		if err != nil {
			return err
		}
	}
	body, err := api.BuildCreateInsightsBody(rawCfg)
	if err != nil {
		return err
	}
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	data, err := client.TriggerInsightsIngest(ctx, args[0], body)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), data)
}

func parseCommaSeparated(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
