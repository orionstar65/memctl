# User-Defined Metadata in memctl

**Status:** Superseded — operational detail lives in [docs/usage.md](../usage.md) (commands) and [docs/design.md](../design.md) (API/command structure). This file remains the historical design record.
**Author:** memctl team
**Date:** 2026-04-17
**Scope:** Add CLI support for the Pryon User-Defined Metadata (UDM) APIs so users can define metadata fields, manage their allowed values, and apply them to knowledge collections and content.

**Related docs:** [design.md](../design.md) (memctl architecture), [knowledge-collections-and-ingestion.md](../knowledge-collections-and-ingestion.md).

---

## 1. Overview

Pryon's knowledge product lets admins catalog collection content with **user-defined metadata (UDM)**: named fields (e.g. `department`, `effective_date`, `confidentiality`) whose values are attached to individual content items. UDM is implemented as three concentric layers in the API:

1. **Org-level metadata field schema** — `pryon.access.org.v1alpha1` service at `/api/access/v1alpha1/metadata-fields`. Defines a `MetadataField` with `db_field_name`, `data_type` (STRING / BOOLEAN / INTEGER / DECIMAL / DATETIME / DATETIME_EPOCH), `display_field_name`, `origin` (we care about `USER_DEFINED_METADATA`), and `is_array`.
2. **Collection-level field subscription and values** — `pryon.knowledge.collection.v1alpha1.UserDefinedMetadata` service at `/api/knowledge/v1alpha1/collections/{collection_id}/user-defined-metadata-fields/...`. A collection "subscribes" to an org field; canonical values (and display names) for that field are managed per collection.
3. **Content associations** — on the same service, at `/api/knowledge/v1alpha1/collections/{collection_id}/user-defined-metadata-content-associations`. Batch-tags content items (identified by `content_id` or `content_source_location`) with one or more canonical values of a subscribed field.

Plus two collection-scoped sync operations:
- `:syncMetadata` — push collection metadata configuration to downstream search/indexing.
- `:syncMetadataQueryExtraction` — refresh the query-time extraction model that maps user queries to metadata values.

memctl does not currently surface any of this. This design adds a `memctl metadata` command tree that covers the full UDM lifecycle, plus a declarative manifest mode for repeatable, automated workflows.

### Goals

- **Full CRUD** over org-level metadata fields (admin-scoped), collection-level field subscriptions, and field values.
- **Bulk tagging** of content via batch associations, with ID-first content targeting and URL fallback.
- **Declarative manifest** (`memctl metadata apply -f manifest.yaml`) that reconciles org fields, collection subscriptions, values, and content associations in a single idempotent run.
- **Sync surface** for the two sync RPCs.
- Consistent with existing memctl UX: Cobra+Viper flags, `-o json|yaml|text`, exit-code discipline, non-interactive automation.

### Non-goals

- **TUI integration** — deferred. The TUI will continue to render collections without UDM awareness in this phase; a follow-up spec will add metadata browsing and tagging to the TUI.
- **Search/query over metadata** — memctl does not add a query surface for retrieving content by metadata. That is a separate retrieve-API concern.
- **Cross-org migration** of metadata fields.
- **Non-UDM origins** (`SYSTEM_DEFINED_DATA_SOURCE`, `USER_SELECTED_DATA_SOURCE`) — reads may surface them for listing purposes, but memctl will not write those.
- **Automatic content discovery for tagging** — memctl will tag the content the user specifies; it will not heuristically decide which content should receive which tag.

---

## 2. Domain Model

### Org-level metadata field (schema)

Defined once per org. The unit of definition.

| Field | Notes |
|---|---|
| `metadata_field_id` | Server-assigned UUID. |
| `db_field_name` | Unique per org. memctl treats this as the canonical human-facing identifier (e.g. `department`). |
| `data_type` | `STRING`, `BOOLEAN`, `INTEGER`, `DECIMAL`, `DATETIME`, `DATETIME_EPOCH`. |
| `display_field_name` | Human label for UI. |
| `origin` | memctl writes only `USER_DEFINED_METADATA`. |
| `is_array` | Whether a single content item can hold multiple values. |

