package main

import (
	"context"
	"fmt"
	"time"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/service"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newCollectionsCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a collection and start ingestion for one or more source URLs",
		RunE:  runCollectionsCreate,
	}
	cmd.Flags().String("name", "", "collection display name (required)")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().StringArrayP("source", "s", nil, "source URL (repeatable)")
	cmd.Flags().String("connector", "", "override service_id for every source (required for file:// when the API rejects empty service_id)")
	cmd.Flags().String("description", "", "collection description")
	cmd.Flags().String("code-name", "", "ingestion generation: Ge, Se, or Br (default Ge or defaults.code_name)")
	cmd.Flags().Bool("watch", false, "poll domain status until workflow completes")
	cmd.Flags().Bool("no-activate", false, "do not PATCH domain:setActive after ingestion completes")
	registerIngestExportFlags(cmd)
	return cmd
}

func runCollectionsCreate(cmd *cobra.Command, args []string) error {
	name, _ := cmd.Flags().GetString("name")
	sources, _ := cmd.Flags().GetStringArray("source")
	connector, _ := cmd.Flags().GetString("connector")
	desc, _ := cmd.Flags().GetString("description")
	codeName, _ := cmd.Flags().GetString("code-name")
	watch, _ := cmd.Flags().GetBool("watch")
	noActivate, _ := cmd.Flags().GetBool("no-activate")
	exportErr, _ := cmd.Flags().GetString("export-errors")
	copyErr, _ := cmd.Flags().GetBool("copy-errors")

	if len(sources) == 0 {
		return fmt.Errorf("at least one --source is required")
	}
	if codeName == "" {
		codeName = viper.GetString("defaults.code_name")
	}
	if codeName == "" {
		codeName = "Ge"
	}
	if err := service.ValidateCodeName(codeName); err != nil {
		return err
	}

	inputs := make([]service.SourceInput, 0, len(sources))
	for _, s := range sources {
		inputs = append(inputs, service.SourceInput{URL: s})
	}

	ctx := context.Background()
	watchCtx, watchCancel := context.WithTimeout(ctx, 60*time.Minute)
	defer watchCancel()

	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}

	if connector != "" {
		for i := range inputs {
			inputs[i].ServiceID = connector
		}
	} else {
		inputs = service.EnrichSourcesWithOrgServices(ctx, client, inputs)
	}

	spec := service.CreateCollectionSpec{
		Name:        name,
		Description: desc,
		CodeName:    codeName,
		Sources:     inputs,
	}
	body, err := service.BuildCreateWithSourcesBody(spec)
	if err != nil {
		return err
	}

	raw, err := client.CreateDomainWithSources(ctx, body)
	if err != nil {
		return mapAPIErr(err)
	}

	kid := api.ExtractKnowledgeDomainID(raw)
	cid := api.ExtractCollectionID(raw)
	fmt.Printf("knowledge_domain_id=%s collection_id=%s\n", kid, cid)

	if kid == "" {
		return nil
	}

	switch {
	case !noActivate:
		if err := service.WatchDomain(watchCtx, client, kid, service.WatchOptions{PollInterval: 2 * time.Second}); err != nil {
			return mapAPIErr(err)
		}
		if cid == "" {
			return fmt.Errorf("activate: missing collection id in API response")
		}
		return finishIngestion(ctx, client, kid, cid, true, exportErr, copyErr)
	case watch:
		if err := service.WatchDomain(watchCtx, client, kid, service.WatchOptions{PollInterval: 2 * time.Second}); err != nil {
			return mapAPIErr(err)
		}
		return finishIngestion(ctx, client, kid, cid, false, exportErr, copyErr)
	}
	return nil
}

func runCollectionsDelete(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	if err := client.DeleteCollection(ctx, args[0]); err != nil {
		return mapAPIErr(err)
	}
	fmt.Println("collection deleted")
	return nil
}
