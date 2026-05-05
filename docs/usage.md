# memctl usage

This guide describes how to configure **memctl**, authenticate, and use its commands. For background on collections, domains, and how the admin UI calls the same API, see [design.md](design.md) and [knowledge-collections-and-ingestion.md](knowledge-collections-and-ingestion.md).

## Prerequisites

- A reachable Pryon deployment whose Knowledge REST API you are allowed to use.
- Authentication: run **`memctl auth login`** (browser PKCE by default, or client-credentials / password flows) to store tokens in `~/.config/memctl/token.json`, **or** supply a **bearer JWT** from **auth10ctl** or another client via `--token` / `MEMCTL_TOKEN` / config `token` (see [Authentication](#authentication)).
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
| Bearer token | `token` — explicit JWT (same as `MEMCTL_TOKEN` or `--token`; overrides cached OAuth token) |
| OAuth | `auth.*` — `org_id`, `email`, `audience`, `client_id`, `client_secret`, `token_url`, `username`, `password`, `insecure` (see `memctl auth login --help`; default audience `https://pryon/api`). Use top-level `org_id` / `--org-id` / `MEMCTL_ORG_ID` first; `auth.org_id` / `MEMCTL_AUTH_ORG_ID` applies when the top-level org is unset. |
| Defaults | `defaults.code_name` — `Ge`, `Se`, or `Br` (see [design.md](design.md#code-name-ingestion-generation)) |
| Discovery | `discovery.spider_max_depth`, `max_urls`, `rate_limit_rps`, `concurrency`, `respect_robots_txt` |

### Environment variables

Prefix: **`MEMCTL_`**. Nested keys use underscores, for example:

- `MEMCTL_API_URL`
- `MEMCTL_ORG_ID`
- `MEMCTL_TOKEN` — bearer JWT (same role as `token` in the config file or `--token` on the CLI)
- `MEMCTL_OUTPUT` — `text` (default table-style), `json`, or `yaml`
- `MEMCTL_AUTH_AUDIENCE` — OAuth audience for token requests (same as `auth.audience` / `--auth-audience`)
- `MEMCTL_AUTH_ORG_ID` — organization ID when you prefer it under `auth` (same as `auth.org_id`; used only if `MEMCTL_ORG_ID` / top-level `org_id` is unset)

---

## Global flags

These apply to all subcommands (via the root command):

| Flag | Env | Description |
|------|-----|-------------|
| `--config` | — | Path to YAML config (default `~/.config/memctl/config.yaml`) |
| `-o`, `--output` | `MEMCTL_OUTPUT` | `text` (default), `json`, or `yaml` |
| `--api-url` | `MEMCTL_API_URL` | Pryon API base URL |
| `--org-id` | `MEMCTL_ORG_ID` | Organization ID |
| `--token` | `MEMCTL_TOKEN` | Bearer JWT (optional if a valid token is cached from `memctl auth login`) |
| `--auth-audience` | `MEMCTL_AUTH_AUDIENCE` | OAuth resource audience for `memctl auth login` (default `https://pryon/api`; also `auth.audience` in config) |

Run `memctl help` for the full list.

---

## Authentication

### `memctl auth` (built-in OAuth)

- **`memctl auth login`** — default flow is **PKCE** (browser). Set `api_url` and use `--email` or `auth.email` for IdP discovery. Use `--flow client-credentials` or `--flow password` for machine or resource-owner grants; credentials map to `auth.*` in config (see `--help` on each flow). **Audience** defaults to `https://pryon/api`; override with `auth.audience`, `MEMCTL_AUTH_AUDIENCE`, global `--auth-audience`, or `memctl auth login --audience` for a single login.
- **`memctl auth status`** — shows whether you are using an explicit JWT vs the token cache; add `--user` to call `GET /api/access/v1alpha1/user/current`.
- **`memctl auth logout`** — deletes `~/.config/memctl/token.json` only (not secrets in the config file).

Cached tokens are refreshed automatically when a refresh token and `auth.token_url` (plus client fields) are present.

### Explicit JWT (auth10ctl or other)

Pass a JWT in with precedence **CLI flag → environment → config file**:

1. **`--token 'eyJ...'`**  
2. **`export MEMCTL_TOKEN='eyJ...'`**  
3. **`token:`** in `~/.config/memctl/config.yaml`

Example:

```bash
export MEMCTL_TOKEN="eyJ..."
memctl collections list
```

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

## Insights (Pryon Insights API)

Commands call **`/api/insights/v1alpha1`** with the same auth as other memctl calls (`MEMCTL_TOKEN`, `MEMCTL_ORG_ID`, `MEMCTL_API_URL`). This is **not** the knowledge or user-defined-metadata APIs.

**Not** the same as `memctl metadata`: `memctl insights metadata-fields` lists **insights-derived** facets for a **collection group**; `memctl metadata` manages **user-defined** collection metadata.

Design: [specs/2026-04-29-insights-commands.md](specs/2026-04-29-insights-commands.md).

### Collection groups

```bash
memctl insights collection-groups list
memctl insights collection-groups get <collection_group_id>
memctl insights collection-groups get-full <collection_group_id>
memctl insights collection-groups create --display-name "Q1" --collection-ids <uuid>,<uuid>
memctl insights collection-groups update <cg_id> --display-name "Q1 renamed"
memctl insights collection-groups update <cg_id> --collection-ids <uuid>,<uuid>
memctl insights collection-groups delete <cg_id>
memctl insights collection-groups ingest <cg_id>
memctl insights collection-groups ingest <cg_id> --config insights-config.json
```

List commands fetch all pages; use `--page-size` on each list subcommand to tune batch size.

### Documents, chunks, topics, metadata-fields

```bash
memctl insights documents list <cg_id> [--filter '...'] [--order-by '...']
memctl insights documents get <cg_id> <document_id>
memctl insights documents list-chunks <cg_id> <document_id> [--filter '...']

memctl insights chunks list <cg_id> [--filter '...']
memctl insights chunks get <cg_id> <chunk_id>

memctl insights topics list <cg_id>
memctl insights topics get <cg_id> <topic_id>
memctl insights topics hierarchy <cg_id>
memctl insights topics update-label <cg_id> <topic_id> --label "New label"
memctl insights topics list-documents <cg_id> <topic_id> [--filter '...']

memctl insights metadata-fields list <cg_id> [--sort ASCENDING|DESCENDING]
memctl insights metadata-fields get <cg_id> <metadata_field_id> [--search '...']
memctl insights metadata-fields get-full <cg_id> <metadata_field_id> [--filter '...'] [--sort ASCENDING|DESCENDING]
```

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

## User-defined metadata

memctl surfaces org-level metadata fields, collection subscriptions, canonical values, content tagging, declarative manifests, and sync RPCs. Full detail is in [specs/2026-04-17-user-defined-metadata.md](specs/2026-04-17-user-defined-metadata.md) (superseded by this section + [design.md](design.md) for API tables).

**Examples**

```bash
# Org field schema
memctl metadata fields list --origin user_defined
memctl metadata fields create --name department --display-name Department --type string

# Subscribe a collection and add a value
memctl metadata collection-fields add "My KB" department
memctl metadata values add "My KB" department --value "R&D"

# Tag content
memctl metadata tags set "My KB" --field department --value R&D --content-id <uuid>

# Bulk tagging file (YAML)
memctl metadata tags apply -f tags.yaml

# Declarative manifest
memctl metadata apply -f manifest.yaml --dry-run
memctl metadata export "My KB"

# Sync indexing hooks
memctl metadata sync <collection-id>
memctl metadata sync query-extraction <collection-id>
```

**Config keys (optional):** `metadata.batch_size` (default 200), `metadata.url_ambiguity_policy` (`strict` | `fallback`), `metadata.bulk_confirm_threshold` (for large manifests; reserved for apply confirmations).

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