### Collection-level subscription (`UserDefinedMetadataField`)

Binds an org field to a collection. Required before that field's values can be attached to the collection's content.

| Field | Notes |
|---|---|
| `user_defined_metadata_field_id` | Server-assigned UUID (collection-scoped). |
| `metadata_field_id` | References the org field. |
| `collection_id` | Parent. |
| `display_field_name` | Per-collection override of the display label. |
| `description` | Per-collection description. |

### Field value (`UserDefinedMetadataFieldValue`)

A canonical value for a collection-level field, optionally with a display-name override.

| Field | Notes |
|---|---|
| `collection_id`, `user_defined_metadata_field_id` | Parent locators. |
| `user_defined_metadata_field_value_id` | Server-assigned. |
| `value` | `google.protobuf.Value`; type validated against the org field's `data_type`. Arrays are expressed as JSON arrays when the org field has `is_array=true`. |
| `value_display_name` | Optional human label. |

### Content association (`UserDefinedMetadataContentAssociation`)

A single tagging record applied via the batch endpoint.

| Field | Notes |
|---|---|
| `user_defined_metadata_field_id` | The collection-level field. |
| `metadata_field_name` | The org `db_field_name` (duplicate-ish; proto requires it). memctl derives this from the field lookup so users don't specify both. |
| `content_filter` | Oneof `content_id` **or** `content_source_location`. memctl prefers `content_id` (see §6). |
| `metadata_field_values` | `repeated string`; canonical values. For non-array fields, exactly one; for array fields, one or more. |

### Sync

Two collection-scoped operations, fire-and-return: `SyncCollectionMetadataFields` and `SyncCollectionMetadataQueryExtraction`. Both accept only `collection_id` and return a `SyncCollectionMetadataResponse` with resource metadata.

---

## 3. API Surface Used

All endpoints already reachable through the existing `api.Client` (bearer auth + `x-pryon-org-id`).

### Access API (org-level metadata fields)

| Operation | Method | Path |
|---|---|---|
| Create org field | `POST` | `/api/access/v1alpha1/metadata-fields` |
| Get org field | `GET` | `/api/access/v1alpha1/metadata-fields/{metadata_field_id}` |
| List org fields | `GET` | `/api/access/v1alpha1/metadata-fields` (query: `origin`, `order_by`, paging) |
| List system fields | `GET` | `/api/access/v1alpha1/system-metadata-fields` (read-only) |
| Update org field | `PATCH` | `/api/access/v1alpha1/metadata-fields/{data.metadata_field_id}` |
| Delete org field | `DELETE` | `/api/access/v1alpha1/metadata-fields/{metadata_field_id}` |

### Knowledge API (collection-scoped UDM)

| Operation | Method | Path |
|---|---|---|
| Create collection field | `POST` | `/api/knowledge/v1alpha1/collections/{collection_id}/user-defined-metadata-fields` |
| Get collection field | `GET` | `/api/knowledge/v1alpha1/collections/{collection_id}/user-defined-metadata-fields/{udm_field_id}` |
| List collection fields | `GET` | `/api/knowledge/v1alpha1/collections/{collection_id}/user-defined-metadata-fields` |
| Update collection field | `PATCH` | same as Get |
| Delete collection field | `DELETE` | same as Get |
| List collections by field | `GET` | `/api/knowledge/v1alpha1/metadata-fields/{metadata_field_id}/collections` |
| Create field value | `POST` | `.../user-defined-metadata-fields/{udm_field_id}/values` |
| Get field value | `GET` | `.../values/{value_id}` |
| List field values | `GET` | `.../values` |
| Update field value | `PATCH` | `.../values/{value_id}` |
| Delete field value | `DELETE` | `.../values/{value_id}` |
| Batch update associations | `PATCH` | `/api/knowledge/v1alpha1/collections/{collection_id}/user-defined-metadata-content-associations` |
| List associations | `GET` | same as above (query: `metadata_field_name`, `metadata_field_value`, `content_filter.*`, paging) |
| Sync metadata | `POST` | `.../user-defined-metadata-fields:syncMetadata` |
| Sync query extraction | `POST` | `.../user-defined-metadata-fields:syncMetadataQueryExtraction` |

