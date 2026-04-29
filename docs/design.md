# memctl Design Document

**User-facing docs:** [usage.md](usage.md) (commands and configuration) and [build.md](build.md) (compile and install). This document is the technical design and API reference.

## 1. Overview

`memctl` is a Go CLI and TUI for managing Pryon knowledge collections and content ingestion. It wraps the Knowledge REST API (`/api/knowledge/v1alpha1/...`) — the same API consumed by `pryon-admin-react` — making it accessible from the terminal for both human operators (via TUI) and automation/agents (via CLI flags + JSON output).

### Design principles

- **TUI-primary, CLI-complete:** The TUI (`rivo/tview`) is the primary human interface. Every TUI operation is also available as a non-interactive CLI command with `--output json` support.
- **Shared core:** CLI and TUI are thin presentation layers over a shared service layer. No business logic lives in the presentation tier.
- **Ecosystem alignment:** Follows patterns from `auth10cli` (Cobra/Viper, Go module conventions, Makefile build) and reuses existing auth infrastructure.
- **Agent-friendly:** Deterministic output formats, non-interactive flags for every operation, exit codes that distinguish success/partial-success/failure.

---

## 2. Domain Model

These concepts map directly to the Knowledge REST API and protobuf definitions in `api-schema/pryon/api/ext/knowledge/`.

### Knowledge Collection

Identified by `collection_id`. A collection is a named, versionable container of knowledge content. It has an **active domain** (the currently-serving version) and may have historical domains.

**Proto:** `KnowledgeCollection` in `collection/v1alpha1/collection.proto`
- `collection_id`, `active_domain_id`, `active_domain_history[]`, `team_ids[]`, `solution_id`

### Knowledge Domain

Identified by `knowledge_domain_id`. A domain is a specific **version** of a collection. Creating or updating sources produces a new domain (draft), which goes through ingestion and can then be activated.

**Proto:** `KnowledgeDomainEntity` in `domain/v1alpha1/domains.proto`
- `knowledge_domain_id`, `display_name`, `description`, `collection_id` (`kd_succession_id`), `labels`, `config`, `status`, `workflow_status`, `run_id`
- **Status enum:** `UNKNOWN`, `ACTIVE`, `SUPERSEDED`, `CONTENT_AWAIT`, `ABANDONED`, `ARCHIVED`
- **WorkflowStatus enum:** `WF_UNKNOWN`, `WF_RUNNING`, `WF_COMPLETED`, `WF_FAILED`, `WF_CANCELLED`, `WF_TERMINATED`, `WF_TIMED_OUT`, `WF_CONTINUED_AS_NEW`

### Content Group

A content group represents one source within a domain — one URL or location being ingested.

**Proto:** `ContentGroup` in `content/v1alpha1/content.proto`
- `content_group_id`, `display_name`, `source_location`, `content_statuses`, `service_id`, `knowledge_domain_id`

### Content

Individual ingested items within a content group.

**Proto:** `Content` in `content/v1alpha1/content.proto`
- **Status enum:** `UNKNOWN`, `CONFIGURED`, `UNSUPPORTED`, `INGESTING`, `INGESTED`, `INGESTION_FAILED`

### Content Group Source (input)

The source descriptor sent when creating/updating a domain.

**Proto:** `ContentGroupSource` in `domain/v1alpha1/domains.proto`
- `source_location` (required) — URL or path
- `display_name` (required) — human-readable label
- `service_id` (optional) — if omitted, server auto-assigns from org's configured services matching the URL authority
- `content_ids` (optional) — for selective re-ingestion
- `run_id` (optional)

### Code Name (Ingestion Generation)

Stored as `data.labels["code_name"]` (a `map<string, string>` label, not a dedicated field).

| Value | Generation | Backend path |
|-------|-----------|-------------|
| `Ge` | Germanium (oldest) | Delphi ingestion pipeline |
| `Se` | Selenium | Intermediate pipeline |
| `Br` | Bromine (latest) | Temporal + MinIO ingest v2 |

The server routes differently based on code_name:
- `Br` → `DomainService.CreateDomain` via Temporal workflows (`SyncKnowledgeDomain`)
- `Ge`/`Se` → Legacy gRPC `CreateDomainWithSources` path

**Default for memctl:** `Ge` (broadest compatibility). While `Br` is the latest generation, not all target deployments have Temporal + MinIO. Defaulting to `Ge` ensures the tool works out of the box against any environment. Users targeting modern deployments can set `--code-name Br` or configure `defaults.code_name: Br` in their config file.

---

## 3. API Surface

