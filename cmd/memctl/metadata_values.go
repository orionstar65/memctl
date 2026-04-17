package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/metadata"
	"bitbucket.org/pryoninc/memctl/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newMetadataValuesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "values",
		Short: "Canonical values for a collection-level metadata field",
	}

	addCmd := &cobra.Command{
		Use:   "add COLLECTION FIELD",
		Short: "Add a canonical value (validated against the org field data type)",
		Args:  cobra.ExactArgs(2),
		RunE:  runMetadataValuesAdd,
	}
	addCmd.Flags().StringArray("value", nil, "canonical value (repeat for array fields, or one JSON array string)")
	addCmd.Flags().String("display-name", "", "optional display label for the value")
	_ = addCmd.MarkFlagRequired("value")
	cmd.AddCommand(addCmd)

	cmd.AddCommand(&cobra.Command{
		Use:   "list COLLECTION FIELD",
		Short: "List canonical values",
		Args:  cobra.ExactArgs(2),
		RunE:  runMetadataValuesList,
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "show COLLECTION FIELD VALUE",
		Short: "Show one value (UUID or canonical string)",
		Args:  cobra.ExactArgs(3),
		RunE:  runMetadataValuesShow,
	})

	updateCmd := &cobra.Command{
		Use:   "update COLLECTION FIELD VALUE",
		Short: "Update value display name",
		Args:  cobra.ExactArgs(3),
		RunE:  runMetadataValuesUpdate,
	}
	updateCmd.Flags().String("display-name", "", "new display label (required)")
	_ = updateCmd.MarkFlagRequired("display-name")
	cmd.AddCommand(updateCmd)

	removeCmd := &cobra.Command{
		Use:   "remove COLLECTION FIELD VALUE",
		Short: "Remove a canonical value",
		Args:  cobra.ExactArgs(3),
		RunE:  runMetadataValuesRemove,
	}
	removeCmd.Flags().Bool("force", false, "delete even when tags reference this value")
	cmd.AddCommand(removeCmd)

	return cmd
}

