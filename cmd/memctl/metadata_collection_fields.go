package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/metadata"
	"bitbucket.org/pryoninc/memctl/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newMetadataCollectionFieldsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "collection-fields",
		Short: "Subscribe collections to org metadata fields",
	}

	addCmd := &cobra.Command{
		Use:   "add COLLECTION ORG_FIELD",
		Short: "Subscribe a collection to an org metadata field",
		Args:  cobra.ExactArgs(2),
		RunE:  runMetadataCollectionFieldsAdd,
	}
	addCmd.Flags().String("display-name", "", "per-collection display label (defaults to org field display name)")
	addCmd.Flags().String("description", "", "per-collection description")
	cmd.AddCommand(addCmd)

	cmd.AddCommand(&cobra.Command{
		Use:   "list COLLECTION",
		Short: "List subscribed metadata fields for a collection",
		Args:  cobra.ExactArgs(1),
		RunE:  runMetadataCollectionFieldsList,
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "show COLLECTION FIELD",
		Short: "Show one subscribed field",
		Args:  cobra.ExactArgs(2),
		RunE:  runMetadataCollectionFieldsShow,
	})

	updateCmd := &cobra.Command{
		Use:   "update COLLECTION FIELD",
		Short: "Update per-collection display name and description",
		Args:  cobra.ExactArgs(2),
		RunE:  runMetadataCollectionFieldsUpdate,
	}
	updateCmd.Flags().String("display-name", "", "per-collection display label")
	updateCmd.Flags().String("description", "", "per-collection description")
	cmd.AddCommand(updateCmd)

	removeCmd := &cobra.Command{
		Use:   "remove COLLECTION FIELD",
		Short: "Remove a collection's subscription to a metadata field",
		Args:  cobra.ExactArgs(2),
		RunE:  runMetadataCollectionFieldsRemove,
	}
	removeCmd.Flags().Bool("force", false, "remove even when values or tags still reference this field")
	cmd.AddCommand(removeCmd)

	return cmd
}

