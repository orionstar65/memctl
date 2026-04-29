# Insights Commands in memctl

**Status:** Draft
**Author:** memctl team
**Date:** 2026-04-29
**Scope:** Add a `memctl insights` command tree that exposes the full ext insights v1alpha1 API surface — collection-group CRUD plus ingest, document/chunk/topic/metadata-field reads, and topic-label updates — so users can drive Pryon Insights workflows from the CLI.

**Related docs:** [design.md](../design.md) (memctl architecture), [usage.md](../usage.md) (commands), [2026-04-17-user-defined-metadata.md](2026-04-17-user-defined-metadata.md) (prior pattern: a new top-level command tree mapped to a Pryon REST surface).

---

## 1. Overview

Pryon Insights produces structured analyses (topics, keywords, entities, summaries) over a **collection group** — a named bundle of one or more knowledge collections. The external API at `/api/insights/v1alpha1/...` is layered into five service surfaces:

1. **Collection groups** — `pryon.insights.collection_groups.v1alpha1.InsightsCollectionGroupService`. Lifecycle of the bundle itself, plus `CreateInsights` to kick off ingestion and `GetCollectionGroupFull` to retrieve results once ingestion completes.
2. **Documents (CG-scoped)** — `pryon.insights.documents.v1alpha1.InsightsDocumentService`. Lists/inspects the documents Insights produced for a collection group, with chunks attached.
3. **Chunks (CG-scoped)** — `pryon.insights.chunks.v1alpha1.InsightsChunkService`. Lists/inspects per-chunk content with entity annotations and adjacent-chunk navigation.
4. **Topics (CG-scoped)** — `pryon.insights.topics.v1alpha1.InsightsTopicService`. Topics, the topic hierarchy, and per-topic document lists. Includes the only non-CG write outside the lifecycle: `UpdateTopicLabel`.
5. **Metadata fields (CG-scoped)** — `pryon.insights.metadata_fields.v1alpha1.InsightsMetadataFieldService`. Faceted views over the collection group's documents (e.g. `Topics`, `Keywords`, contributors), with full-detail expansion that joins associated topics/keywords/documents to a value.

memctl does not currently surface any of this. This design adds a `memctl insights` command tree that mirrors the API and follows the existing memctl patterns: REST/JSON via [`internal/api/Client`](../../internal/api/client.go) (no gRPC, no `api-schema` Go module dependency), Cobra+Viper flags, `-o text|json|yaml`, exit-code discipline, non-interactive automation.

### Goals

- **Full read coverage** of the five CG-scoped services, with auto-pagination and pass-through filters where the API supports them (`filter`, `order_by`, `search`).
- **Collection-group lifecycle**: create, update (display name and/or membership, with a `FieldMask`), delete.
- **Ingestion control**: `CreateInsights` to trigger a run, `GetCollectionGroupFull` to poll the result envelope (pending vs. results).
- **Topic curation**: `UpdateTopicLabel` so analysts can rename topics from the CLI.
- Consistent with existing memctl UX: bearer auth via `MEMCTL_TOKEN`, `x-pryon-org-id` injection on multi-tenant endpoints, structured output, `mapAPIErr` for auth/exit handling.

### Non-goals

- **gRPC client** or any dependency on `bitbucket.org/pryoninc/api-schema`. memctl talks REST/JSON like every other command group.
- **Legacy / non-CG insights endpoints** — `pryon.insights.v1alpha1.Orchestration` and the top-level (non-CG) `pryon.insights.v1alpha1.Documents` service. Their proto response messages are empty, signalling that the supported surface is collection-group-scoped going forward.
- **Internal insights APIs** under `pryon/api/int/insights/...` (persistence, indexing). Those are service-to-service.
- **TUI integration** — deferred. The TUI has no insights-aware view; a follow-up spec will add browsing of collection groups and topics if needed.
- **Search across the insights corpus** — there is no generic full-text "search insights" RPC; exploration uses `filter`/`search` arguments on specific endpoints.
- **Manifest / declarative apply** mode (parallel to `memctl metadata apply`) — collection-group state is small and rarely reconciled in bulk; defer until a concrete need appears.

