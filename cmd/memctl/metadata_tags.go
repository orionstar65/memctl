package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/metadata"
	"bitbucket.org/pryoninc/memctl/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newMetadataTagsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tags",
		Short: "Apply metadata values to content (batch associations)",
	}

	setCmd := &cobra.Command{
		Use:   "set COLLECTION",
		Short: "Tag content with canonical field values",
		Args:  cobra.ExactArgs(1),
		RunE:  runMetadataTagsSet,
	}
	setCmd.Flags().String("field", "", "metadata field (name or id)")
	setCmd.Flags().StringArray("value", nil, "canonical value (repeat for array fields)")
	setCmd.Flags().StringArray("content-id", nil, "content UUID (repeatable)")
	setCmd.Flags().StringArray("content-url", nil, "content source_location (repeatable)")
	setCmd.Flags().Bool("replace", false, "replace existing values for this field (array: full replace; scalar: overwrite)")
	setCmd.Flags().Bool("sync", false, "after success, run metadata sync query extraction for this collection (see metadata sync query-extraction)")
	setCmd.Flags().String("export-errors", "", "write per-row failure JSON to this path")
	_ = setCmd.MarkFlagRequired("field")
	_ = setCmd.MarkFlagRequired("value")
	cmd.AddCommand(setCmd)

	unsetCmd := &cobra.Command{
		Use:   "unset COLLECTION",
		Short: "Clear metadata values for a field on content",
		Args:  cobra.ExactArgs(1),
		RunE:  runMetadataTagsUnset,
	}
	unsetCmd.Flags().String("field", "", "metadata field (name or id)")
	unsetCmd.Flags().StringArray("content-id", nil, "content UUID (repeatable)")
	unsetCmd.Flags().StringArray("content-url", nil, "content source_location (repeatable)")
	_ = unsetCmd.MarkFlagRequired("field")
	cmd.AddCommand(unsetCmd)

	listCmd := &cobra.Command{
		Use:   "list COLLECTION",
		Short: "List metadata content associations",
		Args:  cobra.ExactArgs(1),
		RunE:  runMetadataTagsList,
	}
	listCmd.Flags().String("field", "", "filter by org db_field_name")
	listCmd.Flags().String("value", "", "filter by canonical value")
	listCmd.Flags().String("content-id", "", "filter by content id")
	listCmd.Flags().String("content-url", "", "filter by source URL (resolved when possible)")
	cmd.AddCommand(listCmd)
	cmd.AddCommand(newMetadataTagsApplyCmd())

	return cmd
}