All endpoints are under `/api/knowledge/v1alpha1/`. Authentication is via `Authorization: Bearer <JWT>` header.

### Collection operations

| Operation | Method | Path |
|-----------|--------|------|
| List collections | `GET` | `/collections` |
| Get collection | `GET` | `/collections/{collection_id}` |
| Get active domain | `GET` | `/collections/{collection_id}/domain` |
| Update collection metadata | `PATCH` | `/collections/{collection_id}` |
| Delete collection | `DELETE` | `/collections/{collection_id}` |
| Activate domain | `PATCH` | `/collections/{collection_id}/domain:setActive` |
| Rollback domain | `PATCH` | `/collections/{collection_id}/domain:restoreActive` |

### User-defined metadata (Access + Knowledge)

Org-level fields are on the Access API (`/api/access/v1alpha1/...`); collection-scoped UDM is on the Knowledge API. See [specs/2026-04-17-user-defined-metadata.md](specs/2026-04-17-user-defined-metadata.md) for the full table; memctl wraps these with `internal/api/metadata_*.go`.

| Area | Prefix | Examples |
|------|--------|----------|
| Org metadata fields | Access | `POST/GET/PATCH/DELETE /metadata-fields`, `GET /system-metadata-fields` |
| Collection UDM fields | Knowledge | `.../collections/{id}/user-defined-metadata-fields` |
| Field values | Knowledge | `.../user-defined-metadata-fields/{fid}/values` |
| Content associations | Knowledge | `PATCH/GET .../user-defined-metadata-content-associations` |
| Sync | Knowledge | `POST .../user-defined-metadata-fields:syncMetadata`, `:syncMetadataQueryExtraction` |

### Insights (ext v1alpha1)

Prefix: **`/api/insights/v1alpha1`**. Bearer JWT + `x-pryon-org-id` (when configured). Implemented in `internal/api/insights.go` and `cmd/memctl/insights*.go`. Proto source: `api-schema/pryon/api/ext/insights/`.

| Resource | Examples |
|----------|----------|
| Collection groups | `GET/POST /collection-groups`, `GET/PATCH/DELETE /collection-groups/{id}`, `GET .../full`, `POST .../ingest` |
| Documents (CG-scoped) | `GET .../collection-groups/{cg}/documents`, `GET .../documents/{doc}`, `GET .../documents/{doc}/chunks` |
| Chunks | `GET .../chunks`, `GET .../chunks/{chunk_id}` |
| Topics | `GET .../topics`, `GET .../topics/{topic_id}`, `GET .../topic-hierarchy`, `PATCH .../topics/{topic_id}`, `GET .../topics/{topic_id}/documents` |
| Metadata fields | `GET .../metadata-fields`, `GET .../metadata-fields/{field}`, `GET .../metadata-fields/{field}/full` |

### Domain operations

| Operation | Method | Path |
|-----------|--------|------|
| List domains | `GET` | `/domains` |
| List active domains | `GET` | `/active-domains` |
| Get domain | `GET` | `/domains/{knowledge_domain_id}` |
| Create with sources | `POST` | `/domains:createWithSources` |
| Create next version with sources | `POST` | `/domains:createNextVersionWithSources` |
| Update sources (Br only) | `POST` | `/domains/{knowledge_domain_id}:update-sources` |
| Sync domain | `POST` | `/domains/{knowledge_domain_id}:sync` |
| Update domain | `PATCH` | `/domains/{knowledge_domain_id}` |

### Content group operations

| Operation | Method | Path |
|-----------|--------|------|
| List content groups | `GET` | `/domains/{knowledge_domain_id}/content-groups` |
| Get content group | `GET` | `/content-groups/{content_group_id}` |
| Delete content group | `DELETE` | `/domains/{knowledge_domain_id}/content-groups/{content_group_id}` |

### Content operations

| Operation | Method | Path |
|-----------|--------|------|
| List contents | `GET` | `/contents` (with `content_group_id` and paging params) |

### Access / service integration operations

| Operation | Method | Path |
|-----------|--------|------|
| List org services | `GET` | `/api/access/v1alpha1/services` |
| IdP discovery | `GET` | `/api/access/v1alpha1/idp/discover` |
| Current user | `GET` | `/api/access/v1alpha1/user/current` |

### Connector operations (for filesystem/remote discovery)

| Operation | Method | Path |
|-----------|--------|------|
| Pull contents listing | `POST` | `/api/connector/v1alpha1/connectors/{service_id}/contents:pull` |

### Key request payloads

