package config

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
`
}
