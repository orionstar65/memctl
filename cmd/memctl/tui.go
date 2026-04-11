package main

import (
	"context"

	"bitbucket.org/pryoninc/memctl/internal/tui"
	"github.com/spf13/cobra"
)

func newTuiCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Interactive terminal UI for collections and ingestion",
		RunE: func(cmd *cobra.Command, args []string) error {
			return tui.Run(context.Background())
		},
	}
}
