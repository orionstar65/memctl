package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"bitbucket.org/pryoninc/memctl/pkg/config"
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
// Precedence: top-level org_id (--org-id, MEMCTL_ORG_ID, config org_id), then auth.org_id.
func OrgID() string {
	if v := strings.TrimSpace(viper.GetString(config.KeyOrgID)); v != "" {
		return v
	}
	return strings.TrimSpace(viper.GetString(config.KeyAuthOrgID))
}

func stringsTrimSlash(s string) string {
	return strings.TrimRight(strings.TrimSpace(s), "/")
}

// ErrNotLoggedIn is returned when no usable bearer token is available.
var ErrNotLoggedIn = errors.New("not logged in: set MEMCTL_TOKEN/--token, or run memctl auth login")

// ResolveAccessToken returns a bearer token from (1) --token / MEMCTL_TOKEN / config token,
// (2) a valid cached OAuth access token, (3) refresh using the cached refresh_token when possible.
// It does not start interactive login.
func ResolveAccessToken(ctx context.Context) (accessToken string, source string, err error) {
	v := strings.TrimSpace(viper.GetString("token"))
	if v != "" {
		return v, "token", nil
	}

	path := TokenCachePath()
	cached, err := ReadCachedToken(path)
	if err != nil {
		return "", "", fmt.Errorf("token cache: %w", err)
	}
	if cached == nil {
		return "", "", ErrNotLoggedIn
	}

	if cachedAccessValid(cached) {
		return cached.AccessToken, "cache", nil
	}

	if cached.RefreshToken != "" {
		refreshed, rerr := refreshCachedToken(ctx, cached)
		if rerr != nil {
			return "", "", fmt.Errorf("%w: refresh failed: %v", ErrNotLoggedIn, rerr)
		}
		if werr := WriteCachedToken(path, refreshed); werr != nil {
			return "", "", fmt.Errorf("write token cache: %w", werr)
		}
		if refreshed.AccessToken == "" {
			return "", "", ErrNotLoggedIn
		}
		return refreshed.AccessToken, "cache", nil
	}

	return "", "", ErrNotLoggedIn
}
