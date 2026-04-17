package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/metadata"
	"bitbucket.org/pryoninc/memctl/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newMetadataFieldsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fields",
		Short: "Org-level metadata field schema",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List org metadata fields",
		RunE:  runMetadataFieldsList,
	}
	listCmd.Flags().String("origin", "user_defined", "user_defined|user_selected|system|all")
	cmd.AddCommand(listCmd)

	cmd.AddCommand(&cobra.Command{
		Use:   "show NAME_OR_ID",
		Short: "Show one metadata field (db_field_name or metadata_field_id)",
		Args:  cobra.ExactArgs(1),
		RunE:  runMetadataFieldsShow,
	})

	createCmd := &cobra.Command{
		Use:   "create",
		Short: "Create a USER_DEFINED_METADATA org field",
		RunE:  runMetadataFieldsCreate,
	}
	createCmd.Flags().String("name", "", "db_field_name (required)")
	createCmd.Flags().String("display-name", "", "display label (defaults to --name)")
	createCmd.Flags().String("type", "", "data type: string|boolean|integer|decimal|datetime|datetime-epoch (required)")
	createCmd.Flags().Bool("array", false, "allow multiple values per content item")
	_ = createCmd.MarkFlagRequired("name")
	_ = createCmd.MarkFlagRequired("type")
	cmd.AddCommand(createCmd)

	updateCmd := &cobra.Command{
		Use:   "update NAME_OR_ID",
		Short: "Update display name only",
		Args:  cobra.ExactArgs(1),
		RunE:  runMetadataFieldsUpdate,
	}
	updateCmd.Flags().String("display-name", "", "new display label (required)")
	_ = updateCmd.MarkFlagRequired("display-name")
	cmd.AddCommand(updateCmd)

	deleteCmd := &cobra.Command{
		Use:   "delete NAME_OR_ID",
		Short: "Delete an org metadata field",
		Args:  cobra.ExactArgs(1),
		RunE:  runMetadataFieldsDelete,
	}
	deleteCmd.Flags().Bool("force", false, "call delete even when collections subscribe to this field")
	cmd.AddCommand(deleteCmd)

	return cmd
}

func runMetadataFieldsList(cmd *cobra.Command, args []string) error {
	origin, _ := cmd.Flags().GetString("origin")
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}

	var rows []map[string]any
	switch strings.ToLower(strings.TrimSpace(origin)) {
	case "system":
		items, err := client.ListAllSystemMetadataFields(ctx, nil)
		if err != nil {
			return mapAPIErr(err)
		}
		for _, it := range items {
			rows = append(rows, flattenOrgFieldItem(it))
		}
	default:
		q := metadata.OriginValues(origin)
		items, err := client.ListAllMetadataFields(ctx, q)
		if err != nil {
			return mapAPIErr(err)
		}
		for _, it := range items {
			rows = append(rows, flattenOrgFieldItem(it))
		}
	}

	format := viper.GetString("output")
	if format == "json" {
		return output.Render(format, map[string]any{"items": rows})
	}
	return output.Render(format, rows)
}

func runMetadataFieldsShow(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	m, err := metadata.GetOrgMetadataField(ctx, client, args[0])
	if err != nil {
		return mapAPIErr(err)
	}
	format := viper.GetString("output")
	if format == "json" {
		return output.Render(format, map[string]any{"field": flattenOrgFieldItem(m)})
	}
	return output.Render(format, []map[string]any{flattenOrgFieldItem(m)})
}

func runMetadataFieldsCreate(cmd *cobra.Command, args []string) error {
	name, _ := cmd.Flags().GetString("name")
	display, _ := cmd.Flags().GetString("display-name")
	if display == "" {
		display = name
	}
	dtStr, _ := cmd.Flags().GetString("type")
	dt, err := dataTypeFromFlag(dtStr)
	if err != nil {
		return exitValidation(err)
	}
	isArray, _ := cmd.Flags().GetBool("array")

	body := map[string]any{
		"data": map[string]any{
			"db_field_name":      name,
			"display_field_name": display,
			"data_type":          dt,
			"origin":             "USER_DEFINED_METADATA",
			"is_array":           isArray,
		},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}

	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	resp, err := client.CreateMetadataField(ctx, raw)
	if err != nil {
		return mapAPIErr(err)
	}
	format := viper.GetString("output")
	if format == "json" {
		return output.Render(format, resp)
	}
	return output.Render(format, []map[string]any{flattenOrgFieldItem(resp)})
}

func runMetadataFieldsUpdate(cmd *cobra.Command, args []string) error {
	display, _ := cmd.Flags().GetString("display-name")
	if strings.TrimSpace(display) == "" {
		return exitValidation(fmt.Errorf("display name must be non-empty"))
	}

	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	id, err := metadata.ResolveOrgMetadataFieldID(ctx, client, args[0])
	if err != nil {
		return mapAPIErr(err)
	}

	body := map[string]any{
		"data": map[string]any{
			"metadata_field_id":  id,
			"display_field_name": display,
		},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	resp, err := client.UpdateMetadataField(ctx, id, raw)
	if err != nil {
		return mapAPIErr(err)
	}
	format := viper.GetString("output")
	if format == "json" {
		return output.Render(format, resp)
	}
	return output.Render(format, []map[string]any{flattenOrgFieldItem(resp)})
}

func runMetadataFieldsDelete(cmd *cobra.Command, args []string) error {
	force, _ := cmd.Flags().GetBool("force")
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	id, err := metadata.ResolveOrgMetadataFieldID(ctx, client, args[0])
	if err != nil {
		return mapAPIErr(err)
	}
	if !force {
		ids, err := client.ListAllCollectionIDsByMetadataField(ctx, id)
		if err != nil {
			return mapAPIErr(err)
		}
		if len(ids) > 0 {
			preview := strings.Join(ids, ", ")
			if len(preview) > 400 {
				preview = preview[:400] + "…"
			}
			return exitValidation(fmt.Errorf("metadata field %q is still subscribed by %d collection(s) (%s) — pass --force to delete anyway", args[0], len(ids), preview))
		}
	}
	if err := client.DeleteMetadataField(ctx, id); err != nil {
		return mapAPIErr(err)
	}
	fmt.Fprintf(cmd.OutOrStdout(), "deleted metadata field %s\n", id)
	return nil
}

func flattenOrgFieldItem(item map[string]any) map[string]any {
	d := api.MetadataFieldDataFromItem(item)
	return map[string]any{
		"metadata_field_id":  api.StringField(d, "metadata_field_id", "metadataFieldId"),
		"db_field_name":      api.StringField(d, "db_field_name", "dbFieldName"),
		"display_field_name": api.StringField(d, "display_field_name", "displayFieldName"),
		"data_type":          fmt.Sprintf("%v", d["data_type"]),
		"origin":             fmt.Sprintf("%v", d["origin"]),
		"is_array":           d["is_array"],
	}
}

func dataTypeFromFlag(s string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "string":
		return "STRING", nil
	case "boolean":
		return "BOOLEAN", nil
	case "integer":
		return "INTEGER", nil
	case "decimal":
		return "DECIMAL", nil
	case "datetime":
		return "DATETIME", nil
	case "datetime-epoch":
		return "DATETIME_EPOCH", nil
	default:
		return "", fmt.Errorf("unknown data type %q (use string|boolean|integer|decimal|datetime|datetime-epoch)", s)
	}
}