---

## 2. Domain Model

### Collection group

The unit of analysis. Bundles N knowledge collections under a single display name and addresses a single Insights run.

| Field | Notes |
|---|---|
| `id` | Server-assigned UUID. |
| `display_name` | Human-facing label. |
| `collection_ids` | UUIDs of knowledge collections in the group. |
| `summary`, `top_topics`, `count_info` | Returned only on `GetCollectionGroup` (detail). |

### Ingest envelope (`CreateInsightsResponse`)

`CreateInsights` and `GetCollectionGroupFull` both return the same envelope: a oneof between an `InsightsJobPending` (ingestion still running, with `job_id`, `status`, `start_time`) and an `InsightsResults` (finished payload with topics/keywords/entities/documents). memctl renders the envelope as-is; callers polling for completion read the `status`/`results` fields.

### CG-scoped resources

| Resource | Identifiers | Notes |
|---|---|---|
| Document | `collection_group_id`, `document_id` | List: paginated, supports `filter`, `order_by`. Get: detailed shape with prerendered HTML, topics, keywords. |
| Document chunk | `collection_group_id`, `document_id`, chunk id | `ListDocumentChunks` is the per-document chunk view (filterable). |
| Chunk | `collection_group_id`, `chunk_id` | List: paginated, supports `filter`. Get: includes preceding/following chunk + entities. |
| Topic | `collection_group_id`, `topic_id` | List paginated. `GetTopic` returns parent/children, contributors, related topics. `UpdateTopicLabel` renames. |
| Topic hierarchy | `collection_group_id` | Tree of `TopicHierarchyNode`s; not paginated. |
| Topic documents | `collection_group_id`, `topic_id` | Filterable list of `DocumentListItem`s. |
| Metadata field | `collection_group_id`, `metadata_field_id` | List paginated, sortable. `GetMetadataField` returns values + counts (with optional `search` filter on the value text). `GetMetadataFieldFull` is the value list with associated topics/keywords/documents joined in (paginated, filterable, sortable). |

---

## 3. API Surface Used

All HTTP routes come straight from `option (google.api.http)` annotations in `api-schema/pryon/api/ext/insights/**/*.proto`. Reachable via the existing `api.Client` (bearer auth + `x-pryon-org-id`). New REST prefix: `/api/insights/v1alpha1`.

### Collection groups

| Operation | Method | Path |
|---|---|---|
| List | `GET` | `/api/insights/v1alpha1/collection-groups` |
| Get | `GET` | `/api/insights/v1alpha1/collection-groups/{cg_id}` |
| Get full | `GET` | `/api/insights/v1alpha1/collection-groups/{cg_id}/full` |
| Create | `POST` | `/api/insights/v1alpha1/collection-groups` |
| Update | `PATCH` | `/api/insights/v1alpha1/collection-groups/{cg_id}` |
| Delete | `DELETE` | `/api/insights/v1alpha1/collection-groups/{cg_id}` |
| Trigger ingest | `POST` | `/api/insights/v1alpha1/collection-groups/{cg_id}/ingest` |

### Documents

| Operation | Method | Path |
|---|---|---|
| List | `GET` | `/api/insights/v1alpha1/collection-groups/{cg_id}/documents` (query: `filter`, `order_by`, paging) |
| Get | `GET` | `/api/insights/v1alpha1/collection-groups/{cg_id}/documents/{document_id}` |
| List document chunks | `GET` | `/api/insights/v1alpha1/collection-groups/{cg_id}/documents/{document_id}/chunks` (query: `filter`) |

### Chunks

| Operation | Method | Path |
|---|---|---|
| List | `GET` | `/api/insights/v1alpha1/collection-groups/{cg_id}/chunks` (query: `filter`, paging) |
| Get | `GET` | `/api/insights/v1alpha1/collection-groups/{cg_id}/chunks/{chunk_id}` |

### Topics