func runMetadataCollectionFieldsAdd(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	collectionID, err := metadata.ResolveCollectionID(ctx, client, args[0])
	if err != nil {
		return exitValidation(err)
	}
	metaFieldID, err := metadata.ResolveOrgMetadataFieldID(ctx, client, args[1])
	if err != nil {
		return mapAPIErr(err)
	}
	displayFlag, _ := cmd.Flags().GetString("display-name")
	desc, _ := cmd.Flags().GetString("description")

	orgResp, err := client.GetMetadataField(ctx, metaFieldID)
	if err != nil {
		return mapAPIErr(err)
	}
	od := api.MetadataFieldDataFromItem(orgResp)
	display := strings.TrimSpace(displayFlag)
	if display == "" {
		display = api.StringField(od, "display_field_name", "displayFieldName")
	}

	body := map[string]any{
		"data": map[string]any{
			"collection_id":      collectionID,
			"metadata_field_id":  metaFieldID,
			"display_field_name": display,
			"description":        desc,
		},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	resp, err := client.CreateUserDefinedMetadataField(ctx, raw)
	if err != nil {
		return mapAPIErr(err)
	}
	format := viper.GetString("output")
	if format == "json" {
		return output.Render(format, resp)
	}
	return output.Render(format, []map[string]any{flattenUDMFieldItem(resp)})
}

func runMetadataCollectionFieldsList(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	collectionID, err := metadata.ResolveCollectionID(ctx, client, args[0])
	if err != nil {
		return exitValidation(err)
	}
	items, err := client.ListAllUserDefinedMetadataFields(ctx, collectionID, nil)
	if err != nil {
		return mapAPIErr(err)
	}
	var rows []map[string]any
	for _, it := range items {
		rows = append(rows, flattenUDMFieldItem(it))
	}
	format := viper.GetString("output")
	if format == "json" {
		return output.Render(format, map[string]any{"items": rows})
	}
	return output.Render(format, rows)
}

func runMetadataCollectionFieldsShow(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	collectionID, err := metadata.ResolveCollectionID(ctx, client, args[0])
	if err != nil {
		return exitValidation(err)
	}
	m, err := metadata.ResolveCollectionUDMField(ctx, client, collectionID, args[1])
	if err != nil {
		return mapAPIErr(err)
	}
	format := viper.GetString("output")
	if format == "json" {
		return output.Render(format, map[string]any{"field": flattenUDMFieldItem(m)})
	}
	return output.Render(format, []map[string]any{flattenUDMFieldItem(m)})
}

func runMetadataCollectionFieldsUpdate(cmd *cobra.Command, args []string) error {
	display, _ := cmd.Flags().GetString("display-name")
	desc, _ := cmd.Flags().GetString("description")
	if strings.TrimSpace(display) == "" && strings.TrimSpace(desc) == "" {
		return exitValidation(fmt.Errorf("at least one of --display-name or --description is required"))
	}

	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	collectionID, err := metadata.ResolveCollectionID(ctx, client, args[0])
	if err != nil {
		return exitValidation(err)
	}
	udm, err := metadata.ResolveCollectionUDMField(ctx, client, collectionID, args[1])
	if err != nil {
		return mapAPIErr(err)
	}
	d := api.UDMFieldDataFromItem(udm)
	udmID := api.StringField(d, "user_defined_metadata_field_id", "userDefinedMetadataFieldId")

	data := map[string]any{
		"collection_id":                  collectionID,
		"user_defined_metadata_field_id": udmID,
	}
	if strings.TrimSpace(display) != "" {
		data["display_field_name"] = display
	}
	if desc != "" {
		data["description"] = desc
	}
	paths := []string{}
	if strings.TrimSpace(display) != "" {
		paths = append(paths, "data.displayFieldName")
	}
	if desc != "" {
		paths = append(paths, "data.description")
	}
	body := map[string]any{
		"data": data,
		"update_mask": map[string]any{
			"paths": paths,
		},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	resp, err := client.UpdateUserDefinedMetadataField(ctx, raw)
	if err != nil {
		return mapAPIErr(err)
	}
	format := viper.GetString("output")
	if format == "json" {
		return output.Render(format, resp)
	}
	return output.Render(format, []map[string]any{flattenUDMFieldItem(resp)})
}

func runMetadataCollectionFieldsRemove(cmd *cobra.Command, args []string) error {
	force, _ := cmd.Flags().GetBool("force")
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	collectionID, err := metadata.ResolveCollectionID(ctx, client, args[0])
	if err != nil {
		return exitValidation(err)
	}
	udm, err := metadata.ResolveCollectionUDMField(ctx, client, collectionID, args[1])
	if err != nil {
		return mapAPIErr(err)
	}
	d := api.UDMFieldDataFromItem(udm)
	udmID := api.StringField(d, "user_defined_metadata_field_id", "userDefinedMetadataFieldId")
	metaFieldID := api.StringField(d, "metadata_field_id", "metadataFieldId")

	if !force {
		vals, err := client.ListAllUserDefinedMetadataFieldValues(ctx, collectionID, udmID, nil)
		if err != nil {
			return mapAPIErr(err)
		}
		if len(vals) > 0 {
			return exitValidation(fmt.Errorf("field still has %d canonical value(s); pass --force to remove anyway", len(vals)))
		}
		org, err := client.GetMetadataField(ctx, metaFieldID)
		if err != nil {
			return mapAPIErr(err)
		}
		od := api.MetadataFieldDataFromItem(org)
		dbName := api.StringField(od, "db_field_name", "dbFieldName")
		q := url.Values{}
		q.Set("metadata_field_name", dbName)
		assocs, err := client.ListAllUserDefinedMetadataContentAssociations(ctx, collectionID, q)
		if err != nil {
			return mapAPIErr(err)
		}
		if len(assocs) > 0 {
			return exitValidation(fmt.Errorf("field still has %d content association(s); pass --force to remove anyway", len(assocs)))
		}
	}

	if err := client.DeleteUserDefinedMetadataField(ctx, collectionID, udmID); err != nil {
		return mapAPIErr(err)
	}
	fmt.Fprintf(cmd.OutOrStdout(), "removed collection metadata field %s\n", udmID)
	return nil
}

func flattenUDMFieldItem(item map[string]any) map[string]any {
	d := api.UDMFieldDataFromItem(item)
	return map[string]any{
		"user_defined_metadata_field_id": api.StringField(d, "user_defined_metadata_field_id", "userDefinedMetadataFieldId"),
		"metadata_field_id":              api.StringField(d, "metadata_field_id", "metadataFieldId"),
		"collection_id":                  api.StringField(d, "collection_id", "collectionId"),
		"display_field_name":             api.StringField(d, "display_field_name", "displayFieldName"),
		"description":                    api.StringField(d, "description"),
	}
}
