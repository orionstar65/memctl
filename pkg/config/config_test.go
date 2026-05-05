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

func TestInit_AuthNonSecretFromEnv(t *testing.T) {
	t.Cleanup(viper.Reset)

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("api_url: https://example.com\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEMCTL_AUTH_CLIENT_ID", "env-client")
	t.Setenv("MEMCTL_AUTH_TOKEN_URL", "https://idp.example/token")
	t.Setenv("MEMCTL_AUTH_USERNAME", "env-user")
	t.Setenv("MEMCTL_AUTH_INSECURE", "true")

	if err := Init(cfgPath); err != nil {
		t.Fatal(err)
	}

	if got := viper.GetString(KeyAuthClientID); got != "env-client" {
		t.Fatalf("auth.client_id: got %q", got)
	}
	if got := viper.GetString(KeyAuthTokenURL); got != "https://idp.example/token" {
		t.Fatalf("auth.token_url: got %q", got)
	}
	if got := viper.GetString(KeyAuthUsername); got != "env-user" {
		t.Fatalf("auth.username: got %q", got)
	}
	if !viper.GetBool(KeyAuthInsecure) {
		t.Fatal("auth.insecure: want true from env")
	}
}

func TestInit_AuthPasswordAndSecretNeverFromEnv(t *testing.T) {
	t.Cleanup(viper.Reset)

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	yaml := `api_url: https://example.com
auth:
  password: from-file-pass
  client_secret: from-file-secret
`
	if err := os.WriteFile(cfgPath, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEMCTL_AUTH_PASSWORD", "from-env-pass")
	t.Setenv("MEMCTL_AUTH_CLIENT_SECRET", "from-env-secret")

	if err := Init(cfgPath); err != nil {
		t.Fatal(err)
	}

	if got := viper.GetString(KeyAuthPassword); got != "from-file-pass" {
		t.Fatalf("auth.password: got %q want file only", got)
	}
	if got := viper.GetString(KeyAuthClientSecret); got != "from-file-secret" {
		t.Fatalf("auth.client_secret: got %q want file only", got)
	}
}

func TestInit_AuthPasswordEnvIgnoredWhenNoConfigFile(t *testing.T) {
	t.Cleanup(viper.Reset)

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("MEMCTL_AUTH_PASSWORD", "should-not-apply")
	t.Setenv("MEMCTL_AUTH_CLIENT_SECRET", "also-no")

	if err := Init(""); err != nil {
		t.Fatal(err)
	}

	if got := viper.GetString(KeyAuthPassword); got != "" {
		t.Fatalf("auth.password: got %q want empty when no file", got)
	}
	if got := viper.GetString(KeyAuthClientSecret); got != "" {
		t.Fatalf("auth.client_secret: got %q want empty when no file", got)
	}
}

func TestAuthAudience_Default(t *testing.T) {
	t.Cleanup(viper.Reset)
	if got := AuthAudience(); got != DefaultAuthAudience {
		t.Fatalf("AuthAudience: got %q want default", got)
	}
}

func TestInit_AuthAudienceFromEnv(t *testing.T) {
	t.Cleanup(viper.Reset)

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("api_url: https://example.com\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEMCTL_AUTH_AUDIENCE", "https://custom.example/api")

	if err := Init(cfgPath); err != nil {
		t.Fatal(err)
	}
	if got := viper.GetString(KeyAuthAudience); got != "https://custom.example/api" {
		t.Fatalf("auth.audience: got %q", got)
	}
	if got := AuthAudience(); got != "https://custom.example/api" {
		t.Fatalf("AuthAudience(): got %q", got)
	}
}

func TestInit_AuthOrgIDFromEnv(t *testing.T) {
	t.Cleanup(viper.Reset)

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("api_url: https://example.com\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEMCTL_AUTH_ORG_ID", "org-from-auth-env")

	if err := Init(cfgPath); err != nil {
		t.Fatal(err)
	}
	if got := viper.GetString(KeyAuthOrgID); got != "org-from-auth-env" {
		t.Fatalf("auth.org_id: got %q", got)
	}
}