| Operation | Method | Path |
|---|---|---|
| List | `GET` | `/api/insights/v1alpha1/collection-groups/{cg_id}/topics` (paging) |
| Get | `GET` | `/api/insights/v1alpha1/collection-groups/{cg_id}/topics/{topic_id}` |
| Hierarchy | `GET` | `/api/insights/v1alpha1/collection-groups/{cg_id}/topic-hierarchy` |
| Update label | `PATCH` | `/api/insights/v1alpha1/collection-groups/{cg_id}/topics/{topic_id}` |
| List topic documents | `GET` | `/api/insights/v1alpha1/collection-groups/{cg_id}/topics/{topic_id}/documents` (query: `filter`) |

### Metadata fields

| Operation | Method | Path |
|---|---|---|
| List | `GET` | `/api/insights/v1alpha1/collection-groups/{cg_id}/metadata-fields` (query: `sort`, paging) |
| Get values | `GET` | `/api/insights/v1alpha1/collection-groups/{cg_id}/metadata-fields/{field_id}` (query: `search`) |
| Get values full | `GET` | `/api/insights/v1alpha1/collection-groups/{cg_id}/metadata-fields/{field_id}/full` (query: `sort`, `filter`, paging) |

---

## 4. Command Structure

All new commands live under a new top-level `memctl insights` tree. Existing commands are unchanged. A note on naming: there is already a `memctl metadata` group for **user-defined collection metadata**; the new `memctl insights metadata-fields` covers a different concept (insights-derived facets) and lives only under `insights` — no conflict.

```text
memctl insights
├── collection-groups
│   ├── list                                 # auto-paginates; --page-size tunes per-page
│   ├── get          <cg-id>
│   ├── get-full     <cg-id>                 # returns pending status or results envelope
│   ├── create       --display-name N --collection-ids id1,id2,...
│   ├── update       <cg-id> [--display-name N] [--collection-ids id1,id2,...]
│   ├── delete       <cg-id>
│   └── ingest       <cg-id> [--config FILE.json]   # CreateInsights
├── documents
│   ├── list         <cg-id> [--filter F] [--order-by O] [--page-size N]
│   ├── get          <cg-id> <document-id>
│   └── list-chunks  <cg-id> <document-id> [--filter F]
├── chunks
│   ├── list         <cg-id> [--filter F] [--page-size N]
│   └── get          <cg-id> <chunk-id>
├── topics
│   ├── list          <cg-id> [--page-size N]
│   ├── get           <cg-id> <topic-id>
│   ├── hierarchy     <cg-id>
│   ├── update-label  <cg-id> <topic-id> --label "New label"
│   └── list-documents <cg-id> <topic-id> [--filter F]
└── metadata-fields
    ├── list          <cg-id> [--sort asc|desc] [--page-size N]
    ├── get           <cg-id> <field-id> [--search TERM]
    └── get-full      <cg-id> <field-id> [--filter F] [--sort asc|desc] [--page-size N]
```

### Conventions

- `<cg-id>`, `<document-id>`, `<topic-id>`, `<chunk-id>`, `<field-id>` are all UUIDs. memctl does not (yet) accept friendly names for these; insights resources don't have unique human IDs, so name resolution is out of scope.
- All `list` commands auto-paginate (matching `ListAllCollections`). `--page-size` only tunes per-page count; `--page-token` is not exposed unless a future need appears.
- `--output/-o` (`text`|`json`|`yaml`) works on every command via `output.Render`.
- All commands require the global `--api-url`, `--org-id`, `--token` (or env / config equivalents).

### `collection-groups create`

| Flag | Required | Description |
|---|---|---|
| `--display-name` | yes | Human-facing label (`CreateCollectionGroupRequest.display_name`). |
| `--collection-ids` | yes | Comma-separated UUIDs; at least one. Each is a knowledge-collection UUID. |

### `collection-groups update`

`UpdateCollectionGroup` requires a `google.protobuf.FieldMask` on the request. The flag layer drives the mask: only paths whose flag is **explicitly set** are sent in `update_mask.paths`, and only those fields are populated in `data`. This avoids accidentally clearing a field by sending an empty value.

