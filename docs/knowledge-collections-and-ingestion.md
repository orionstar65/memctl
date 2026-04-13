# Knowledge collections and ingestion (admin UI)

**Related:** [memctl usage](usage.md) and [technical design](design.md) describe the CLI that calls the same API.

This document describes how **`pryon-admin-react`** interacts with the Knowledge REST API when listing collections, creating or updating content sources, watching ingestion, and activating a new domain version.

Primary client: `src/lib/pryon-client/PryonClient.tsx`. Core object-model entry points: `src/lib/object-model/collections/collections.ts`, `knowledge_domain.ts`, `knowledge_domain_ingestion_watcher.ts`.

## Mental model

- A **knowledge collection** is identified by **`kd_succession_id`** on the domain entity; the UI treats this as **`collectionId`**.
- The **active “version”** of a collection is a **knowledge domain** (`knowledge_domain_id`).
- Changes that alter sources/contents typically create a **new knowledge domain** (draft), run ingestion, then **activate** that domain on the collection.

---

## 1. Loading collections (session / navigation)

On `Collections.init()` the object model:

| Step | Method | Path | Notes |
|------|--------|------|--------|
| 1 | `GET` | `/api/knowledge/v1alpha1/active-domains` | Paginated; builds `activeDomainsByCollectionId` (`listActiveDomains`). |
| 2 | `GET` | `/api/knowledge/v1alpha1/collections` | Paginated; org admin / content admin only; merges collection metadata (`listCollections`). |
| 3 | `GET` | `/api/knowledge/v1alpha1/default-domains` | Fills default collections for some non-admin cases (`listDefaultActiveDomains`). |

Additional reads when drilling into a collection:

| Method | Path | Client helper (approx.) |
|--------|------|-------------------------|
| `GET` | `/api/knowledge/v1alpha1/collections/{collection_id}` | `getCollection` |
| `GET` | `/api/knowledge/v1alpha1/collections/{collection_id}/domain` | `getCollectionActiveDomain` |
| `GET` | `/api/knowledge/v1alpha1/domains/{knowledge_domain_id}` | `getKnowledgeDomain` |

---

## 2. Creating a collection and first ingest

The REST endpoint for creating a domain **with** sources (establishing succession / collection and starting ingestion) is:

| Method | Path |
|--------|------|
| `POST` | `/api/knowledge/v1alpha1/domains:createWithSources` |

The admin client wraps this as **`PryonClient.createKnowledgeDomainWithSources`**.

**Note:** In some repository checkouts, TypeScript **call sites** for `createKnowledgeDomainWithSources` may not appear outside `PryonClient.tsx` (e.g. if the “new collection” wizard lives in a module not present locally). If you need the exact UI entry point, search the admin repo for `createKnowledgeDomainWithSources` or `domains:createWithSources`.

---

## 3. Updating content on an existing collection (next version with sources)

Used when adding or changing sources on a collection that already exists. Implemented in **`CollectionContentContainer`** (`updateCollectionContent`).

| Method | Path |
|--------|------|
| `POST` | `/api/knowledge/v1alpha1/domains:createNextVersionWithSources` |

Typical request shape (conceptual):

- **`data.sources`**: content-group source descriptors (URLs, optional `service_id`, display names, etc.).
- **`data.kd_succession_id`**: current **collection id**.
- **`ancestor_knowledge_domain_id`**: current **active** knowledge domain id.
- **`mode`**: often **`INGEST_CHANGED_CONTENTS`** (partial re-ingest; UI comment notes full re-ingest may not be exposed).

On success, the UI calls **`OM.Collections.watchKnowledgeDomainIngestion(newKnowledgeDomainId)`** to poll until ingestion completes.

**Backend note:** The Go knowledge service may also expose **`POST /api/knowledge/v1alpha1/domains/{knowledge_domain_id}:update-sources`** for newer workflows. The React flow above targets the **`domains:createNextVersionWithSources`** contract (legacy path constants in `go-services/pkg/knowledge/legacy/basics.go`).

---

## 4. While ingestion runs (progress / status)

`KnowledgeDomainIngestionWatcher` drives polling:

