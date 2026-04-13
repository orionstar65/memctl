# memctl usage

This guide describes how to configure **memctl**, authenticate, and use its commands. For background on collections, domains, and how the admin UI calls the same API, see [design.md](design.md) and [knowledge-collections-and-ingestion.md](knowledge-collections-and-ingestion.md).

## Prerequisites

- A reachable Pryon deployment whose Knowledge REST API you are allowed to use.
- OAuth client credentials (client ID, and for client-credentials flow, a client secret) as required by your environment.
- **Organization ID** and **API base URL** (scheme + host, no trailing slash), typically the same values you use in the admin UI or other Pryon clients.

## Configuration

memctl uses [Viper](https://github.com/spf13/viper): **CLI flags override environment variables, which override the config file.**

### Config file location

- Default: `~/.config/memctl/config.yaml`
- Override: `memctl --config /path/to/file.yaml ...`

Generate a starter file:

```bash
memctl config init ~/.config/memctl/config.yaml
```

The template includes commented keys; see `pkg/config/template.go` for the canonical skeleton. Important keys:

| Area | Keys / notes |
|------|----------------|
| API | `api_url` (top-level) or nested `api.url` — base URL for Pryon |
| Org | `org_id` (top-level) or `auth.org_id` |
| OAuth | `auth.client_id`; client secret is **not** stored in the file — use `MEMCTL_AUTH_CLIENT_SECRET` for client-credentials login |
| Defaults | `defaults.code_name` — `Ge`, `Se`, or `Br` (see [design.md](design.md#code-name-ingestion-generation)) |
| Discovery | `discovery.spider_max_depth`, `max_urls`, `rate_limit_rps`, `concurrency`, `respect_robots_txt` |
| Token override | `token` or env `MEMCTL_TOKEN` — bearer JWT for automation |

### Environment variables

Prefix: **`MEMCTL_`**. Nested keys use underscores, for example:

- `MEMCTL_API_URL`
- `MEMCTL_ORG_ID`
- `MEMCTL_AUTH_CLIENT_ID`
- `MEMCTL_AUTH_CLIENT_SECRET` (client-credentials login only)
- `MEMCTL_TOKEN` (bypasses stored token file)
- `MEMCTL_OUTPUT` — `text` (default table-style), `json`, or `yaml`

### Stored tokens

Successful `memctl auth login` writes **`~/.config/memctl/token.json`** (access token, refresh token, expiry). `memctl auth logout` removes it.

---

## Global flags

These apply to all subcommands (via the root command):

| Flag | Env | Description |
|------|-----|-------------|
| `--config` | — | Path to YAML config (default `~/.config/memctl/config.yaml`) |
| `-o`, `--output` | `MEMCTL_OUTPUT` | `text` (default), `json`, or `yaml` |
| `--api-url` | `MEMCTL_API_URL` | Pryon API base URL |
| `--org-id` | `MEMCTL_ORG_ID` | Organization ID |
| `--token` | `MEMCTL_TOKEN` | Bearer JWT (overrides file-based token) |

Run `memctl help` for the full list.

---

## Authentication

### `memctl auth login`

Sign in and save tokens to `~/.config/memctl/token.json`.

- **Default:** browser-based OAuth2 Authorization Code with PKCE.
- **Flags:**
  - `--client-credentials` — use client credentials instead of PKCE
  - `--client-id` — overrides config / `MEMCTL_AUTH_CLIENT_ID`
  - `--client-secret` — for client-credentials; can use `MEMCTL_AUTH_CLIENT_SECRET` instead

Requires **`--api-url`** (or config) and **`--org-id`** (or config), plus **client ID** (`--client-id` or `auth.client_id` / `MEMCTL_AUTH_CLIENT_ID`). Client-credentials also requires a secret.

### `memctl auth status`

Prints how the token was resolved (flag, env, or file), effective token source, expiry when applicable, and current user JSON from the Access API.

### `memctl auth logout`

Deletes the stored token file.

---

## Collections

### `memctl collections list`

Lists collections (all pages fetched server-side). Respects `-o json` / `yaml`.

### `memctl collections show COLLECTION_ID`

Shows collection detail, active domain, and content groups.

### `memctl collections create`

Creates a new knowledge collection and starts ingestion via `domains:createWithSources`.

| Flag | Description |
|------|-------------|
| `--name` | **Required.** Display name |
| `--source` / `-s` | **Required (at least one).** Source URL; repeat for multiple |
| `--description` | Optional description |
| `--code-name` | `Ge`, `Se`, or `Br` (default from `defaults.code_name` or `Ge`) |
| `--no-activate` | Do not activate after ingestion; by itself, **does not wait** for the workflow—combine with `--watch` to poll until completion without activating |
| `--watch` | Only used with `--no-activate`: poll the domain until the workflow completes, then run the ingestion summary **without** calling `domain:setActive` |
| `--export-errors PATH` | Write ingestion failure JSON to `PATH` |
| `--copy-errors` | Copy failure JSON to the clipboard |

**Default flow:** With neither `--no-activate` nor `--watch`, memctl waits for ingestion to finish, then activates the new domain if ingestion produced at least one successful document. **`--no-activate` alone** prints `knowledge_domain_id` and `collection_id` and exits without polling. If nothing succeeds when activation would run, activation is skipped and the command fails. Partial success (some items failed) can yield exit code **3**; see [design.md](design.md#exit-codes).

### `memctl collections delete COLLECTION_ID`

Deletes the collection.

---

## Sources

### `memctl sources list COLLECTION_ID`

Lists content groups and contents for the collection’s **active** domain.

### `memctl sources add COLLECTION_ID [URL ...]`

Adds sources to an existing collection using `domains:createNextVersionWithSources`.

| Flag | Description |
|------|-------------|
| `--mode` | Ingestion mode (default `INGEST_CHANGED_CONTENTS`) |
| `--code-name` | `Ge` / `Se` / `Br` |
| `--display-name` / `--source-name` | Display name when **exactly one** URL is provided (not with `--root`) |
| `--connector` | Override `service_id` for every source |
| `--root` | Treat the single URL as a root: discover child URLs before adding (requires exactly one URL) |
| `--yes` | Skip confirmation after discovery preview (automation) |
| `--no-activate` | Do not activate after ingestion |
| `--watch` | Poll domain status without activating (only meaningful with `--no-activate`; see command help) |
| `--export-errors`, `--copy-errors` | Same as collections create |

**Discovery flags** (for `--root` and `sources discover`): `--strategy` (`auto`, `sitemap`, `spider`), `--max-depth`, `--max-urls`, `--rate-limit`, `--concurrency`, `--no-robots`.

### `memctl sources discover URL`

Dry-run: previews discovered URLs for a root (web spider/sitemap or connector-backed listing). Does **not** create sources. Optional `--connector` to pass a `service_id` for connector discovery.

---

## Ingestion

### `memctl ingest status KNOWLEDGE_DOMAIN_ID`

Prints the domain JSON.

### `memctl ingest watch KNOWLEDGE_DOMAIN_ID`

Polls until the domain workflow completes. Supports `--export-errors` and `--copy-errors` after completion (via shared ingestion helpers).

---

## Activate and rollback

### `memctl activate COLLECTION_ID KNOWLEDGE_DOMAIN_ID`

Sets the active domain on the collection (`domain:setActive`). Both IDs are required.

### `memctl rollback COLLECTION_ID`

Restores the previous active domain (`domain:restoreActive`).

---

## TUI

### `memctl tui`

Launches the interactive terminal UI for browsing collections and running ingestion flows. Requires a normal terminal (not a dumb pipe).

---

## Version

### `memctl version`

Prints version, git commit, and build date (when set at link time).

---

## Exit codes

memctl maps errors to exit codes where supported (see [design.md](design.md#exit-codes) for the intended scheme). **Partial ingestion success** (some content items failed) may return **3** when activation still occurs.

---

## Further reading

- [design.md](design.md) — architecture, API tables, connector detection, authentication strategy, TUI layout.
- [requirements.md](requirements.md) — original CLI requirements.
- [knowledge-collections-and-ingestion.md](knowledge-collections-and-ingestion.md) — admin UI parity and API flow.
