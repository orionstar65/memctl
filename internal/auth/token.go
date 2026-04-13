package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/spf13/viper"
)

// APIBaseURL returns the configured Pryon base URL (no trailing slash).
func APIBaseURL() string {
	if v := viper.GetString("api_url"); v != "" {
		return stringsTrimSlash(v)
	}
	return stringsTrimSlash(viper.GetString("api.url"))
}

// OrgID returns organization id for x-pryon-org-id on Knowledge, Access, and Connector API calls.
func OrgID() string {
	if v := viper.GetString("org_id"); v != "" {
		return v
	}
	return viper.GetString("auth.org_id")
}

func stringsTrimSlash(s string) string {
	return strings.TrimRight(strings.TrimSpace(s), "/")
}

// ErrNotLoggedIn is returned when no bearer token is configured.
var ErrNotLoggedIn = errors.New("bearer token required: obtain a token with auth10ctl (or your IdP), then set MEMCTL_TOKEN, --token, or token in config")

// ResolveAccessToken returns a bearer token from --token, MEMCTL_TOKEN, or config (token key).
// Precedence follows Viper after BindPFlag: CLI flags override environment, which overrides the config file.
func ResolveAccessToken(ctx context.Context) (accessToken string, source string, err error) {
	_ = ctx
	v := strings.TrimSpace(viper.GetString("token"))
	if v != "" {
		return v, "token", nil
	}
	return "", "", ErrNotLoggedIn
}
