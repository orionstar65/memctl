Persist OAuth tokens under `~/.config/memctl/token.json` (mode 0600) as JSON compatible with `oauth2.Token`. Extend `internal/auth/token.go` / `ResolveAccessToken` precedence: (1) explicit JWT via `--token` / `MEMCTL_TOKEN` / `token` config — unchanged; (2) valid cached access token; (3) refresh using cached `refresh_token` when access token is expired or within a small skew window; (4) otherwise return `ErrNotLoggedIn`. Do not open a browser or perform interactive login from this path — only cache + refresh.

**Where:** `internal/auth/` (new store helper + tests), callers unchanged except benefiting from new resolution.

**Depends on:** config keys from auth config bead (for org/api URL already present); OAuth package for building refresh requests if needed.

**Non-goals:** `memctl auth login` command (separate bead).
