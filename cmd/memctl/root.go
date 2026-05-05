package main

import (
	"bitbucket.org/pryoninc/memctl/pkg/config"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

func newRootCmd(version, commit, buildDate string) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "memctl",
		Short: "Pryon knowledge collections and ingestion CLI",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if err := config.Init(cfgFile); err != nil {
			return err
		}
		// Bind after ReadInConfig so explicit CLI flags override file + MEMCTL_* env.
		return bindRootPersistentFlags(rootCmd)
	}

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "path to config file (default: ~/.config/memctl/config.yaml)")
	rootCmd.PersistentFlags().StringP("output", "o", "text", "output format (e.g. text, json)")
	rootCmd.PersistentFlags().String("api-url", "", "Knowledge REST API base URL")
	rootCmd.PersistentFlags().String("org-id", "", "organization ID")
	rootCmd.PersistentFlags().String("token", "", "bearer JWT (env MEMCTL_TOKEN; overrides config file token)")
	rootCmd.PersistentFlags().String("auth-audience", "", "OAuth resource audience (env MEMCTL_AUTH_AUDIENCE; default "+config.DefaultAuthAudience+")")

	rootCmd.AddCommand(newVersionCmd(version, commit, buildDate))
	rootCmd.AddCommand(newConfigCmd())
	rootCmd.AddCommand(newCollectionsCmd())
	rootCmd.AddCommand(newSourcesCmd())
	rootCmd.AddCommand(newActivateCmd())
	rootCmd.AddCommand(newRollbackCmd())
	rootCmd.AddCommand(newIngestCmd())
	rootCmd.AddCommand(newTuiCmd())
	rootCmd.AddCommand(newMetadataCmd())
	rootCmd.AddCommand(newInsightsCmd())
	rootCmd.AddCommand(newAuthCmd())

	return rootCmd
}

func bindRootPersistentFlags(root *cobra.Command) error {
	fs := root.PersistentFlags()
	if err := viper.BindPFlag(config.KeyOutput, fs.Lookup("output")); err != nil {
		return err
	}
	if err := viper.BindPFlag(config.KeyAPIURL, fs.Lookup("api-url")); err != nil {
		return err
	}
	if err := viper.BindPFlag(config.KeyOrgID, fs.Lookup("org-id")); err != nil {
		return err
	}
	if err := viper.BindPFlag(config.KeyToken, fs.Lookup("token")); err != nil {
		return err
	}
	if err := viper.BindPFlag(config.KeyAuthAudience, fs.Lookup("auth-audience")); err != nil {
		return err
	}
	return nil
}
