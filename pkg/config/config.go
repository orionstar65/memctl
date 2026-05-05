package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

// Viper keys for root flags and config file (YAML uses snake_case keys).
const (
	KeyOutput = "output"
	KeyAPIURL = "api_url"
	KeyOrgID  = "org_id"
	KeyToken  = "token"

	// OAuth / auth credential keys (nested under auth.* in YAML).
	KeyAuthClientID     = "auth.client_id"
	KeyAuthClientSecret = "auth.client_secret"
	KeyAuthTokenURL     = "auth.token_url"
	KeyAuthUsername     = "auth.username"
	KeyAuthPassword     = "auth.password"
	KeyAuthInsecure     = "auth.insecure"
	KeyAuthEmail        = "auth.email"
	KeyAuthAudience     = "auth.audience"
	KeyAuthOrgID        = "auth.org_id"
)

// DefaultAuthAudience is the OAuth resource audience used for Pryon APIs when auth.audience is unset.
const DefaultAuthAudience = "https://pryon/api"

// Init loads optional config file and environment variables (MEMCTL_*).
// CLI flags should be bound with viper.BindPFlag after Init so they override file/env.
func Init(cfgFile string) error {
	v := viper.GetViper()

	if cfgFile != "" {
		v.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("user home: %w", err)
		}
		v.AddConfigPath(filepath.Join(home, ".config", "memctl"))
		v.SetConfigName("config")
		v.SetConfigType("yaml")
	}

	v.SetEnvPrefix("MEMCTL")
	v.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	v.AutomaticEnv()
	// Nested auth.* keys are not always picked up by AutomaticEnv; bind explicitly.
	// Do not bind password or client_secret — those are file-only (see applyAuthSecretsFromFileOnly).
	_ = v.BindEnv(KeyAuthClientID, "MEMCTL_AUTH_CLIENT_ID")
	_ = v.BindEnv(KeyAuthTokenURL, "MEMCTL_AUTH_TOKEN_URL")
	_ = v.BindEnv(KeyAuthUsername, "MEMCTL_AUTH_USERNAME")
	_ = v.BindEnv(KeyAuthInsecure, "MEMCTL_AUTH_INSECURE")
	_ = v.BindEnv(KeyAuthEmail, "MEMCTL_AUTH_EMAIL")
	_ = v.BindEnv(KeyAuthAudience, "MEMCTL_AUTH_AUDIENCE")
	_ = v.BindEnv(KeyAuthOrgID, "MEMCTL_AUTH_ORG_ID")

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if errors.As(err, &notFound) {
			applyAuthSecretsFromFileOnly(v)
			return nil
		}
		return err
	}
	applyAuthSecretsFromFileOnly(v)
	return nil
}

// applyAuthSecretsFromFileOnly forces auth.password and auth.client_secret to match the config
// file only. Other keys still use Viper precedence (env can override file). MEMCTL_AUTH_PASSWORD
// and MEMCTL_AUTH_CLIENT_SECRET are ignored because explicit Set ranks above env.
func applyAuthSecretsFromFileOnly(v *viper.Viper) {
	fv := viper.New()
	fv.SetConfigType("yaml")
	path := v.ConfigFileUsed()
	if path != "" {
		fv.SetConfigFile(path)
		if err := fv.ReadInConfig(); err != nil {
			v.Set(KeyAuthPassword, "")
			v.Set(KeyAuthClientSecret, "")
			return
		}
	}
	v.Set(KeyAuthPassword, fv.GetString(KeyAuthPassword))
	v.Set(KeyAuthClientSecret, fv.GetString(KeyAuthClientSecret))
}

// AuthAudience returns the configured OAuth audience, or DefaultAuthAudience when unset or blank.
func AuthAudience() string {
	s := strings.TrimSpace(viper.GetString(KeyAuthAudience))
	if s != "" {
		return s
	}
	return DefaultAuthAudience
}