func runMetadataTagsSet(cmd *cobra.Command, args []string) error {
	values, _ := cmd.Flags().GetStringArray("value")
	contentIDs, _ := cmd.Flags().GetStringArray("content-id")
	contentURLs, _ := cmd.Flags().GetStringArray("content-url")
	replace, _ := cmd.Flags().GetBool("replace")
	syncQE, _ := cmd.Flags().GetBool("sync")
	exportPath, _ := cmd.Flags().GetString("export-errors")
	fieldName, _ := cmd.Flags().GetString("field")

	if len(contentIDs) == 0 && len(contentURLs) == 0 {
		return exitValidation(fmt.Errorf("provide at least one --content-id or --content-url"))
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
	udm, err := metadata.ResolveCollectionUDMField(ctx, client, collectionID, fieldName)
	if err != nil {
		return mapAPIErr(err)
	}
	ud := api.UDMFieldDataFromItem(udm)
	udmID := api.StringField(ud, "user_defined_metadata_field_id", "userDefinedMetadataFieldId")
	metaFieldID := api.StringField(ud, "metadata_field_id", "metadataFieldId")

	org, err := client.GetMetadataField(ctx, metaFieldID)
	if err != nil {
		return mapAPIErr(err)
	}
	od := api.MetadataFieldDataFromItem(org)
	dbName := api.StringField(od, "db_field_name", "dbFieldName")
	dt := metadata.NormalizeDataType(od["data_type"])
	isArray := false
	if b, ok := od["is_array"].(bool); ok {
		isArray = b
	}

	targets, err := resolveContentTargets(ctx, client, collectionID, contentIDs, contentURLs)
	if err != nil {
		return err
	}

	parsed, err := metadata.ParseValuesForField(dt, isArray, values)
	if err != nil {
		return exitValidation(err)
	}
	baseVals := parsedToValueStrings(parsed, isArray)

	var rows []map[string]any
	for _, t := range targets {
		valStrs := baseVals
		if isArray && !replace {
			ex, err := existingTagValues(ctx, client, collectionID, udmID, dbName, t)
			if err != nil {
				return mapAPIErr(err)
			}
			valStrs = mergeValueStrings(true, ex, baseVals, false)
		}
		for _, vs := range valStrs {
			rows = append(rows, assocRow(udmID, dbName, vs, t))
		}
	}

	return postTagBatch(cmd, ctx, client, collectionID, rows, exportPath, syncQE)
}

func parsedToValueStrings(parsed any, isArray bool) []string {
	if isArray {
		arr, ok := parsed.([]any)
		if !ok {
			return []string{canonicalForAssoc(parsed)}
		}
		var out []string
		for _, el := range arr {
			out = append(out, canonicalForAssoc(el))
		}
		return out
	}
	return []string{canonicalForAssoc(parsed)}
}

type contentTarget struct {
	id       string
	useLoc   bool
	locValue string
}

func assocRow(udmID, dbName, value string, t contentTarget) map[string]any {
	row := map[string]any{
		"user_defined_metadata_field_id": udmID,
		"metadata_field_name":            dbName,
		"metadata_field_value":           value,
	}
	if t.useLoc {
		row["content_filter"] = map[string]any{"content_source_location": t.locValue}
	} else {
		row["content_filter"] = map[string]any{"content_id": t.id}
	}
	return row
}

func canonicalForAssoc(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return fmt.Sprintf("%g", t)
	case bool:
		return fmt.Sprintf("%t", t)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func resolveContentTargets(ctx context.Context, client *api.Client, collectionID string, ids, urls []string) ([]contentTarget, error) {
	policy := strings.ToLower(strings.TrimSpace(viper.GetString("metadata.url_ambiguity_policy")))
	if policy == "" {
		policy = "fallback"
	}
	var out []contentTarget
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		out = append(out, contentTarget{id: id})
	}
	for _, raw := range urls {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		cid, amb, err := metadata.ResolveContentURL(ctx, client, collectionID, raw)
		if err != nil {
			if len(amb) > 0 {
				return nil, exitValidation(fmt.Errorf("ambiguous URL %q matches %d contents (use --content-id): %v", raw, len(amb), amb))
			}
			return nil, err
		}
		if cid != "" {
			out = append(out, contentTarget{id: cid})
			continue
		}
		if policy == "strict" {
			return nil, exitValidation(fmt.Errorf("no content matched URL %q (set metadata.url_ambiguity_policy=fallback to submit source_location)", raw))
		}
		fmt.Fprintf(os.Stderr, "warning: no local match for URL %q; submitting content_source_location for server-side resolution\n", raw)
		out = append(out, contentTarget{useLoc: true, locValue: raw})
	}
	if len(out) == 0 {
		return nil, exitValidation(fmt.Errorf("no content targets resolved"))
	}
	return out, nil
}

func existingTagValues(ctx context.Context, client *api.Client, collectionID, udmID, dbName string, t contentTarget) ([]string, error) {
	q := url.Values{}
	q.Set("metadata_field_name", dbName)
	items, err := client.ListAllUserDefinedMetadataContentAssociations(ctx, collectionID, q)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, raw := range items {
		row := api.UnwrapData(raw)
		if api.StringField(row, "user_defined_metadata_field_id", "userDefinedMetadataFieldId") != udmID {
			continue
		}
		cf, _ := row["content_filter"].(map[string]any)
		if cf == nil {
			if m, ok := row["contentFilter"].(map[string]any); ok {
				cf = m
			}
		}
		if t.useLoc {
			loc := api.StringField(cf, "content_source_location", "contentSourceLocation")
			if strings.TrimSpace(loc) != strings.TrimSpace(t.locValue) {
				continue
			}
		} else {
			if api.StringField(cf, "content_id", "contentId") != t.id {
				continue
			}
		}
		v := api.StringField(row, "metadata_field_value", "metadataFieldValue")
		if v != "" {
			out = append(out, v)
		}
	}
	return out, nil
}

func mergeValueStrings(isArray bool, existing, newVals []string, replace bool) []string {
	if replace || !isArray {
		return newVals
	}
	seen := map[string]struct{}{}
	var out []string
	for _, e := range existing {
		if e == "" {
			continue
		}
		if _, ok := seen[e]; !ok {
			seen[e] = struct{}{}
			out = append(out, e)
		}
	}
	for _, n := range newVals {
		if _, ok := seen[n]; !ok {
			seen[n] = struct{}{}
			out = append(out, n)
		}
	}
	return out
}

func postTagBatch(cmd *cobra.Command, ctx context.Context, client *api.Client, collectionID string, data []map[string]any, exportPath string, syncQueryExtraction bool) error {
	body := map[string]any{
		"collection_id": collectionID,
		"data":          data,
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	resp, err := client.BatchUpdateUserDefinedMetadataContentAssociations(ctx, raw)
	if err != nil {
		return mapAPIErr(err)
	}
	if fe := extractTagBatchFailures(resp); len(fe) > 0 {
		if exportPath != "" {
			b, _ := json.MarshalIndent(fe, "", "  ")
			_ = os.WriteFile(exportPath, append(b, '\n'), 0o600)
			fmt.Fprintf(os.Stderr, "Wrote errors to %s\n", exportPath)
		}
		return exitPartial(fmt.Errorf("batch completed with %d failed row(s)", len(fe)))
	}

	var syncResp map[string]any
	if syncQueryExtraction {
		syncBody := []byte(fmt.Sprintf(`{"collectionId":%q}`, collectionID))
		syncResp, err = client.SyncCollectionMetadataQueryExtraction(ctx, collectionID, syncBody)
		if err != nil {
			return mapAPIErr(err)
		}
	}

	format := viper.GetString("output")
	if format == "json" {
		if syncQueryExtraction {
			return output.Render(format, map[string]any{
				"batch":                       resp,
				"syncMetadataQueryExtraction": syncResp,
			})
		}
		return output.Render(format, resp)
	}
	fmt.Fprintf(cmd.OutOrStdout(), "updated %d association row(s)\n", len(data))
	if syncQueryExtraction {
		fmt.Fprintf(cmd.OutOrStdout(), "synced metadata query extraction\n")
	}
	return nil
}

func extractTagBatchFailures(resp map[string]any) []map[string]any {
	// Generic: look for common error array keys from API gateways.
	for _, key := range []string{"errors", "failures", "error_details", "partial_failures"} {
		if arr, ok := resp[key].([]any); ok {
			var out []map[string]any
			for _, el := range arr {
				if m, ok := el.(map[string]any); ok {
					out = append(out, m)
				}
			}
			if len(out) > 0 {
				return out
			}
		}
	}
	return nil
}

func runMetadataTagsUnset(cmd *cobra.Command, args []string) error {
	contentIDs, _ := cmd.Flags().GetStringArray("content-id")
	contentURLs, _ := cmd.Flags().GetStringArray("content-url")
	fieldName, _ := cmd.Flags().GetString("field")
	if strings.TrimSpace(fieldName) == "" {
		return exitValidation(fmt.Errorf("--field is required"))
	}
	if len(contentIDs) == 0 && len(contentURLs) == 0 {
		return exitValidation(fmt.Errorf("provide at least one --content-id or --content-url"))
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
	udm, err := metadata.ResolveCollectionUDMField(ctx, client, collectionID, fieldName)
	if err != nil {
		return mapAPIErr(err)
	}
	ud := api.UDMFieldDataFromItem(udm)
	udmID := api.StringField(ud, "user_defined_metadata_field_id", "userDefinedMetadataFieldId")
	metaFieldID := api.StringField(ud, "metadata_field_id", "metadataFieldId")
	org, err := client.GetMetadataField(ctx, metaFieldID)
	if err != nil {
		return mapAPIErr(err)
	}
	dbName := api.StringField(api.MetadataFieldDataFromItem(org), "db_field_name", "dbFieldName")

	targets, err := resolveContentTargets(ctx, client, collectionID, contentIDs, contentURLs)
	if err != nil {
		return err
	}
	var rows []map[string]any
	for _, t := range targets {
		row := map[string]any{
			"user_defined_metadata_field_id": udmID,
			"metadata_field_name":            dbName,
			"metadata_field_value":           "",
		}
		if t.useLoc {
			row["content_filter"] = map[string]any{"content_source_location": t.locValue}
		} else {
			row["content_filter"] = map[string]any{"content_id": t.id}
		}
		rows = append(rows, row)
	}
	body := map[string]any{"collection_id": collectionID, "data": rows}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	resp, err := client.BatchUpdateUserDefinedMetadataContentAssociations(ctx, raw)
	if err != nil {
		return mapAPIErr(err)
	}
	return output.Render(viper.GetString("output"), resp)
}

func runMetadataTagsList(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	collectionID, err := metadata.ResolveCollectionID(ctx, client, args[0])
	if err != nil {
		return exitValidation(err)
	}
	q := url.Values{}
	if fn, _ := cmd.Flags().GetString("field"); fn != "" {
		q.Set("metadata_field_name", fn)
	}
	if v, _ := cmd.Flags().GetString("value"); v != "" {
		q.Set("metadata_field_value", v)
	}
	// gRPC-JSON / grpc-gateway nested query params use each field’s JSON name (see proto json= tags),
	// not proto snake_case, e.g. contentFilter.contentId — not content_filter.content_id.
	if cid, _ := cmd.Flags().GetString("content-id"); cid != "" {
		q.Set("contentFilter.contentId", cid)
	}
	if raw, _ := cmd.Flags().GetString("content-url"); raw != "" {
		q.Set("contentFilter.contentSourceLocation", raw)
	}
	items, err := client.ListAllUserDefinedMetadataContentAssociations(ctx, collectionID, q)
	if err != nil {
		return mapAPIErr(err)
	}
	format := viper.GetString("output")
	if format == "json" {
		return output.Render(format, map[string]any{"items": items})
	}
	return output.Render(format, items)
}
