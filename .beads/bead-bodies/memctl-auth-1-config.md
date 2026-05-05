Add Viper keys under `auth.*` for OAuth credentials: `client_id`, `client_secret`, `token_url`, `username`, `password`, `insecure`. Expose `MEMCTL_AUTH_*` environment variables for non-secret fields only (do not load password from env). Extend `pkg/config/config.go` key constants and `pkg/config/template.go` commented skeleton; document mapping from auth10cli `config.*` fields. Optionally prepare root flag bindings if needed for overrides in a later bead.

**Where:** `pkg/config/config.go`, `pkg/config/template.go`, `cmd/memctl/root.go` (if flags).

**Non-goals:** OAuth HTTP logic, token file, `memctl auth` subcommands.