**CreateDomainWithSourcesRequest** (new collection):
```json
{
  "data": {
    "display_name": "My Collection",
    "description": "Optional description",
    "labels": { "code_name": "Ge" },
    "sources": [
      {
        "source_location": "https://docs.example.com",
        "display_name": "Example Docs",
        "service_id": ""
      }
    ]
  }
}
```

**CreateDomainNextVersionWithSourcesRequest** (add sources to existing):
```json
{
  "data": {
    "display_name": "My Collection",
    "labels": { "code_name": "Ge" },
    "kd_succession_id": "<collection_id>",
    "sources": [
      {
        "source_location": "https://new-docs.example.com",
        "display_name": "New Docs"
      }
    ]
  },
  "ancestor_knowledge_domain_id": "<current_active_domain_id>",
  "mode": "INGEST_CHANGED_CONTENTS"
}
```

**UpdateActiveDomainRequest** (activate):
```json
{
  "collection_id": "<collection_id>",
  "knowledge_domain_id": "<new_domain_id>"
}
```

---

## 4. Connector Ecosystem

### Available connectors

Each connector is a separate microservice implementing the Universal Connector Protocol (UCP). There is no fixed enum of connector types — connectors are registered dynamically in `connector-gateway`'s database as **Services** (with a slug, URL, and protocol type).

Each organization configures **Clients** (tenant integration instances) that reference a Service. The **Client UUID** is what the API uses as `service_id`.

| Connector | URL patterns (client-side detection) | Data source |
|-----------|--------------------------------------|-------------|
| web-connector | Generic `http(s)://` URLs | Public/internal web pages |
| aws-s3-connector | `s3://`, `*.s3.amazonaws.com`, `console.aws.amazon.com` | Amazon S3 |
| azure-storage-connector | `*.blob.core.windows.net` | Azure Blob Storage |
| google-gcs-connector | `gs://`, `storage.googleapis.com`, `storage.cloud.google.com` | Google Cloud Storage |
| google-drive-connector | `drive.google.com`, `docs.google.com` | Google Drive |
| sharepoint-connector | `*.sharepoint.com`, `*.sharepoint.us` | SharePoint Online (Graph) |
| sharepoint-onprem-connector | Configured tenant URLs | SharePoint on-premises |
| confluence-connector | `*.atlassian.net` | Confluence Cloud |
| servicenow-connector | `*.service-now.com` | ServiceNow |
| salesforce-connector | `*.my.salesforce.com`, `*.lightning.force.com` | Salesforce |
| igloo-connector | Configured sources | Igloo |
| file-system-connector | `file://` | Local pod filesystem |
| paragon-proxy-connector | Paragon workflows | Paragon-hosted integrations |

Additional types detected by the admin UI but potentially handled by Paragon or other connectors:
- `BOX` (`*.box.com`)
- `ZENDESK` (`*.zendesk.com`)
- `VIMEO` (`*.vimeo.com`)
- `YOUTUBE` (`www.youtube.com`)
- `DOCUMENTUM` (URL path pattern `/documentum/{repo}`)
- `GONG` (`*.app.gong.io`)

### Connector auto-detection (two layers)

**Layer 1 — Client-side URL classification** (replicated in memctl):
The admin UI's `getServiceType()` function parses the URL hostname/path and returns a type string. memctl replicates this logic to:
1. Inform the user what connector type was detected
2. Match against the org's configured service integrations by authority (hostname)

**Layer 2 — Server-side fallback** (`go-services` `resolveCGType`):
If `service_id` is empty in the request, the server performs its own URL heuristics (same patterns as client-side) plus lookups against the Access API for configured service connects matching the URL authority.

### Service integration matching

When adding a source, the flow is:
1. Parse URL → determine `ServiceTypeDisplay` (e.g., `SHAREPOINT`, `S3`, `webpage`)
2. Extract authority (hostname) from URL
3. Query org's configured services (`OM.Organization.orgServices`)
4. Find the newest service whose `data.authority` matches the URL authority
5. Set `service_id` to that service's `data.service_id` (the Client UUID)
6. If no match and type is `webpage` → leave `service_id` empty (backend handles)

memctl needs access to the org's service list via `GET /api/access/v1alpha1/services` to replicate this matching.

### Connector authentication

Each connector has its own authentication configured per-organization. The credentials are stored in the connector-gateway and accessed via the Access API (`GET /api/access/v1alpha1/service-connects/:connectorId`). memctl does **not** need to handle connector-level auth — the backend handles that when it pulls content from connectors during ingestion. memctl only needs the org's service list for `service_id` matching.

---

## 5. Authentication

### auth10cli findings

