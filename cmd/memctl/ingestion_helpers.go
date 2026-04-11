package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/atotto/clipboard"
	"github.com/spf13/cobra"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/service"
)

func registerIngestExportFlags(cmd *cobra.Command) {
	cmd.Flags().String("export-errors", "", "write ingestion failure details as JSON to this path")
	cmd.Flags().Bool("copy-errors", false, "copy ingestion failure JSON to the clipboard")
}

func finishIngestion(ctx context.Context, client *api.Client, domainID, collectionID string, doActivate bool, exportPath string, copyErr bool) error {
	outcome, err := service.CollectIngestionOutcome(ctx, client, domainID)
	if err != nil {
		return mapAPIErr(err)
	}

	total := outcome.Ingested + outcome.Failed
	fmt.Fprintf(os.Stderr, "Ingestion summary: %d succeeded, %d failed (of %d content items)\n", outcome.Ingested, outcome.Failed, total)

	if len(outcome.Failures) > 0 {
		b, err := json.MarshalIndent(outcome.Failures, "", "  ")
		if err != nil {
			return err
		}
		if exportPath != "" {
			if err := os.WriteFile(exportPath, append(b, '\n'), 0o600); err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "Wrote errors to %s\n", exportPath)
		}
		if copyErr {
			if err := clipboard.WriteAll(string(b)); err != nil {
				return fmt.Errorf("clipboard: %w", err)
			}
			fmt.Fprintln(os.Stderr, "Copied error details to clipboard")
		}
	}

	if doActivate {
		if !outcome.ShouldActivate() {
			return exitFailure(fmt.Errorf("ingestion produced no successful documents; domain not activated"))
		}
		if collectionID == "" {
			return fmt.Errorf("activate: missing collection id")
		}
		patch := map[string]any{
			"collection_id":       collectionID,
			"knowledge_domain_id": domainID,
		}
		body, err := json.Marshal(patch)
		if err != nil {
			return err
		}
		if _, err := client.SetActiveDomain(ctx, collectionID, body); err != nil {
			return mapAPIErr(err)
		}
		fmt.Println("activated knowledge domain on collection")
	}

	switch outcome.CLIExitCode() {
	case 1:
		return exitFailure(fmt.Errorf("ingestion did not produce any successful documents"))
	case 3:
		return exitPartial(fmt.Errorf("ingestion completed with errors: %d succeeded, %d failed", outcome.Ingested, outcome.Failed))
	default:
		return nil
	}
}