---

## 4. Command Structure

All new commands live under a new top-level `memctl metadata` tree. Existing commands are unchanged.

```
memctl metadata
├── fields                     # Org-level UDM field schema (USER_DEFINED_METADATA origin)
│   ├── list                   # --origin=user_defined (default) | user_selected | system | all
│   ├── show <name-or-id>      # Resolves name (db_field_name) or UUID
│   ├── create                 # --name, --display-name, --type, [--array]
│   ├── update <name-or-id>    # --display-name (only updatable field per proto)
│   └── delete <name-or-id>    # Refuses if any collection subscription exists unless --force
├── collection-fields          # Collection-level field subscriptions
│   ├── list <collection>      # Lists the collection's subscribed fields
│   ├── show <collection> <field>
│   ├── add <collection> <org-field-name-or-id>
│   │                          # --display-name, --description
│   ├── update <collection> <field> --display-name ... --description ...
│   └── remove <collection> <field>
├── values                     # Canonical values on a collection-level field
│   ├── list <collection> <field>
│   ├── show <collection> <field> <value-id-or-value>
│   ├── add <collection> <field> --value ... [--display-name ...]
│   │                          # --value parsed against data_type
│   ├── update <collection> <field> <value-id-or-value> --display-name ...
│   └── remove <collection> <field> <value-id-or-value>
├── tags                       # Content associations (tagging)
│   ├── set <collection>       # Apply one tag. Primary: --content-id (repeatable).
│   │                          # Alt: --content-url (resolved via ListContents lookup).
│   │                          # --field <name-or-id> --value <v> (repeatable for arrays).
│   ├── unset <collection>     # Remove values (batch endpoint with empty metadata_field_values
│   │                          # per the proto replaces/clears for that field+content).
│   ├── list <collection>      # Filter: --field, --value, --content-id, --content-url
│   └── apply <collection> -f tags.yaml   # Bulk tagging from a file (YAML/JSON/CSV)
├── apply -f manifest.yaml     # Declarative reconciliation (see §7)
├── diff -f manifest.yaml      # Dry-run: show what apply would change
├── export <collection>        # Emit a manifest describing current state
└── sync <collection>          # Fires :syncMetadata by default.
    └── query-extraction <collection>
                               # Fires :syncMetadataQueryExtraction separately.
```

### Global conventions

- `<collection>` accepts either `collection_id` (UUID) or a collection `display_name` resolved via `ListAllCollections` (same behavior as existing commands that take a collection argument should be — today none do, but this spec will make it the norm going forward).
- `<field>` accepts either `user_defined_metadata_field_id`, the org-level `metadata_field_id`, or `db_field_name`. memctl resolves in that order, erroring out with a clear message if a name is ambiguous across origins.
- `<value>` accepts either `user_defined_metadata_field_value_id` (UUID) or the canonical value string; for uniqueness, if two values tie only on display name, UUID is required.
- `--output/-o` (`text`|`json`|`yaml`) works on every command.
- All `list` commands auto-paginate (consistent with existing `ListAllCollections`, etc.).

### `metadata fields create` flags

| Flag | Required | Description |
|---|---|---|
| `--name` | yes | `db_field_name` (unique per org; e.g. `department`). |
| `--display-name` | no | Defaults to `--name`. |
| `--type` | yes | One of `string`, `boolean`, `integer`, `decimal`, `datetime`, `datetime-epoch`. |
| `--array` | no | Sets `is_array=true`. Defaults to `false`. |