auth10cli does **not** persist tokens to disk. After authentication (PKCE, client credentials, or password), it prints the JWT to the terminal or copies it to the clipboard. There is no shared token file.

**Key auth10cli patterns:**
- Config file: `.auth10cli.yaml` (Viper, `--file` flag to override)
- IdP discovery endpoint: `GET /api/access/v1alpha1/idp/discover` (on the Pryon base URL)
- Org header: `x-pryon-org-id` on discovery requests
- Current user: `GET /api/access/v1alpha1/user/current`
- PKCE flow: Standard OAuth2 Authorization Code with PKCE, local redirect server
- Client credentials: `oauth2.Config.Exchange` with client ID + secret + `audience: https://pryon/api`
- Module: `bitbucket.org/pryoninc/auth10cli`, Go 1.24.2
- Internal packages: All auth logic is under `internal/` (not importable by external modules)

### memctl auth strategy

Since auth10cli's auth logic is under `internal/` and tokens aren't persisted, memctl must implement its own authentication. The approach:

1. **Implement the same OAuth flows** (PKCE, client credentials) using the same IdP discovery endpoint
2. **Persist tokens to disk** at `~/.config/memctl/token.json` with access token, refresh token, and expiry
3. **Auto-refresh** when the access token is near expiry (if refresh token available)
4. **Also accept** a pre-existing JWT via `MEMCTL_TOKEN` env var or `--token` flag (for piping from auth10cli)
5. **Share config values** where possible — `base_url`, `client_id`, `org_id` can be read from auth10cli's config file as a convenience

**Token file format** (`~/.config/memctl/token.json`):
```json
{
  "access_token": "eyJ...",
  "refresh_token": "...",
  "token_type": "Bearer",
  "expiry": "2026-04-10T12:00:00Z"
}
```

**Auth commands:**
- `memctl auth login` — browser PKCE flow (default) or `--client-credentials`
- `memctl auth status` — show token expiry, user info
- `memctl auth logout` — delete stored token

---

## 6. Source Discovery

### Overview

When a user provides a "root URL" (`--root-source`), memctl expands it into individual source URLs before submission. Discovery is always a **preview step** — the user reviews discovered URLs before confirming.

### Discovery strategies by source type

| Source type | Strategy | Details |
|-------------|----------|---------|
| Generic web (`https://`) | Sitemap → Spider | Try sitemap.xml/robots.txt first; fall back to HTML crawling |
| S3 (`s3://`, AWS URLs) | ListObjects | AWS SDK with org-configured credentials |
| SharePoint | Graph API listing | Microsoft Graph drive/site listing |
| Google Drive | Drive API listing | Google Drive API file listing |
| Azure Blob | Azure SDK listing | Azure Storage SDK |
| GCS | GCS SDK listing | Google Cloud Storage SDK |
| Confluence | Atlassian API | Space/page listing |
| Local filesystem | Directory walk | `filepath.Walk` on accessible paths |

### Web discovery pipeline

```
Root URL
    │
    ├─→ Check robots.txt for sitemap references
    │
    ├─→ Try well-known sitemap paths:
    │   /sitemap.xml, /sitemap_index.xml, /sitemap/
    │
    ├─→ If sitemap found:
    │   Parse XML → extract URLs → filter by domain
    │
    ├─→ If no sitemap (or as supplement):
    │   Spider from root URL:
    │   - Follow <a href> links
    │   - Same-domain only (not configurable — hard boundary)
    │   - Respect robots.txt
    │   - Configurable: max depth (default: 3), max URLs (default: 1000)
    │   - Configurable: rate limit (default: 2 req/sec)
    │   - Configurable: concurrency (default: 5)
    │
    └─→ Deduplicate discovered URLs
         │
         ▼
    Preview: show discovered URLs to user for confirmation
```

### Discovery configuration defaults

| Setting | Default | Rationale |
|---------|---------|-----------|
| `discovery.spider_max_depth` | 3 | Covers most site structures (home → section → page) without excessive crawling |
| `discovery.max_urls` | 1000 | Prevents runaway discovery on large sites |
| `discovery.rate_limit_rps` | 2.0 | Polite crawling; avoids triggering WAFs |
| `discovery.concurrency` | 5 | Reasonable parallelism for discovery |
| `discovery.respect_robots_txt` | true | Required per user spec |
| `discovery.sitemap_first` | true | Sitemap is faster and more reliable when available |
| Domain boundary | Same domain | Not configurable per user spec |

### Filesystem / connector-based discovery

