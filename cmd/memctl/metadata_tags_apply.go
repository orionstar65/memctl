package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/metadata"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newMetadataTagsApplyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "apply -f PATH",
		Short: "Bulk tagging from YAML, JSON, or CSV",
		RunE:  runMetadataTagsApply,
	}
	cmd.Flags().StringP("file", "f", "", "path to tagging file")
	cmd.Flags().String("format", "", "yaml|json|csv (default: from extension)")
	cmd.Flags().String("collection", "", "collection name or id (required for CSV files)")
	cmd.Flags().Bool("dry-run", false, "validate and print plan without submitting")
	cmd.Flags().String("export-errors", "", "write per-chunk failure JSON to this path")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func runMetadataTagsApply(cmd *cobra.Command, args []string) error {
	path, _ := cmd.Flags().GetString("file")
	format, _ := cmd.Flags().GetString("format")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	exportPath, _ := cmd.Flags().GetString("export-errors")
	collectionFlag, _ := cmd.Flags().GetString("collection")

	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}

	chunk := viper.GetInt("metadata.batch_size")
	if chunk <= 0 {
		chunk = 200
	}

	isCSV := strings.EqualFold(format, "csv") || strings.HasSuffix(strings.ToLower(path), ".csv")

	var batchRows []map[string]any
	var collectionID string

	if isCSV {
		if strings.TrimSpace(collectionFlag) == "" {
			return exitValidation(fmt.Errorf("--collection is required for CSV tagging files"))
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		crows, err := metadata.ParseTagCSV(strings.NewReader(string(b)))
		if err != nil {
			return exitValidation(err)
		}
		cid, err := metadata.ResolveCollectionID(ctx, client, collectionFlag)
		if err != nil {
			return exitValidation(err)
		}
		collectionID = cid
		for _, row := range crows {
			r := row
			rows, err := expandTaggingRow(ctx, client, collectionID, r.Field, r.Value, r.ContentID, r.ContentURL)
			if err != nil {
				return exitValidation(fmt.Errorf("csv line %d: %w", r.SourceLine, err))
			}
			batchRows = append(batchRows, rows...)
		}
	} else {
		f, err := metadata.ParseTagFilePath(path, format)
		if err != nil {
			return exitValidation(err)
		}
		cid, err := metadata.ResolveCollectionID(ctx, client, f.Collection)
		if err != nil {
			return exitValidation(err)
		}
		collectionID = cid
		for ei, e := range f.Entries {
			rows, err := metadata.ExpandTaggingEntry(ctx, client, collectionID, ei, e)
			if err != nil {
				return exitValidation(err)
			}
			batchRows = append(batchRows, rows...)
		}
	}

	if dryRun {
		fmt.Fprintf(cmd.OutOrStdout(), "dry-run: would submit %d association row(s) to collection %s\n", len(batchRows), collectionID)
		return nil
	}

	for i := 0; i < len(batchRows); i += chunk {
		j := i + chunk
		if j > len(batchRows) {
			j = len(batchRows)
		}
		part := batchRows[i:j]
		body := map[string]any{"collection_id": collectionID, "data": part}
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
			}
			return exitPartial(fmt.Errorf("chunk %d-%d: %d failed rows", i, j, len(fe)))
		}
	}
	fmt.Fprintf(cmd.OutOrStdout(), "applied %d association row(s)\n", len(batchRows))
	return nil
}

func expandTaggingRow(ctx context.Context, client *api.Client, collectionID, field, value, contentID, contentURL string) ([]map[string]any, error) {
	e := metadata.TagEntry{Field: field, Values: []string{value}}
	if contentID != "" {
		e.Content.IDs = []string{contentID}
	} else {
		e.Content.URLs = []string{contentURL}
	}
	return metadata.ExpandTaggingEntry(ctx, client, collectionID, 0, e)
}