Origin is always `USER_DEFINED_METADATA` for writes; memctl will not create `SYSTEM_DEFINED_DATA_SOURCE` or `USER_SELECTED_DATA_SOURCE` fields.

### `metadata values add` flags

| Flag | Required | Description |
|---|---|---|
| `--value` | yes | Parsed against the resolved field's `data_type`. For arrays, pass a JSON array string (e.g. `'["R&D","Sales"]'`) or repeat `--value` (memctl will collect). |
| `--display-name` | no | Optional friendly label. |

### `metadata tags set` flags

| Flag | Required | Description |
|---|---|---|
| `--field` | yes | Field name or ID. |
| `--value` | yes | One canonical value; repeatable when `is_array=true`. |
| `--content-id` | * | Content UUID; repeatable. Primary targeting mode. |
| `--content-url` | * | Content `source_location`; repeatable. Resolved to a `content_id` before submit when possible. |
| `--replace` | no | If the target already has values for this field, replace them (default: merge for array fields, overwrite for scalar). |

\* Exactly one of `--content-id` or `--content-url` must be provided (repeatable).

### Exit codes (reuses existing memctl codes)

| Code | Use |
|---|---|
| 0 | Success. |
| 1 | General error. |
| 2 | Auth failure. |
| 3 | Partial success — some items in a batch failed (tag batches, manifest apply). |
| 4 | Configuration / validation error (bad manifest, type mismatch, unknown field). |
| 5 | Server-side API error. |

---

## 5. Content Identification (ID-First with URL Fallback)

The proto `ContentFilter` is a oneof of `content_id` and `content_source_location`. The design choice is **content_id is primary**, URL resolution happens client-side by default, and falls through to the server's URL path only when ID resolution fails.

### Resolution flow for `--content-url`

```
1. Caller supplies --content-url U (zero or more).
2. memctl resolves each U to a content_id by:
   a. Determine the domain_id for the collection (GET /collections/{id}/domain).
   b. List content groups for that domain; for each group:
      - Call ListAllContents(content_group_id).
      - Match items whose source_location equals U (exact), normalizing trailing
        slashes and percent-encoding.
   c. If exactly one match → use that content_id.
   d. If zero matches → fall back to submitting content_source_location as the
      ContentFilter; warn that server-side matching will be used.
   e. If multiple matches → error (ambiguous). User must pick by --content-id.
3. Submit the batch request with resolved filters.
```

Rationale: `content_id` is stable across ingestion re-runs and unambiguous; `content_source_location` is convenient for humans but can legitimately collide (same URL ingested from two sources, or normalization differences). The ID-first path gives the best idempotency for automation; the URL fallback keeps the ergonomic path working.

### Output

On success, `tags set` and `tags apply` print a summary grouped by field, including the resolved `content_id` for each row. In JSON mode the resolved IDs are included in the response object.

---

## 6. Bulk Input Formats

### `metadata tags apply -f tags.yaml` — dedicated tagging file

Minimal, focused schema for just content associations.

```yaml
collection: My Knowledge Base     # name or UUID
entries:
  - field: department             # org db_field_name or UUID
    values: ["R&D", "Sales"]      # array field → multiple values
    content:
      ids:                        # preferred
        - 01HV1...-content-uuid
      urls:                       # resolved via §5
        - https://docs.example.com/policy.html
  - field: effective_date
    values: ["2026-01-15"]        # DATETIME string; parsed client-side before send
    content:
      ids: [01HV2...]
```

JSON form is accepted via the same flag (file extension or `--format json`). CSV is accepted for the common case of scalar tagging (see below).

### CSV form (scalar fields only)

```csv
field,value,content_id,content_url
department,R&D,01HV1...,
department,,https://docs.example.com/policy.html,Sales
```

An empty `content_id` means URL is used; an empty `content_url` means the ID column is used. Exactly one per row.

### `metadata apply -f manifest.yaml` — full declarative manifest

