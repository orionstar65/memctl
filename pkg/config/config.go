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
)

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

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if errors.As(err, &notFound) {
			return nil
		}
		return err
	}
	return nil
}