| Flag | Description | Mask path |
|---|---|---|
| `--display-name N` | Rename the group. | `data.display_name` |
| `--collection-ids id1,id2` | Replace the membership set. | `data.collection_ids` |

If neither flag is set, the command errors out with a clear message rather than sending an empty patch.

### `collection-groups ingest`

| Flag | Description |
|---|---|
| `--config FILE.json` | Optional JSON file matching `pryon.insights.v1alpha1.InsightsConfig` (parameters / clustering / research). Without the flag, sends `{}` and the server applies defaults. |

The response envelope (`InsightsJobPending` or `InsightsResults`) is rendered via `output.Render`.

### `metadata-fields list / get-full`

`--sort asc|desc` maps to the `SortDirection` enum (`ASCENDING` / `DESCENDING`). When omitted, the request uses `SORT_DIRECTION_UNSPECIFIED` and lets the server pick the default.

### Exit codes

Reuse existing memctl codes via `mapAPIErr` ([cmd/memctl/api_helpers.go](../../cmd/memctl/api_helpers.go)):

| Code | Use |
|---|---|
| `0` | Success. |
| Auth-failure code | Bearer JWT missing or rejected. |
| API-failure code | 4xx/5xx from the gateway (body surfaced via `StatusError`). |
| Generic error | Bad CLI args (handled by Cobra), file-read errors for `--config`. |

---

## 5. Implementation

### REST client (additive)

In [`internal/api/client.go`](../../internal/api/client.go):

- Add `const InsightsRESTPrefix = "/api/insights/v1alpha1"` next to the other prefix constants.
- Add `GetInsights`, `PostInsightsJSON`, `PatchInsightsJSON`, `DeleteInsights` helpers. These mirror the existing per-prefix helpers (`GetAccess` / `PostConnectorJSON` / etc.) and call the unexported `do(...)` with `InsightsRESTPrefix`.
- Extend the `x-pryon-org-id` injection block (today: `KnowledgeRESTPrefix || AccessRESTPrefix || ConnectorRESTPrefix`) to include `InsightsRESTPrefix`. Insights is multi-tenant; the org header must be present.

### REST helpers (`internal/api/insights.go`, new)

A single file holding the per-RPC helpers and pagination wrappers. Conventions:

- Each helper takes the minimum required path identifiers as Go strings, plus optional knobs as a small per-call struct or `url.Values` for query-only RPCs.
- Returns `map[string]any` / `[]map[string]any` (matches `internal/api/collections.go`); structured types are deferred until the data shape stabilises.
- `ListAllInsights*` wrappers auto-page using `next_page_token` (mirrors `ListAllCollections`). `ListAll*` is the path used by command handlers; the single-page form is exposed for tests / future callers.
- All helpers convert non-2xx into `*StatusError` so `mapAPIErr` can render them consistently.

Helpers (one per RPC, plus paginators):

```text
ListInsightsCollectionGroups, ListAllInsightsCollectionGroups
GetInsightsCollectionGroup
GetInsightsCollectionGroupFull
CreateInsightsCollectionGroup
UpdateInsightsCollectionGroup           (takes FieldMask paths + data)
DeleteInsightsCollectionGroup
TriggerInsights                         (POST /ingest, optional InsightsConfig body)

ListInsightsDocuments, ListAllInsightsDocuments        (filter, order_by)
GetInsightsDocument
ListInsightsDocumentChunks                              (filter)

ListInsightsChunks, ListAllInsightsChunks               (filter)
GetInsightsChunk

ListInsightsTopics, ListAllInsightsTopics
GetInsightsTopic
GetInsightsTopicHierarchy
UpdateInsightsTopicLabel
ListInsightsTopicDocuments                              (filter)

ListInsightsMetadataFields, ListAllInsightsMetadataFields    (sort)
GetInsightsMetadataField                                       (search)
GetInsightsMetadataFieldFull                                   (sort, filter)
GetAllInsightsMetadataFieldFull
```

### CLI handlers

