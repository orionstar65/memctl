package main

import (
	"context"
	"fmt"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/metadata"
	"github.com/spf13/cobra"
)

func newMetadataApplyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "apply -f manifest.yaml",
		Short: "Apply a declarative metadata manifest",
		RunE:  runMetadataManifestApply,
	}
	cmd.Flags().StringP("file", "f", "", "manifest YAML path")
	cmd.Flags().Bool("dry-run", false, "validate without writes")
	cmd.Flags().Bool("prune", false, "delete live-only resources (advanced)")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func runMetadataManifestApply(cmd *cobra.Command, args []string) error {
	path, _ := cmd.Flags().GetString("file")
	dry, _ := cmd.Flags().GetBool("dry-run")
	prune, _ := cmd.Flags().GetBool("prune")

	m, err := metadata.LoadManifest(path)
	if err != nil {
		return exitValidation(err)
	}
	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}
	if err := metadata.ApplyManifest(ctx, client, m, metadata.ApplyManifestOptions{DryRun: dry, Prune: prune}); err != nil {
		return mapAPIErr(err)
	}
	if dry {
		fmt.Fprintln(cmd.OutOrStdout(), "dry-run: manifest validated")
	} else {
		fmt.Fprintln(cmd.OutOrStdout(), "manifest applied")
	}
	return nil
}

func newMetadataDiffCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "diff -f manifest.yaml",
		Short: "Validate manifest and dry-run apply",
		RunE: func(cmd *cobra.Command, args []string) error {
			path, _ := cmd.Flags().GetString("file")
			m, err := metadata.LoadManifest(path)
			if err != nil {
				return exitValidation(err)
			}
			ctx := context.Background()
			client, err := api.NewClient(ctx)
			if err != nil {
				return mapAPIErr(err)
			}
			if err := metadata.ApplyManifest(ctx, client, m, metadata.ApplyManifestOptions{DryRun: true, Prune: false}); err != nil {
				return mapAPIErr(err)
			}
			return nil
		},
	}
	cmd.Flags().StringP("file", "f", "", "manifest YAML path")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func newMetadataExportCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "export COLLECTION",
		Short: "Export collection metadata as a manifest YAML skeleton",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			client, err := api.NewClient(ctx)
			if err != nil {
				return mapAPIErr(err)
			}
			s, err := metadata.ExportCollectionManifest(ctx, client, args[0])
			if err != nil {
				return mapAPIErr(err)
			}
			fmt.Fprint(cmd.OutOrStdout(), s)
			return nil
		},
	}
}
