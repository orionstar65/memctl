package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/service"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newSourcesAddCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add COLLECTION_ID [URL ...]",
		Short: "Add sources to an existing collection (next-version with sources)",
		Args:  cobra.MinimumNArgs(2),
		RunE:  runSourcesAdd,
	}
	cmd.Flags().String("mode", "INGEST_CHANGED_CONTENTS", "ingestion mode")
	cmd.Flags().String("code-name", "", "Ge | Se | Br (default Ge or defaults.code_name)")
	cmd.Flags().String("display-name", "", "optional display name when exactly one URL is provided")
	cmd.Flags().String("source-name", "", "same as --display-name (per bead naming)")
	cmd.Flags().String("connector", "", "override service_id for every source")
	cmd.Flags().Bool("watch", false, "poll domain status without activating (only with --no-activate)")
	cmd.Flags().Bool("no-activate", false, "do not PATCH domain:setActive after ingestion completes")
	return cmd
}

func runSourcesAdd(cmd *cobra.Command, args []string) error {
	collectionID := args[0]
	urls := args[1:]
	mode, _ := cmd.Flags().GetString("mode")
	codeName, _ := cmd.Flags().GetString("code-name")
	displayName, _ := cmd.Flags().GetString("display-name")
	sourceName, _ := cmd.Flags().GetString("source-name")
	connector, _ := cmd.Flags().GetString("connector")
	watch, _ := cmd.Flags().GetBool("watch")
	noActivate, _ := cmd.Flags().GetBool("no-activate")

	if codeName == "" {
		codeName = viper.GetString("defaults.code_name")
	}
	if codeName == "" {
		codeName = "Ge"
	}
	if err := service.ValidateCodeName(codeName); err != nil {
		return err
	}
	if sourceName != "" && displayName != "" {
		return fmt.Errorf("use only one of --source-name and --display-name")
	}
	if sourceName != "" {
		displayName = sourceName
	}
	if len(urls) == 1 && displayName != "" {
		// applied below
	} else if displayName != "" {
		return fmt.Errorf("--display-name / --source-name is only valid with exactly one URL")
	}

	ctx := context.Background()
	watchCtx, watchCancel := context.WithTimeout(ctx, 60*time.Minute)
	defer watchCancel()

	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}

	col, err := client.GetCollection(ctx, collectionID)
	if err != nil {
		return mapAPIErr(err)
	}
	collectionTitle := api.StringField(api.UnwrapData(col), "display_name", "displayName")
	if collectionTitle == "" {
		collectionTitle = collectionID
	}

	dom, err := client.GetCollectionActiveDomain(ctx, collectionID)
	if err != nil {
		return mapAPIErr(err)
	}
	ancestor, err := api.DomainIDFromCollectionDomain(dom)
	if err != nil {
		return mapAPIErr(err)
	}

	inputs := make([]service.SourceInput, 0, len(urls))
	for _, u := range urls {
		inputs = append(inputs, service.SourceInput{URL: u})
	}
	if len(urls) == 1 && displayName != "" {
		inputs[0].DisplayName = displayName
	}
	if connector != "" {
		for i := range inputs {
			inputs[i].ServiceID = connector
		}
	} else {
		inputs = service.EnrichSourcesWithOrgServices(ctx, client, inputs)
	}

	body, err := service.BuildNextVersionBody(service.NextVersionSpec{
		DisplayName:               collectionTitle,
		CollectionID:              collectionID,
		AncestorKnowledgeDomainID: ancestor,
		CodeName:                  codeName,
		Mode:                      mode,
		Sources:                   inputs,
	})
	if err != nil {
		return err
	}

	raw, err := client.CreateNextVersionWithSources(ctx, body)
	if err != nil {
		return mapAPIErr(err)
	}

	kid := api.ExtractKnowledgeDomainID(raw)
	fmt.Printf("knowledge_domain_id=%s collection_id=%s\n", kid, collectionID)

	if kid == "" {
		return nil
	}

	switch {
	case !noActivate:
		if err := service.WatchDomain(watchCtx, client, kid, service.WatchOptions{PollInterval: 2 * time.Second}); err != nil {
			return mapAPIErr(err)
		}
		patch := map[string]any{
			"collection_id":       collectionID,
			"knowledge_domain_id": kid,
		}
		b, err := json.Marshal(patch)
		if err != nil {
			return err
		}
		if _, err := client.SetActiveDomain(ctx, collectionID, b); err != nil {
			return mapAPIErr(err)
		}
		fmt.Println("activated knowledge domain on collection")
	case watch:
		if err := service.WatchDomain(watchCtx, client, kid, service.WatchOptions{PollInterval: 2 * time.Second}); err != nil {
			return mapAPIErr(err)
		}
	}
	return nil
}
