package main

import (
	"context"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newSourcesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sources",
		Short: "Inspect sources (content groups and contents) for a collection",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "list COLLECTION_ID",
		Short: "List content groups and their contents for the collection's active domain",
		Args:  cobra.ExactArgs(1),
		RunE:  runSourcesList,
	})
	cmd.AddCommand(newSourcesAddCmd())
	cmd.AddCommand(newSourcesDiscoverCmd())
	return cmd
}

func runSourcesList(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	collectionID := args[0]
	dom, err := client.GetCollectionActiveDomain(ctx, collectionID)
	if err != nil {
		return mapAPIErr(err)
	}
	domainID, err := api.DomainIDFromCollectionDomain(dom)
	if err != nil {
		return mapAPIErr(err)
	}
	groups, err := client.ListAllContentGroups(ctx, domainID)
	if err != nil {
		return mapAPIErr(err)
	}

	// List-by-domain may return sparse group.data; GET /content-groups/{id} matches a direct API view.
	client.EnrichContentGroupsInPlace(ctx, groups)

	var report []map[string]any
	for _, g := range groups {
		// List responses often wrap the resource in { "data": { "content_group_id": … }, "metadata": … }.
		cgID := api.StringField(api.UnwrapData(g), "content_group_id", "contentGroupId", "id")
		if cgID == "" {
			report = append(report, map[string]any{
				"content_group": g,
				"contents":      []map[string]any{},
				"warning":       "missing content_group id",
			})
			continue
		}
		contents, err := client.ListAllContents(ctx, cgID)
		if err != nil {
			return mapAPIErr(err)
		}
		report = append(report, map[string]any{
			"content_group": g,
			"contents":      contents,
		})
	}

	return output.Render(viper.GetString("output"), report)
}