For S3, SharePoint, Google Drive, Azure Blob, GCS, Confluence, and other connector-backed sources, discovery uses the **connector UCP API**. memctl needs to:

1. Detect the source type from the URL (client-side heuristics)
2. Identify the org's configured service integration via `GET /api/access/v1alpha1/services` (match by authority)
3. Call `POST /api/connector/v1alpha1/connectors/{service_id}/contents:pull` with the root location to list available content
4. Present the listing to the user for selection/confirmation
5. Submit selected items as individual `ContentGroupSource` entries

This is required because the backend does not automatically expand root URLs during ingestion — memctl must enumerate child resources before submission.

The backend does **not** automatically expand root URLs into child resources during ingestion. memctl must perform this expansion client-side by calling the appropriate connector's UCP `contents:pull` endpoint (routed through the Pryon API at `/api/connector/v1alpha1/connectors/{service_id}/contents:pull`) to list available content at the root location. The discovered items are then submitted as individual `ContentGroupSource` entries in the create/update request. This enables the preview step where users confirm which discovered items to ingest.

---

## 7. Architecture

### Project structure

```
memctl/
├── cmd/
│   └── memctl/
│       ├── main.go              # Entry point
│       ├── root.go              # Root cobra command, viper config init
│       ├── auth.go              # auth login/status/logout
│       ├── collections.go       # collections create/list/show/delete
│       ├── sources.go           # sources add/discover/list
│       ├── ingest.go            # ingest status/watch
│       ├── activate.go          # activate / rollback
│       ├── tui.go               # tui (launches interactive mode)
│       └── version.go           # version
├── internal/
│   ├── api/                     # HTTP client for Pryon APIs
│   │   ├── client.go            # Base HTTP client (auth, retries, base URL)
│   │   ├── collections.go       # Collection endpoints
│   │   ├── domains.go           # Domain endpoints
│   │   ├── contentgroups.go     # Content group endpoints
│   │   ├── contents.go          # Content listing endpoints
│   │   ├── services.go          # Org service integration listing (access API)
│   │   └── connectors.go       # Connector UCP endpoints (contents:pull for discovery)
│   ├── auth/                    # OAuth token management
│   │   ├── token.go             # Token persistence, refresh
│   │   ├── pkce.go              # Browser PKCE flow
│   │   ├── clientcreds.go       # Client credentials flow
│   │   └── discover.go          # IdP discovery
│   ├── connector/               # Connector type detection
│   │   ├── detect.go            # URL → ServiceType classification
│   │   └── match.go             # Authority → org service matching
│   ├── discovery/               # Root URL expansion
│   │   ├── discovery.go         # Interface + dispatcher
│   │   ├── sitemap.go           # sitemap.xml parsing
│   │   ├── spider.go            # HTML link crawling
│   │   └── preview.go           # Discovery result formatting
│   ├── service/                 # Core business logic orchestration
│   │   ├── collections.go       # Collection CRUD + create-with-sources
│   │   ├── ingestion.go         # Ingestion polling + progress
│   │   └── sources.go           # Source preparation, validation, discovery
│   ├── tui/                     # tview-based TUI
│   │   ├── app.go               # Main tview application setup
│   │   ├── collections.go       # Collection list + detail panels
│   │   ├── create_wizard.go     # Collection creation wizard (Title → Sources → Ingest)
│   │   ├── add_sources.go       # Source URL entry + service integration selection
│   │   ├── discovery_view.go    # Discovery preview + confirmation
│   │   ├── ingestion.go         # Live ingestion progress
│   │   └── styles.go            # Shared TUI styles/colors
│   └── output/                  # Output formatting
│       ├── format.go            # Table/JSON/YAML output dispatcher
│       ├── table.go             # Human-readable table output
│       └── json.go              # Machine-readable JSON output
├── pkg/
│   └── config/                  # Configuration types (exported for potential reuse)
│       └── config.go
├── go.mod                       # module bitbucket.org/pryoninc/memctl
├── go.sum
├── Makefile
└── docs/
    ├── requirements.md
    ├── knowledge-collections-and-ingestion.md
    └── design.md                # This file
```

### Dependency graph

```
cmd/memctl/
    ├── internal/tui/        (TUI presentation)
    ├── internal/output/     (CLI output formatting)
    └── internal/service/    (shared business logic)
            ├── internal/api/        (HTTP client)
            ├── internal/auth/       (token management)
            ├── internal/connector/  (type detection + matching)
            └── internal/discovery/  (URL expansion)
```

### Key external dependencies