A reconciliation manifest that covers the entire surface. Intended for repeatable, idempotent workflows (CI, GitOps-adjacent use).

```yaml
apiVersion: memctl/v1
kind: MetadataManifest

org:
  fields:
    - name: department            # db_field_name
      displayName: "Department"
      type: string
      array: true
    - name: effective_date
      displayName: "Effective Date"
      type: datetime

collections:
  - name: "My Knowledge Base"     # or id: <uuid>
    fields:
      - ref: department           # refs org.fields[].name
        displayName: "Owning Department"   # per-collection override
        description: "Business unit that owns this document"
        values:
          - "R&D"
          - value: "Sales"
            displayName: "Sales & Support"
          - "Legal"
      - ref: effective_date
        # no values list → any datetime allowed at association time
    tags:
      - field: department
        values: ["R&D"]
        content:
          ids: [01HV1...]
      - field: effective_date
        values: ["2026-01-15"]
        content:
          urls:
            - https://docs.example.com/policy.html

sync:
  - collection: "My Knowledge Base"
    metadata: true                # runs :syncMetadata after reconciliation
    queryExtraction: false
```

### Reconciliation semantics

`metadata apply` is **idempotent** and **additive by default**:

- Org fields: created if absent; updated if `displayName` differs. **Never deleted.**
- Collection fields: subscribed if absent; updated if display/description differ. **Never unsubscribed** unless `--prune` is passed.
- Values: created if absent; display names updated if differ; **never deleted** unless `--prune` is passed.
- Tags: applied; **existing tags not removed** unless `--prune` or `--replace-tags` is passed.
- Sync: fired once at end of run for each collection that requested it.

`--prune` enables deletions for anything present in the live environment but absent from the manifest. `--dry-run` (and the separate `metadata diff` command) prints a plan without applying changes. Exit code 4 on validation errors (type mismatch, missing org field referenced by a collection, etc.); exit code 3 on partial success.

---

## 7. Architecture

### New internal packages

```
internal/
├── api/
│   ├── metadata_org.go        # Access API: org-level metadata fields CRUD
│   ├── metadata_fields.go     # Knowledge API: collection-level field CRUD
│   ├── metadata_values.go     # Knowledge API: field values CRUD
│   ├── metadata_tags.go       # Knowledge API: batch associations + list + sync
│   └── metadata_lookup.go     # Name→ID resolution helpers (field by db_field_name,
│                              # value by canonical string, content by URL)
├── metadata/
│   ├── resolver.go            # Shared resolver: collection/field/value/content
│   ├── types.go               # Typed structs mirroring the proto (lightweight, JSON-tagged)
│   ├── validate.go            # Data-type validation for values (string/bool/int/decimal/datetime)
│   ├── manifest.go            # Parse/validate MetadataManifest YAML/JSON
│   ├── plan.go                # Build a reconciliation plan (diff live vs manifest)
│   ├── apply.go               # Execute a plan; emit per-step results for exit-code logic
│   └── export.go              # Export: live → manifest YAML
└── output/
    └── metadata_render.go     # Text rendering for the new commands
```

### New `cmd/memctl` files

```
cmd/memctl/
├── metadata.go                # newMetadataCmd(): registers the subtree
├── metadata_fields.go         # org fields subcommands
├── metadata_collection_fields.go
├── metadata_values.go
├── metadata_tags.go           # includes `tags apply -f`
├── metadata_manifest.go       # `apply`, `diff`, `export`
└── metadata_sync.go           # `sync`, `sync query-extraction`
```

`root.go` gains a single line: `rootCmd.AddCommand(newMetadataCmd())`.

### Existing packages touched

- `internal/api/client.go` — no new methods; add a helper `PatchAccessJSON` and (if missing) `PostAccessJSON`/`DeleteAccess` for the Access-prefix writes. Today only `GetAccess` exists.
- `internal/api/page.go` — reused for the new list endpoints.
- `pkg/config/config.go` — optional keys under `metadata:` (see §8).

