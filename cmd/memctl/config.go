package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"bitbucket.org/pryoninc/memctl/pkg/config"
	"github.com/spf13/cobra"
)

func newConfigCmd() *cobra.Command {
	cfgCmd := &cobra.Command{
		Use:   "config",
		Short: "Configuration file helpers",
	}

	initCmd := &cobra.Command{
		Use:   "init PATH",
		Short: "Write a template configuration file to PATH",
		Long: `Write a commented YAML template so you can fill in api_url, org_id, and other settings.

Example:
  memctl config init ~/.config/memctl/config.yaml
  memctl config init ./memctl.yaml --force`,
		Args: cobra.ExactArgs(1),
		RunE: runConfigInit,
	}
	initCmd.Flags().BoolP("force", "f", false, "overwrite PATH if it already exists")

	cfgCmd.AddCommand(initCmd)
	return cfgCmd
}

func runConfigInit(cmd *cobra.Command, args []string) error {
	path := args[0]
	force, err := cmd.Flags().GetBool("force")
	if err != nil {
		return err
	}

	if path == "" {
		return errors.New("PATH must not be empty")
	}

	if _, err := os.Stat(path); err == nil && !force {
		return fmt.Errorf("refusing to overwrite %q (use --force)", path)
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create parent directories: %w", err)
	}

	content := config.DefaultTemplateYAML()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Wrote template configuration to %s\n", path)
	return nil
}
