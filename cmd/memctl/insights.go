package main

import "github.com/spf13/cobra"

func newInsightsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "insights",
		Short: "Pryon Insights collection groups, documents, topics, and metadata (v1alpha1 REST API)",
	}
	cmd.AddCommand(newInsightsCollectionGroupsCmd())
	cmd.AddCommand(newInsightsDocumentsCmd())
	cmd.AddCommand(newInsightsChunksCmd())
	cmd.AddCommand(newInsightsTopicsCmd())
	cmd.AddCommand(newInsightsMetadataFieldsCmd())
	return cmd
}