func runMetadataValuesAdd(cmd *cobra.Command, args []string) error {
	vals, _ := cmd.Flags().GetStringArray("value")
	displayName, _ := cmd.Flags().GetString("display-name")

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

	org, err := client.GetMetadataField(ctx, metaFieldID)
	if err != nil {
		return mapAPIErr(err)
	}
	od := api.MetadataFieldDataFromItem(org)
	dt := metadata.NormalizeDataType(od["data_type"])
	isArray := false
	if b, ok := od["is_array"].(bool); ok {
		isArray = b
	}

	parsed, err := metadata.ParseValuesForField(dt, isArray, vals)
	if err != nil {
		return exitValidation(err)
	}

	body := map[string]any{
		"data": map[string]any{
			"collection_id":                  collectionID,
			"user_defined_metadata_field_id": udmID,
			"value":                          parsed,
			"value_display_name":             displayName,
		},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	resp, err := client.CreateUserDefinedMetadataFieldValue(ctx, raw)
	if err != nil {
		return mapAPIErr(err)
	}
	format := viper.GetString("output")
	if format == "json" {
		return output.Render(format, resp)
	}
	return output.Render(format, []map[string]any{flattenUDMValueItem(resp)})
}

func runMetadataValuesList(cmd *cobra.Command, args []string) error {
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

	items, err := client.ListAllUserDefinedMetadataFieldValues(ctx, collectionID, udmID, nil)
	if err != nil {
		return mapAPIErr(err)
	}
	var rows []map[string]any
	for _, it := range items {
		rows = append(rows, flattenUDMValueItem(it))
	}
	format := viper.GetString("output")
	if format == "json" {
		return output.Render(format, map[string]any{"items": rows})
	}
	return output.Render(format, rows)
}

func runMetadataValuesShow(cmd *cobra.Command, args []string) error {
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

	items, err := client.ListAllUserDefinedMetadataFieldValues(ctx, collectionID, udmID, nil)
	if err != nil {
		return mapAPIErr(err)
	}
	ref := args[2]
	var item map[string]any
	if api.IsLikelyUUID(ref) {
		for _, it := range items {
			if api.StringField(api.UDMValueDataFromItem(it), "user_defined_metadata_field_value_id", "userDefinedMetadataFieldValueId") == ref {
				item = it
				break
			}
		}
		if item == nil {
			return exitValidation(fmt.Errorf("no value with id %q", ref))
		}
	} else {
		var err error
		item, err = api.FindFieldValueByCanonicalString(items, ref)
		if err != nil {
			return exitValidation(err)
		}
	}
	format := viper.GetString("output")
	if format == "json" {
		return output.Render(format, map[string]any{"value": flattenUDMValueItem(item)})
	}
	return output.Render(format, []map[string]any{flattenUDMValueItem(item)})
}

func runMetadataValuesUpdate(cmd *cobra.Command, args []string) error {
	display, _ := cmd.Flags().GetString("display-name")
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

	items, err := client.ListAllUserDefinedMetadataFieldValues(ctx, collectionID, udmID, nil)
	if err != nil {
		return mapAPIErr(err)
	}
	ref := args[2]
	var item map[string]any
	if api.IsLikelyUUID(ref) {
		for _, it := range items {
			if api.StringField(api.UDMValueDataFromItem(it), "user_defined_metadata_field_value_id", "userDefinedMetadataFieldValueId") == ref {
				item = it
				break
			}
		}
		if item == nil {
			return exitValidation(fmt.Errorf("no value with id %q", ref))
		}
	} else {
		var err error
		item, err = api.FindFieldValueByCanonicalString(items, ref)
		if err != nil {
			return exitValidation(err)
		}
	}
	vd := api.UDMValueDataFromItem(item)
	valueID := api.StringField(vd, "user_defined_metadata_field_value_id", "userDefinedMetadataFieldValueId")

	body := map[string]any{
		"data": map[string]any{
			"collection_id":                        collectionID,
			"user_defined_metadata_field_id":       udmID,
			"user_defined_metadata_field_value_id": valueID,
			"value_display_name":                   display,
		},
		"update_mask": map[string]any{
			"paths": []string{"data.valueDisplayName"},
		},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	resp, err := client.UpdateUserDefinedMetadataFieldValue(ctx, raw)
	if err != nil {
		return mapAPIErr(err)
	}
	format := viper.GetString("output")
	if format == "json" {
		return output.Render(format, resp)
	}
	return output.Render(format, []map[string]any{flattenUDMValueItem(resp)})
}

func runMetadataValuesRemove(cmd *cobra.Command, args []string) error {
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

	items, err := client.ListAllUserDefinedMetadataFieldValues(ctx, collectionID, udmID, nil)
	if err != nil {
		return mapAPIErr(err)
	}
	ref := args[2]
	var item map[string]any
	if api.IsLikelyUUID(ref) {
		for _, it := range items {
			if api.StringField(api.UDMValueDataFromItem(it), "user_defined_metadata_field_value_id", "userDefinedMetadataFieldValueId") == ref {
				item = it
				break
			}
		}
		if item == nil {
			return exitValidation(fmt.Errorf("no value with id %q", ref))
		}
	} else {
		var err error
		item, err = api.FindFieldValueByCanonicalString(items, ref)
		if err != nil {
			return exitValidation(err)
		}
	}
	vd := api.UDMValueDataFromItem(item)
	valueID := api.StringField(vd, "user_defined_metadata_field_value_id", "userDefinedMetadataFieldValueId")
	canonical := api.CanonicalValueString(vd)

	if !force {
		org, err := client.GetMetadataField(ctx, metaFieldID)
		if err != nil {
			return mapAPIErr(err)
		}
		od := api.MetadataFieldDataFromItem(org)
		dbName := api.StringField(od, "db_field_name", "dbFieldName")
		q := url.Values{}
		q.Set("metadata_field_name", dbName)
		q.Set("metadata_field_value", canonical)
		assocs, err := client.ListAllUserDefinedMetadataContentAssociations(ctx, collectionID, q)
		if err != nil {
			return mapAPIErr(err)
		}
		if len(assocs) > 0 {
			return exitValidation(fmt.Errorf("%d content association(s) still reference this value; pass --force to delete anyway", len(assocs)))
		}
	}

	if err := client.DeleteUserDefinedMetadataFieldValue(ctx, collectionID, udmID, valueID); err != nil {
		return mapAPIErr(err)
	}
	fmt.Fprintf(cmd.OutOrStdout(), "deleted metadata value %s\n", valueID)
	return nil
}

func flattenUDMValueItem(item map[string]any) map[string]any {
	d := api.UDMValueDataFromItem(item)
	return map[string]any{
		"user_defined_metadata_field_value_id": api.StringField(d, "user_defined_metadata_field_value_id", "userDefinedMetadataFieldValueId"),
		"user_defined_metadata_field_id":       api.StringField(d, "user_defined_metadata_field_id", "userDefinedMetadataFieldId"),
		"collection_id":                        api.StringField(d, "collection_id", "collectionId"),
		"value":                                d["value"],
		"value_display_name":                   api.StringField(d, "value_display_name", "valueDisplayName"),
	}
}
