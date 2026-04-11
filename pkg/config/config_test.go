package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

func TestInit_ConfigFileThenEnv(t *testing.T) {
	t.Cleanup(viper.Reset)

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("api_url: https://from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEMCTL_API_URL", "https://from-env")

	if err := Init(cfgPath); err != nil {
		t.Fatal(err)
	}

	// Env overrides file for the same key (viper default merge order after AutomaticEnv).
	if got := viper.GetString(KeyAPIURL); got != "https://from-env" {
		t.Fatalf("api_url: got %q want env override", got)
	}
}

func TestInit_FlagOverridesAfterBind(t *testing.T) {
	t.Cleanup(viper.Reset)

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("api_url: https://from-file\norg_id: from-file-org\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEMCTL_API_URL", "https://from-env")

	if err := Init(cfgPath); err != nil {
		t.Fatal(err)
	}

	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	fs.String("api-url", "https://from-flag", "")
	if err := fs.Set("api-url", "https://from-flag"); err != nil {
		t.Fatal(err)
	}
	if err := viper.BindPFlag(KeyAPIURL, fs.Lookup("api-url")); err != nil {
		t.Fatal(err)
	}

	if got := viper.GetString(KeyAPIURL); got != "https://from-flag" {
		t.Fatalf("api_url: got %q want flag override", got)
	}
	if got := viper.GetString(KeyOrgID); got != "from-file-org" {
		t.Fatalf("org_id: got %q from file", got)
	}
}