One file per subgroup under `cmd/memctl/`:

| File | Subcommands |
|---|---|
| `insights.go` | Top-level `newInsightsCmd()` wiring the five subgroups. |
| `insights_collection_groups.go` | `list`, `get`, `get-full`, `create`, `update`, `delete`, `ingest`. |
| `insights_documents.go` | `list`, `get`, `list-chunks`. |
| `insights_chunks.go` | `list`, `get`. |
| `insights_topics.go` | `list`, `get`, `hierarchy`, `update-label`, `list-documents`. |
| `insights_metadata_fields.go` | `list`, `get`, `get-full`. |

Each `RunE` follows the existing pattern from `runCollectionsList`:

```go
ctx := context.Background()
client, err := api.NewClient(ctx)
if err != nil {
    return mapAPIErr(err)
}
data, err := client.SomeInsightsCall(ctx, args...)
if err != nil {
    return mapAPIErr(err)
}
return output.Render(viper.GetString("output"), data)
```

### Registration

In [`cmd/memctl/root.go`](../../cmd/memctl/root.go), add `rootCmd.AddCommand(newInsightsCmd())` next to the other top-level groups.

### Field-mask helper for `UpdateCollectionGroup`

Single helper (in `internal/api/insights.go`) that builds the request body:

```go
func buildUpdateCollectionGroupBody(displayName *string, collectionIDs *[]string) ([]byte, error)
```

The pointer-vs-nil distinction encodes "flag was set" vs "flag was omitted". Mask paths are `data.display_name` and `data.collection_ids` per the proto contract. Returns an error if both pointers are nil.

### `--config` parsing for `ingest`

The `--config` flag, when present, is read with `os.ReadFile` and verified to parse as JSON (no schema validation; the gateway is the source of truth). The bytes go into the request body as `data: <parsed>`. When absent, the body is `{}`.

### Tests

Lightweight, in `internal/api/insights_test.go`, matching the style in `internal/api/collections_test.go`:

- `buildUpdateCollectionGroupBody` — table-driven over (display_name set / collection_ids set / both / neither).
- `CreateInsights` request body shape — verifies that `--config` JSON ends up at `data` (vs. `{}` when omitted).
- A pagination stub test for `ListAllInsightsCollectionGroups` using `httptest.Server` (one fixture; verifies the `next_page_token` loop terminates).

Skip exhaustive HTTP integration tests for the read-only endpoints — they're thin shells over `Client.Get`. The real verification path is manual smoke against a dev tenant (see §6).

---

## 6. Validation

- `cd tools/memctl && go build ./... && go vet ./... && go test ./...` clean.
- Manual smoke against a dev tenant:
  - `memctl insights collection-groups list -o json`
  - `memctl insights collection-groups create --display-name "smoke" --collection-ids <id>`
  - `memctl insights collection-groups ingest <cg-id>`
  - `memctl insights collection-groups get-full <cg-id> -o json` (poll until `results` populated)
  - `memctl insights documents list <cg-id> --filter '(mime_type eq application/pdf)'`
  - `memctl insights topics hierarchy <cg-id> -o yaml`
  - `memctl insights topics update-label <cg-id> <topic-id> --label "Renamed Topic"`
  - `memctl insights metadata-fields get-full <cg-id> <field-id> --filter '...' --sort desc`
  - `memctl insights collection-groups delete <cg-id>` (cleanup)

## 7. Open Questions

- **`ingest` polling helper.** Should `ingest` block-and-poll for completion (with `--watch` and a timeout) or stay fire-and-forget? Current plan: fire-and-forget; callers compose `ingest` + `get-full` themselves. Revisit once we see real usage.
- **Friendly identifiers.** Resolving `<cg-id>` from a display name would be a nicety (mirror the `metadata` spec's collection-name resolution), but the API doesn't enforce uniqueness on `display_name`. Defer until users ask.
- **Topic curation beyond labels.** The proto only exposes `UpdateTopicLabel` today; richer curation (merging topics, hiding) would require new RPCs and is not in scope here.