| Dependency | Purpose |
|------------|---------|
| `github.com/spf13/cobra` | CLI command framework |
| `github.com/spf13/viper` | Configuration management |
| `github.com/rivo/tview` | TUI framework |
| `golang.org/x/oauth2` | OAuth2 PKCE + client credentials |
| `bitbucket.org/pryoninc/api-schema` | Protobuf types for API requests/responses |
| `net/http` (stdlib) | HTTP client |

---

## 8. Command Structure

```
memctl
├── auth
│   ├── login             # Authenticate (browser PKCE default, --client-credentials)
│   ├── status            # Show current auth state + user info
│   └── logout            # Clear stored token
├── collections
│   ├── create            # Create a new knowledge collection with sources
│   ├── list              # List collections
│   ├── show <id>         # Show collection detail + active domain + content groups
│   └── delete <id>       # Delete a collection
├── sources
│   ├── add <collection-id> <url>...  # Add source URLs to an existing collection
│   ├── discover <url>                # Preview URL discovery results (dry run)
│   └── list <collection-id>         # List content groups/sources for a collection
├── ingest
│   ├── status <domain-id>   # Show current ingestion progress
│   └── watch <domain-id>    # Live-poll ingestion until completion
├── activate <collection-id> [domain-id]  # Activate domain (default: latest draft)
├── rollback <collection-id>              # Restore previous active domain
├── tui                                   # Launch interactive TUI
├── metadata                              # User-defined metadata (fields, values, tags, manifest, sync)
│   ├── fields …
│   ├── collection-fields …
│   ├── values …
│   ├── tags … (set, unset, list, apply -f)
│   ├── apply|diff|export                 # Declarative manifest
│   └── sync …                            # :syncMetadata and query-extraction
└── version                               # Print version + build info
```

### Global flags

| Flag | Env var | Description |
|------|---------|-------------|
| `--config` | `MEMCTL_CONFIG` | Config file path (default: `~/.config/memctl/config.yaml`) |
| `--api-url` | `MEMCTL_API_URL` | Pryon API base URL (required) |
| `--org-id` | `MEMCTL_ORG_ID` | Organization ID |
| `--token` | `MEMCTL_TOKEN` | Pre-existing JWT (bypasses stored token) |
| `--output` / `-o` | `MEMCTL_OUTPUT` | Output format: `table` (default), `json`, `yaml` |
| `--verbose` / `-v` | — | Verbose output |
| `--no-color` | `NO_COLOR` | Disable color output |

### `collections create` flags

| Flag | Short | Required | Default | Description |
|------|-------|----------|---------|-------------|
| `--name` | `-n` | yes | — | Collection display name |
| `--description` | `-d` | no | `""` | Collection description |
| `--code-name` | `-c` | no | `Ge` | Ingestion generation: `Ge`, `Se`, `Br` |
| `--source` | `-s` | no | — | Source URL (repeatable) |
| `--root-source` | `-r` | no | — | Root URL for discovery (repeatable) |
| `--source-name` | — | no | auto | Display name for source (auto-generated from URL if omitted) |
| `--connector` | — | no | auto | Override auto-detected service_id |
| `--watch` | `-w` | no | `true` | Wait and display ingestion progress |
| `--activate` | `-a` | no | `true` | Auto-activate after successful ingestion |
| `--label` | `-l` | no | — | Additional labels as key=value (repeatable) |

### `sources add` flags

| Flag | Short | Required | Default | Description |
|------|-------|----------|---------|-------------|
| `--root` | `-r` | no | `false` | Treat URL as root; discover children |
| `--connector` | — | no | auto | Override auto-detected service_id |
| `--mode` | `-m` | no | `INGEST_CHANGED_CONTENTS` | Ingestion mode |
| `--watch` | `-w` | no | `true` | Wait and display ingestion progress |
| `--activate` | `-a` | no | `true` | Auto-activate after ingestion |
| `--source-name` | — | no | auto | Display name for source |

### `sources discover` flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--max-depth` | — | `3` | Maximum spider depth |
| `--max-urls` | — | `1000` | Maximum URLs to discover |
| `--rate-limit` | — | `2.0` | Requests per second |
| `--concurrency` | — | `5` | Parallel discovery workers |
| `--strategy` | — | `auto` | Discovery strategy: `auto`, `sitemap`, `spider` |

### Exit codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | General error |
| 2 | Authentication failure |
| 3 | Partial success (some sources failed ingestion, but collection was activated) |
| 4 | Configuration error |
| 5 | API error (server-side) |

---

## 9. Configuration

### Layering (Viper, highest precedence first)

1. CLI flags
2. Environment variables (`MEMCTL_` prefix, e.g., `MEMCTL_API_URL`)
3. Config file
4. Defaults