| Method | Path | Purpose |
|--------|------|---------|
| `GET` | `/api/knowledge/v1alpha1/domains/{knowledge_domain_id}` | Domain status (e.g. leave `CONTENT_AWAIT`, terminal states). |
| `GET` | `/api/knowledge/v1alpha1/domains/{knowledge_domain_id}/content-groups` | List content groups for aggregation (`listContentGroups`). |
| `GET` | `/api/knowledge/v1alpha1/content-groups/{content_group_id}` | Per-group `content_statuses` for progress UI (`getContentGroup`). |

When the watcher finishes, it uses continued **`getKnowledgeDomain`** calls (`getKDUntilReady`) until the domain is ready.

---

## 5. Publishing the draft (activate new domain)

After a successful draft ingest, admins point the collection at the new domain:

| Method | Path | Body (conceptual) |
|--------|------|-------------------|
| `PATCH` | `/api/knowledge/v1alpha1/collections/{collection_id}/domain:setActive` | `UpdateActiveDomainRequest`: `collection_id`, `knowledge_domain_id` |

**Rollback** (revert active domain):

| Method | Path |
|--------|------|
| `PATCH` | `/api/knowledge/v1alpha1/collections/{collection_id}/domain:restoreActive` |

---

## 6. Browsing ingested contents

When the contents experience loads data for a domain:

| Step | Method | Path | Notes |
|------|--------|------|--------|
| 1 | `GET` | `/api/knowledge/v1alpha1/domains/{knowledge_domain_id}/content-groups` | `listKnowledgeContentGroups` |
| 2 | `GET` | `/api/knowledge/v1alpha1/content-groups/{content_group_id}` | Enrich each group (`getContentGroup`) |
| 3 | `GET` | `/api/knowledge/v1alpha1/contents` | Query params (e.g. `content_group_id`, paging); `listKnowledgeContents` |

---

## 7. Other related endpoints

| Method | Path | Typical use |
|--------|------|-------------|
| `POST` | `/api/knowledge/v1alpha1/domains/{knowledge_domain_id}:sync` | Sync / refresh from sources (`syncDomain`); older flow vs. ingest v2. |
| `PATCH` | `/api/knowledge/v1alpha1/domains/{knowledge_domain_id}` | e.g. retry path (`updateKnowledgeDomain` / `retryIngestion`). |
| `DELETE` | `/api/knowledge/v1alpha1/domains/{knowledge_domain_id}/content-groups/{content_group_id}` | Remove a content group (ingest v2 style deletes). |
| `PATCH` | `/api/knowledge/v1alpha1/collections/{collection_id}` | Update collection metadata (`updateCollection`). |
| `DELETE` | `/api/knowledge/v1alpha1/collections/{collection_id}` | Delete collection (`deleteCollection`). |

---

## Quick reference: happy-path summary

1. **List:** `GET active-domains` (+ `GET collections` for admins; sometimes `GET default-domains`).
2. **New collection + sources:** `POST domains:createWithSources` (via `createKnowledgeDomainWithSources` when the UI calls it).
3. **Existing collection, new/updated sources:** `POST domains:createNextVersionWithSources` → watch ingestion → `PATCH collections/{id}/domain:setActive`.
4. **Inspect contents:** `GET domains/{id}/content-groups` → `GET content-groups/{id}` → `GET contents` with filters.

---

## Related code (pryon-admin-react)

- `src/lib/pryon-client/PryonClient.tsx` — HTTP mapping for paths above.
- `src/lib/object-model/collections/collections.ts` — `init`, `getActiveDomainsInfo`, `getCollectionsInfo`, `syncDomain`, `rollback`, `retryIngestion`, etc.
- `src/views/Collections/CollectionItem/Tabs/CollectionContents/CollectionContentContainer.tsx` — `updateCollectionContent`, `updateCollectionActiveDomain`, rollback.
- `src/lib/object-model/collections/knowledge_domain_ingestion_watcher.ts` — ingestion polling.
- `src/lib/object-model/collections/knowledge_domain.ts` — `listDomainContentGroups`, `deleteContentGroup`, etc.

---

## Related backend (monovirt)

- `go-services/pkg/knowledge/rest/v1alpha1/knowledge_domain_handler.go` — registers `domains:createWithSources`, `domains/{id}:sync`, `domains/{id}:update-sources`, content-group routes.
- `go-services/pkg/knowledge/legacy/basics.go` — legacy path constants including `domains:createNextVersionWithSources`.

Protocol definitions: `api-schema/pryon/api/ext/knowledge/domain/v1alpha1/domains.proto` (and related collection/content protos).
