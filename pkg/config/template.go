package config

import "strings"

// DefaultTemplateYAML returns a commented YAML skeleton for ~/.config/memctl/config.yaml
// (or any path passed to --config). Keys match what memctl reads via Viper.
func DefaultTemplateYAML() string {
	return `# memctl configuration
# Use: memctl --config /path/to/this/file.yaml ...   or place at ~/.config/memctl/config.yaml
# Precedence: CLI flags > MEMCTL_* environment variables > this file > defaults
#
# Global output format for CLI commands: text (default table-style), json, yaml
` + KeyOutput + `: text

# Knowledge REST API base URL (no trailing slash). You may use top-level ` + KeyAPIURL + ` or nested api.url
` + KeyAPIURL + `: "https://your-pryon-host.example.com"

# Organization ID. You may use top-level ` + KeyOrgID + ` or nested auth.org_id
` + KeyOrgID + `: ""

# Default ingestion generation: Ge (broadest compatibility), Se, or Br
defaults:
  code_name: Ge

# URL discovery (spider / sitemap) defaults
discovery:
  spider_max_depth: 3
  max_urls: 1000
  rate_limit_rps: 2.0
  concurrency: 5
  respect_robots_txt: true

# Bearer JWT from auth10ctl (or your IdP). Same as env MEMCTL_TOKEN or --token.
` + KeyToken + `: ""

# OAuth credentials for Pryon token flows (see docs/design.md).
# Mapping from auth10cli (internal/config.Config): BaseURL -> use Knowledge API URL above;
# ClientID -> ` + KeyAuthClientID + `; Username -> ` + KeyAuthUsername + `; Password -> ` + KeyAuthPassword + `;
# OrgID -> ` + KeyOrgID + ` (top-level or auth.org_id). token_url is the OAuth2 token endpoint URL.
#
# Environment: MEMCTL_AUTH_CLIENT_ID, MEMCTL_AUTH_TOKEN_URL, MEMCTL_AUTH_USERNAME, MEMCTL_AUTH_INSECURE, MEMCTL_AUTH_EMAIL, MEMCTL_AUTH_AUDIENCE, MEMCTL_AUTH_ORG_ID
# populate these fields. Password is never read from the environment (config file or stdin only).
# Client secret is file-only as well (not loaded from MEMCTL_AUTH_CLIENT_SECRET).
auth:
  ` + strings.TrimPrefix(KeyAuthOrgID, "auth.") + `: ""
  ` + strings.TrimPrefix(KeyAuthEmail, "auth.") + `: ""
  ` + strings.TrimPrefix(KeyAuthAudience, "auth.") + `: ""
  ` + strings.TrimPrefix(KeyAuthClientID, "auth.") + `: ""
  ` + strings.TrimPrefix(KeyAuthClientSecret, "auth.") + `: ""
  ` + strings.TrimPrefix(KeyAuthTokenURL, "auth.") + `: ""
  ` + strings.TrimPrefix(KeyAuthUsername, "auth.") + `: ""
  ` + strings.TrimPrefix(KeyAuthPassword, "auth.") + `: ""
  ` + strings.TrimPrefix(KeyAuthInsecure, "auth.") + `: false
`
}
