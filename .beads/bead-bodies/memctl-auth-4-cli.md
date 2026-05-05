Add Cobra command `memctl auth` with `login`, `status`, and `logout`. `login` supports browser PKCE (default), client credentials, and username/password flows (match auth10cli capabilities), reading credentials from config (`auth.*`) and flag overrides. Write successful tokens via the token cache from the cache bead. `status` shows whether auth is from explicit JWT vs cache, token expiry when known, and optionally `GET /api/access/v1alpha1/user/current`. `logout` deletes the token cache file only (not config secrets). Support `--insecure` / `auth.insecure` for TLS parity with auth10cli.

**Where:** `cmd/memctl/` (new files + `root.go`).

**Non-goals:** Publishing a shared `pkg` in auth10cli module.