### Config file format (`~/.config/memctl/config.yaml`)

```yaml
api:
  url: "https://pryon.example.com"    # Required. Specifies the environment.
  timeout: 30s

auth:
  method: pkce                         # pkce | client_credentials
  client_id: "memctl"
  org_id: "myorg.com"

defaults:
  code_name: Ge
  activate_after_ingest: true
  watch_ingest: true
  output_format: table                 # table | json | yaml

discovery:
  spider_max_depth: 3
  max_urls: 1000
  rate_limit_rps: 2.0
  concurrency: 5
  respect_robots_txt: true
  sitemap_first: true
```

### Environment variable mapping

`MEMCTL_API_URL`, `MEMCTL_AUTH_METHOD`, `MEMCTL_AUTH_CLIENT_ID`, `MEMCTL_AUTH_ORG_ID`, `MEMCTL_DEFAULTS_CODE_NAME`, `MEMCTL_DEFAULTS_OUTPUT_FORMAT`, etc.

---

## 10. TUI Design

### Layout

The TUI follows the admin UI's wizard pattern (Title → Sources → Ingest) for creation, and provides a dashboard for browsing and managing existing collections.

```
┌──────────────────────────────────────────────────────────┐
│ memctl │ pryon.example.com │ austin@myorg.com │ Ge       │
├──────────────────┬───────────────────────────────────────┤
│ Collections      │ My Knowledge Base                     │
│ ──────────────── │ Status: ACTIVE  Domain: kd-a1b2c3     │
│ ▸ My Knowledge   │ Code name: Br                         │
│   Sales Docs     │                                       │
│   Support KB     │ Content Groups:                       │
│                  │ ┌──────────────────────────────────┐   │
│                  │ │ ✓ docs.example.com  42 items     │   │
│                  │ │ ⟳ s3://kb-data      ██████░░ 75% │   │
│                  │ │ ✗ broken.example.com  FAILED     │   │
│                  │ └──────────────────────────────────┘   │
│                  │                                        │
│                  │ Errors: 1 source failed ingestion      │
│                  │ [E]xport errors  [C]opy errors         │
├──────────────────┴───────────────────────────────────────┤
│ [N]ew  [A]dd sources  [R]efresh  [D]elete  [Q]uit       │
└──────────────────────────────────────────────────────────┘
```

### TUI workflows

**Browse collections:** Left panel shows collection list (arrow keys to navigate). Right panel shows selected collection detail, active domain info, and content group status.

**Create collection wizard** (3-step modal, mirroring admin UI):
1. **Title:** Name (required), description (optional), code_name selection (`Ge`/`Se`/`Br` radio, default `Ge`), labels (advanced)
2. **Sources:** Add URLs one at a time. For each: URL input → auto-detect connector type → show matched service integration → optional root discovery → Add. List of added sources shown. Remove/edit support.
3. **Ingest:** Submit → live progress bars per content group → on completion, auto-activate (or prompt if errors) → done

**Add sources to existing collection:** Same as wizard step 2, but for the selected collection.

**Discovery preview:** When `--root` is selected for a URL, a sub-panel shows discovered URLs with checkboxes for selection/deselection before confirmation.

**Ingestion progress:** Real-time polling with per-content-group progress bars and status indicators. On completion: summary of successes/failures. If errors exist: option to export failures to file or copy to clipboard.

**Error detail view:** Scrollable list of failed content items with source URLs, error messages, and timestamps.

---

## 11. Error Handling and Partial Success

### Ingestion error policy

Per requirements: auto-activate unless **zero** documents ingest successfully. Report all errors in detail.

```
if total_ingested == 0:
    ERROR: "Ingestion failed completely. No documents were ingested."
    exit code 1
    do NOT activate
else if errors > 0:
    WARNING: "Ingestion completed with errors. {ingested} of {total} succeeded."
    activate domain (auto)
    display error details
    offer: export to file, copy to clipboard
    exit code 3 (partial success)
else:
    SUCCESS: "All {total} documents ingested successfully."
    activate domain (auto)
    exit code 0
```

### Error export formats

- **File:** `--export-errors <path>` writes JSON array of failed items with `source_location`, `content_group_id`, `error_message`, `status`
- **Clipboard:** Platform-native clipboard copy (same JSON format)
- **TUI:** Interactive error viewer with scroll, search, export/copy keybindings

---

## 12. Ingestion Lifecycle

### Happy path (new collection)