### Dependency graph (delta only)

```
cmd/memctl/metadata_*
    └── internal/metadata/*
            ├── internal/api/metadata_*
            │       └── internal/api/client.go  (existing)
            └── internal/output/metadata_render.go
```

No circular dependencies; `internal/metadata` depends only on `internal/api` and stdlib/Viper.

---

## 8. Configuration

New optional keys (all have sensible defaults):

```yaml
metadata:
  # Safety rail for `metadata apply`. If a manifest would create more than this
  # many content associations in a single run, require --confirm or --yes.
  bulk_confirm_threshold: 500

  # Timeout for the batch associations request (can be large for many items).
  batch_timeout: 120s

  # Default for `metadata apply`: additive-only unless --prune is explicitly passed.
  # Setting this to true makes prune the default (not recommended).
  prune_default: false

  # Whether to treat URL→ID ambiguity (§5) as a hard error or allow server-side URL submission.
  url_ambiguity_policy: error    # error | fallback
```

Env var mapping follows the existing convention: `MEMCTL_METADATA_BULK_CONFIRM_THRESHOLD`, etc.

---

## 9. Validation Rules

Before any write, memctl validates:

1. **Data-type match** — `value` string parses against the org field's `data_type`:
   - `STRING` — any non-empty string.
   - `BOOLEAN` — `true|false|1|0|yes|no` (case-insensitive).
   - `INTEGER` — `strconv.ParseInt` base 10.
   - `DECIMAL` — `strconv.ParseFloat` bitSize 64.
   - `DATETIME` — RFC3339.
   - `DATETIME_EPOCH` — integer seconds or milliseconds; mode picked by magnitude.
2. **Array arity** — non-array fields accept exactly one value; array fields accept ≥1.
3. **Subscription before tagging** — tagging a content item with a field requires the collection to be subscribed to that field.
4. **Content target uniqueness** — `--content-url` that matches multiple items is a validation error (exit 4).
5. **Manifest referential integrity** — every `collection.fields[].ref` matches an entry in `org.fields[].name` either in the manifest or in the live environment; every `tags[].field` matches a subscribed field.

Validation runs entirely client-side before the first write; a failed validation causes zero API calls and returns exit code 4.

---

## 10. Error Handling and Partial Success

### Batch associations

`BatchUpdateUserDefinedMetadataContentAssociationsResponse.errors` is a `repeated BatchItemError` with per-index error status. memctl maps this to:

- **All succeeded** → exit 0, table/JSON summary.
- **Some failed** → exit 3, one row per failure with `index`, `field`, `value(s)`, `content_id`/`url`, and the server-reported `status.message`; successful rows rendered compactly.
- **Request-level failure** (auth, 5xx, validation rejection) → exit 5 (or 1 for generic), no partial state assumed.

The render mode mirrors the existing ingestion-error surface (`--export-errors <path>`, clipboard copy).

### `metadata apply`

Runs the plan as an ordered sequence; each step's success/failure is recorded. Final exit code: 0 if all steps succeeded, 3 if any step partial/failed but the manifest was otherwise consistent, 4 for validation errors, 5 for fatal API errors. A JSON report is available via `--report <path>`.

---

## 11. Phasing

Phases are deliberately small so each can close a handful of beads with its own acceptance criteria.

