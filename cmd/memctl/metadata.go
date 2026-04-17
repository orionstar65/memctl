package main

import "github.com/spf13/cobra"

func newMetadataCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "metadata",
		Short: "User-defined metadata (fields, collection fields, values, tags, sync)",
	}
	cmd.AddCommand(newMetadataFieldsCmd())
	cmd.AddCommand(newMetadataCollectionFieldsCmd())
	cmd.AddCommand(newMetadataValuesCmd())
	cmd.AddCommand(newMetadataTagsCmd())
	cmd.AddCommand(newMetadataApplyCmd())
	cmd.AddCommand(newMetadataDiffCmd())
	cmd.AddCommand(newMetadataExportCmd())
	cmd.AddCommand(newMetadataSyncCmd())
	return cmd
}