```
memctl collections create --name "Docs" --source "https://docs.example.com"
    │
    ├─ 1. Detect connector type from URL → "webpage"
    ├─ 2. Match against org services → service_id (or empty)
    ├─ 3. POST /domains:createWithSources
    │       { data: { display_name, labels: {code_name: "Ge"}, sources: [...] } }
    ├─ 4. Response: GetDomainResponse with new domain_id + collection_id
    ├─ 5. Poll ingestion:
    │       GET /domains/{id} (status/workflow_status)
    │       GET /domains/{id}/content-groups (per-group progress)
    │       GET /content-groups/{id} (item-level status)
    ├─ 6. On completion:
    │       If any items ingested → PATCH /collections/{id}/domain:setActive
    │       Display summary
    └─ 7. Exit
```

### Happy path (add sources to existing)

```
memctl sources add <collection-id> "https://new-docs.example.com" --root
    │
    ├─ 1. GET /collections/{id}/domain → current active domain_id
    ├─ 2. Discover URLs under root (sitemap → spider)
    ├─ 3. Preview discovered URLs → user confirms
    ├─ 4. POST /domains:createNextVersionWithSources
    │       { data: { sources: [...] }, ancestor_knowledge_domain_id, mode }
    ├─ 5. Poll ingestion (same as above)
    ├─ 6. Activate + summary
    └─ 7. Exit
```

---

## 13. Build System

### Makefile targets

| Target | Description |
|--------|-------------|
| `build` | Build for current platform |
| `build-all` | Cross-compile (darwin-arm64, linux-amd64) |
| `test` | Run tests |
| `lint` | Run golangci-lint |
| `clean` | Remove build artifacts |
| `install` | Install to `$GOPATH/bin` |

### Version injection

```makefile
VERSION := $(shell git describe --tags --always --dirty)
COMMIT  := $(shell git rev-parse --short HEAD)
DATE    := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w \
  -X bitbucket.org/pryoninc/memctl/internal/version.Version=$(VERSION) \
  -X bitbucket.org/pryoninc/memctl/internal/version.Commit=$(COMMIT) \
  -X bitbucket.org/pryoninc/memctl/internal/version.Date=$(DATE)
```

### Go module

```
module bitbucket.org/pryoninc/memctl

go 1.24
```

---

## 14. Phasing

| Phase | Scope | Success criteria |
|-------|-------|-----------------|
| **0** | Project scaffold: go.mod, Makefile, cobra root + version, viper config, CI skeleton | `memctl version` prints version; config loads from file/env/flags |
| **1** | Auth: PKCE + client credentials flows, token persistence, `memctl auth login/status/logout` | Can authenticate and store token; subsequent commands use stored token |
| **2** | Read operations: `collections list/show`, `sources list`, API client, output formatting | Can list and inspect collections from a live environment |
| **3** | Create + ingest: `collections create` with single URLs, ingestion polling, auto-activate | Can create a collection and watch it ingest end-to-end |
| **4** | Add sources: `sources add` to existing collections, next-version flow | Can add sources to existing collections |
| **5** | Source discovery: web spider, sitemap, preview flow, `sources discover` | Root URLs are expanded via sitemap/spider with preview |
| **6** | Error handling + export: partial success policy, `--export-errors`, clipboard | Errors are reported in detail; partial success activates correctly |
| **7** | TUI: full interactive interface over working CLI core | TUI replicates all CLI workflows interactively |

---

## 15. Remaining Open Questions

### Resolved by exploration

| Question | Answer |
|----------|--------|
| Connector auto-detection: client or server? | **Both.** Client-side URL heuristics + server-side fallback. memctl replicates client-side detection. |
| service_id vocabulary | **Dynamic.** Each org configures services in connector-gateway. `service_id` = Client UUID, not a fixed string. memctl matches by URL authority against org's service list. |
| code_name API field | `data.labels["code_name"]` (map entry, not dedicated field) |
| Auth reuse strategy | memctl implements own OAuth flows (auth10cli's logic is `internal/`, no token file). Accepts pre-existing JWT via env/flag. |

### Resolved in review

| Question | Resolution |
|----------|------------|
| Q13: Default code_name | `Ge` (broadest compatibility). Users opt in to `Br` via flag or config. |
| Q14: Org service listing API | `GET /api/access/v1alpha1/services`. Graceful degradation: if the endpoint fails (permissions), skip client-side service matching and let the server handle `service_id` assignment. |
| Q15: Filesystem discovery | memctl lists remote contents via connector UCP `contents:pull` for preview. Backend does not auto-expand root URLs. |
| Q16: Structured sources | Deferred. Not in scope for v1. |