| Phase | Scope | Done when |
|---|---|---|
| **M0** | API client: `internal/api/metadata_*.go` wrappers for all ten endpoint families. `PostAccessJSON`/`PatchAccessJSON`/`DeleteAccess` helpers in `client.go`. Unit tests with httptest server. | All RPCs have a typed Go method returning raw map or a typed DTO; list methods auto-paginate; errors use existing `StatusError`. |
| **M1** | `metadata fields` (org-level) CRUD. Name→ID resolver for org fields. | `memctl metadata fields create --name department --type string` round-trips and `fields list` shows it. |
| **M2** | `metadata collection-fields` add/list/show/update/remove, resolving org field by name or ID. | Can subscribe a collection to an existing org field and unsubscribe it. |
| **M3** | `metadata values` CRUD, including data-type validation (§9). | Values accepted only when typed correctly; display-name updates work. |
| **M4** | `metadata tags set/unset/list` with ID-first + URL resolution (§5), using the batch endpoint. Partial-success exit semantics. | Tagging by `content-id` works; tagging by `content-url` resolves and falls back on miss; list-with-filters works. |
| **M5** | Bulk input: `metadata tags apply -f` (YAML, JSON, CSV). | The three formats are accepted; per-row error reporting is usable. |
| **M6** | Manifest `apply`/`diff`/`export`, additive + `--prune`, `--dry-run`, `--report`. | Apply is idempotent on a steady-state manifest; diff shows zero changes; prune deletes only what the manifest omits. |
| **M7** | `metadata sync` and `metadata sync query-extraction`. Used automatically by `apply` when the manifest requests it. | Sync commands succeed; manifest-driven sync fires once per collection per run. |
| **M8** | Docs: update `docs/usage.md` and `docs/design.md` with the new surface; deprecate this spec (mark Superseded) once merged. | README links to new usage sections; `memctl help metadata` discoverable. |

---

## 12. Risks and Open Questions

### Risks

1. **`UpdateMetadataField` update mask** — the proto says "Only `data.display_field_name` is updatable. Other fields will be ignored." memctl's `fields update` must refuse other changes at CLI validation rather than silently dropping them.
2. **Value update mask** — the proto comment references fields (`canonical_value`, `canonical_value_display_name`, `synonyms`) that are not in the current `UserDefinedMetadataFieldValue` message. This is an upstream inconsistency; memctl should support updating only `value_display_name` until the schema stabilizes, and flag this in an `open_question` bead.
3. **`metadata_field_name` redundancy** in `UserDefinedMetadataContentAssociation` — the proto requires both the field ID and the `metadata_field_name` (org `db_field_name`). memctl will always derive and populate both; users only supply one.
4. **URL normalization drift** — if the backend stores URLs with canonicalization memctl doesn't mirror, client-side URL→ID resolution will miss. Mitigation: start with exact-match + trailing-slash tolerance; add canonicalization (percent-encoding, fragment stripping) as bugs surface.
5. **Tag batch size limits** — the proto does not advertise a batch ceiling. memctl will chunk `tags apply` into batches of `metadata.batch_size` (default 200) to stay conservative until we measure.
6. **`delete` in manifest apply** — `--prune` deletes values and subscriptions that the manifest doesn't mention. Because field values can be referenced by live content associations, pruning a value might be refused by the server. memctl must report such failures clearly and allow `--prune-force` (deletes associations first). Deferred to M6.

### Open questions

1. **Should `metadata fields delete` cascade?** The proto has no cascade option. Today we'd refuse deletion if any subscription exists (client-side check), but that's N+1 calls over collections. We could call `ListCollectionsByMetadataField` first. **Recommendation:** yes, use `ListCollectionsByMetadataField` as a pre-flight check; surface the offending collections in the error; add `--force` to call the API anyway and let the server reject or cascade per its own rules.
2. **Is `SyncCollectionMetadataQueryExtraction` expected to be called after every tag change, or only after schema changes?** Impacts whether `tags set` should auto-sync. **Recommendation:** do not auto-sync; expose `tags set --sync` as opt-in and rely on `apply`'s manifest-level `sync:` section for workflows.
3. **Should `metadata export` include tags for very large collections?** Listing associations for a collection with millions of content items is expensive. **Recommendation:** `export` includes the schema (org + collection fields + values) by default; tags require `--include-tags`, and even then are paginated with a `--max-tags` guard.
4. **Do we need a `whoami`-style assertion that the caller has the required role** (org admin for org-field writes)? Would fail-fast on 403 with a clearer message. Deferred to M1 cleanup if the API's error messages are already clear enough.

---

**End of spec.**
