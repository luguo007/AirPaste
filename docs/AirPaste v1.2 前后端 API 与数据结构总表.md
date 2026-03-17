# AirPaste v1.2 前后端 API 与数据结构总表

**Project:** AirPaste  
**Version:** v1.2 API/Data Spec  
**Document Type:** AI IDE Direct Feed Spec  
**Audience:** Codex / Claude Code / GPT-based engineering agents / human reviewers  
**Priority:** Low ambiguity > Stable schema > Backward compatibility > Reviewability

---

## Purpose

Provide the single source of truth for:
- API contracts
- DTO schema
- frontend types
- data model evolution

This document must be used by:
- AI coding agents
- code reviewers
- frontend developers
- backend developers

---

## 1. API Overview

| Property | Value |
|----------|-------|
| Base URL | `/api` |
| Transport | HTTP JSON |
| Authentication | none (LAN tool) |
| Error format | `{ "error": "string" }` |

---

## 2. Error Model

All endpoints must return errors using:
- HTTP status >= 400
- Body format:

```json
{
  "error": "message"
}
```

### Examples

```json
{ "error": "item not found" }
```

```json
{ "error": "invalid upload session" }
```

### Error Semantics

| HTTP Status | Meaning | Frontend Handling |
|-------------|---------|-------------------|
| 400 | Bad request / invalid params | Show error field |
| 404 | Resource not found | Refresh list |
| 409 | Conflict (e.g. duplicate chunk) | Ignore, continue |
| 429 | Quota exceeded | Show "please retry later" |
| 500 | Internal server error | Show "service error" |

**Rules:**
- Parameter validation failures MUST be 4xx
- Internal exceptions MUST be 5xx
- Do NOT return 500 for clearly identifiable input errors

---

## 3. Core Item DTO

ItemDTO represents a stored clipboard item.

```json
{
  "id": "string",
  "type": "text | image | file",
  "title": "string",
  "size": number,
  "storage": "memory | disk",
  "created_at": number,
  "expires_at": number,
  "last_access_at": number,

  "is_pinned": boolean,

  "extension": "string | null",

  "batch_id": "string | null",
  "batch_display_name": "string | null",
  "relative_path": "string | null",

  "preview_supported": boolean
}
```

### Field Table

| Field | Type | Required | Default | Notes |
|-------|------|----------|---------|-------|
| id | string | yes | — | Unique ID |
| type | string | yes | — | text / image / file |
| title | string | yes | "" | Display name |
| size | integer | yes | 0 | File size in bytes |
| storage | string | yes | — | memory / disk |
| created_at | number | yes | — | Unix timestamp; semantics MUST NOT change |
| expires_at | number | yes | — | Unix timestamp; TTL source of truth |
| last_access_at | number | yes | — | Unix timestamp |
| is_pinned | boolean | yes | false | Cleanup exemption flag |
| extension | string | no | null | File extension for icon / preview routing |
| batch_id | string | no | null | Folder upload batch ID |
| batch_display_name | string | no | null | Folder display name |
| relative_path | string | no | null | Relative path within batch |
| preview_supported | boolean | yes | false | Whether lightweight preview is supported |

### Required Invariants

- `created_at` MUST NOT be modified by TTL adjustment
- `expires_at` MUST always be interpretable
- `is_pinned=true` items MUST be skipped by cleanup
- `batch_id=null` means normal (non-batch) item
- `preview_supported` is derived at response assembly time, NOT persisted

---

## 4. Batch Summary Model

Used for folder batch display. This is an aggregation view, NOT a separate persistence truth source.

```json
{
  "batch_id": "string",
  "display_name": "string",
  "file_count": number,
  "total_size_bytes": number,
  "created_at": number,
  "expires_at": number,
  "is_pinned": boolean,
  "truncated": boolean,
  "entries": [
    {
      "item_id": "string",
      "name": "string",
      "relative_path": "string",
      "size": number,
      "extension": "string"
    }
  ]
}
```

**`is_pinned` aggregation rule:**  
`batch.is_pinned = true` only when ALL child items have `is_pinned=true`

---

## 5. System Status Model

```json
{
  "memory_usage_mb": number,
  "memory_limit_mb": number,
  "disk_usage_bytes": number,
  "disk_limit_bytes": number,
  "items_count": number,
  "text_items_count": number,
  "file_items_count": number,
  "pinned_items_count": number,
  "batch_items_count": number,
  "default_ttl_hours": number,
  "cleanup_interval_minutes": number,
  "upload_chunk_size_mb": number,
  "upload_session_ttl_minutes": number,
  "max_parallel_uploads": number,
  "large_file_threshold_mb": number,
  "server_started_at": number,
  "now": number
}
```

---

## 6. Preview Response Model

Preview MUST use a unified envelope. Preview failure MUST NOT affect download/delete.

```json
{
  "type": "text | image | archive_listing | unsupported",
  "supported": boolean,
  "content": "string (text only)",
  "image_url": "string (image only)",
  "entries": ["string"] ,
  "truncated": boolean,
  "reason": "string (unsupported only)"
}
```

### Preview Support Matrix

| Extension | Preview Type | Supported |
|-----------|-------------|-----------|
| txt / md / json / yaml / toml / ini / log / csv / tsv | text | yes |
| png / jpg / jpeg / gif / webp | image | yes |
| zip | archive_listing | yes |
| tar.gz / tgz | archive_listing | optional |
| pdf / doc / xls / mp4 / unknown | unsupported | no |

---

## 7. API Endpoints

### 7.1 List Items

**GET /api/items**

Query params:

| Param | Type | Default | Options |
|-------|------|---------|---------|
| sort_by | string | — | ttl_remaining / size / created_at |
| sort_order | string | — | asc / desc |

Response:

```json
[
  ItemDTO
]
```

**Notes:**
- Response MUST remain a bare array (no `{ "items": [...] }` wrapper)
- Sorting is performed server-side
- `is_pinned desc` MUST always be the top-priority sort key regardless of user selection

Default sort order:
1. `is_pinned desc`
2. `ttl_remaining asc`
3. `size desc`
4. `created_at desc`

### 7.2 Pin Item

**POST /api/items/{id}/pin**

Response:

```json
ItemDTO
```

Semantics:
- Sets `is_pinned=true`
- Does NOT clear `expires_at`
- Cleanup MUST skip this item

### 7.3 Unpin Item

**POST /api/items/{id}/unpin**

Response:

```json
ItemDTO
```

TTL restore rule after unpin:
- If original `expires_at > now` → keep original value
- If original `expires_at <= now` → reset to `now + default_ttl`

### 7.4 Update TTL

**POST /api/items/{id}/ttl**

Request:

```json
{
  "ttl_seconds": number
}
```

Response:

```json
ItemDTO
```

Validation:
- `ttl_seconds` MUST be > 0
- Invalid value → 400
- `expires_at` is updated; `created_at` MUST NOT change

### 7.5 Preview Item

**GET /api/items/{id}/preview**

Response: Preview Response Model (see Section 6)

Rules:
- MUST be lazy-triggered (hover, not on list load)
- MUST have debounce and short cache
- Preview failure MUST NOT affect download/delete

### 7.6 Delete Item

**DELETE /api/items/{id}**

Response:

```json
{ "ok": true }
```

### 7.7 System Status

**GET /api/system/status**

Response: System Status Model (see Section 5)

### 7.8 Batch Detail

**GET /api/batches/{batch_id}**

Response: Batch Summary Model (see Section 4)

- `entries` are sorted by `relative_path asc`
- Large batches may be truncated; `truncated=true` when so

---

## 8. Upload API

Upload uses a chunk session model.

### 8.1 Init Upload

**POST /api/upload/init**

Request:

```json
{
  "filename": "string",
  "size": number,
  "mime_type": "string",

  "batch_id": "string optional",
  "batch_display_name": "string optional",
  "relative_path": "string optional"
}
```

Response:

```json
{
  "upload_id": "string",
  "chunk_size": number
}
```

**Folder upload notes:**
- `batch_id` is generated by the frontend (UUID)
- All files in the same directory share the same `batch_id`
- If batch fields are absent → treated as normal single file upload

Errors:
- 400: filename / size missing
- 429: max concurrent uploads exceeded

### 8.2 Upload Chunk

**POST /api/upload/chunk?upload_id={id}&index={n}**

Body: raw binary

Responses:
- 204: success
- 400: invalid index
- 404: session not found
- 409: chunk already uploaded

### 8.3 Complete Upload

**POST /api/upload/complete**

Request:

```json
{
  "upload_id": "string",
  "ttl": "string optional"
}
```

Response:

```json
ItemDTO
```

### 8.4 Abort Upload

**POST /api/upload/abort**

Request:

```json
{
  "upload_id": "string"
}
```

Response: 204 No Content

---

## 9. Folder Upload Semantics

Folder upload uses the same upload API (Method A).

Grouping is based on `batch_id` (generated by frontend before upload starts).

### Example

```
project/file1.txt  → batch_id=uuid-123, relative_path="file1.txt"
project/src/main.go → batch_id=uuid-123, relative_path="src/main.go"
```

All share the same `batch_id`. Each file keeps its own `relative_path`.

### Rules
- Batch has NO separate delete API; delete files individually
- When all child files are deleted, batch disappears from aggregation view
- v1.2 does NOT support batch-level pin/unpin API

---

## 10. Frontend Type Definition

TypeScript reference:

```typescript
type ItemType = 'text' | 'image' | 'file'

interface Item {
  id: string
  type: ItemType
  title: string
  size: number
  storage: string
  created_at: number
  expires_at: number
  last_access_at: number

  is_pinned: boolean

  extension?: string

  batch_id?: string
  batch_display_name?: string
  relative_path?: string

  preview_supported: boolean
}

interface PreviewResponse {
  type: 'text' | 'image' | 'archive_listing' | 'unsupported'
  supported: boolean
  content?: string
  image_url?: string
  entries?: string[]
  truncated?: boolean
  reason?: string
}

interface SystemStatus {
  memory_usage_mb: number
  memory_limit_mb: number
  disk_usage_bytes: number
  disk_limit_bytes: number
  items_count: number
  text_items_count: number
  file_items_count: number
  pinned_items_count: number
  batch_items_count: number
  default_ttl_hours: number
  cleanup_interval_minutes: number
  upload_chunk_size_mb: number
  upload_session_ttl_minutes: number
  max_parallel_uploads: number
  large_file_threshold_mb: number
  server_started_at: number
  now: number
}

interface BatchDetail {
  batch_id: string
  display_name: string
  file_count: number
  total_size_bytes: number
  created_at: number
  expires_at: number
  is_pinned: boolean
  truncated: boolean
  entries: Array<{
    item_id: string
    name: string
    relative_path: string
    size: number
    extension: string
  }>
}
```

---

## 11. Sorting Contract

Sorting is performed **server-side**.

Default priority:
1. `is_pinned desc` ← ALWAYS first, regardless of user selection
2. `ttl_remaining asc`
3. `size desc`
4. `created_at desc`

User-selectable sort fields and their default direction:

| Field | Default Direction |
|-------|------------------|
| `ttl_remaining` | `asc` |
| `size` | `desc` |
| `created_at` | `desc` |

**Frontend TTL display:**
- Normal items: calculate `expires_at - Date.now()` client-side
- Pinned items: display `"Pinned / No TTL Cleanup"` — do NOT show countdown

---

## 12. TTL and Pin Semantics

| Scenario | is_pinned | expires_at | Cleanup Behavior |
|----------|-----------|------------|-----------------|
| Normal item | false | set | Deleted when expired |
| Pinned item | true | preserved | SKIPPED by cleanup |
| Pinned + TTL adjusted | true | updated | Still skipped by cleanup |
| Unpin (expires_at > now) | false | preserved | Normal cleanup resumes |
| Unpin (expires_at <= now) | false | now + default_ttl | Normal cleanup resumes |

**Cleanup logic MUST be:**

```go
if !item.IsPinned && item.ExpiresAt.Before(now) {
    delete(item)
}
```

---

## 13. Data Model Migration Matrix

### v1.0 → v1.2

| Field | v1.0 | v1.2 | Change |
|-------|------|------|--------|
| id | ✅ | ✅ | unchanged |
| title | ✅ | ✅ | unchanged |
| size | ✅ | ✅ | unchanged |
| type | text/image/file | text/image/file | unchanged |
| storage | ✅ | ✅ | unchanged |
| created_at | ✅ | ✅ | unchanged |
| expires_at | ✅ | ✅ | unchanged |
| last_access_at | ✅ | ✅ | unchanged |
| content | ✅ | ✅ | unchanged (text items only) |

### New fields in v1.2

| Field | Notes |
|-------|-------|
| `is_pinned` | default: `false` for existing items |
| `extension` | derived at upload time; fallback at response assembly |
| `batch_id` | null for non-batch items |
| `relative_path` | null for non-batch items |
| `batch_display_name` | null for non-batch items |
| `preview_supported` | derived at response assembly, NOT persisted |

---

## 14. API Stability Rules

These rules MUST be respected by all AI agents.

**Rule 1** — `GET /api/items` MUST return a bare array, not `{ "items": [...] }`

**Rule 2** — `title` field MUST NOT be renamed to `name`

**Rule 3** — `size` field MUST NOT be renamed to `size_bytes`

**Rule 4** — error response MUST remain `{ "error": "string" }`

**Rule 5** — `type` MUST support `text | image | file` (image type MUST NOT be removed)

**Rule 6** — Existing fields MUST NOT be removed

**Rule 7** — New fields MUST be additive only

**Rule 8** — `preview_supported` and `ttl_remaining_seconds` MUST NOT be persisted

**Rule 9** — `created_at` semantics MUST NOT change; TTL adjustment only touches `expires_at`

**Rule 10** — Cleanup MUST check `is_pinned` before TTL expiry check

---

## 15. Regression Risk Matrix

| Area | Risk | Verification |
|------|------|-------------|
| TTL cleanup | Pinned items must skip deletion | Construct expired pinned item; run cleanup; verify it survives |
| Upload | Folder upload must not break single upload | Run both upload flows |
| Preview | Preview failure must not block download/delete | Return unsupported; verify download still works |
| Sorting | Pinned must stay on top | Mix pinned/normal items; verify order |
| Field compat | New fields absent in old objects must not crash | Deserialize old objects; verify defaults |

---

## 16. UI-to-API Mapping

| UI Action | API | Key Fields | On Success |
|-----------|-----|-----------|------------|
| System status page load | GET /api/system/status | all | Render cards |
| Main list load | GET /api/items | items[] | Render list |
| Sort switch | GET /api/items?sort_by=... | sort_by | Reload list |
| Pin | POST /api/items/{id}/pin | is_pinned | Move to top |
| Unpin | POST /api/items/{id}/unpin | is_pinned | Normal sort |
| Adjust TTL | POST /api/items/{id}/ttl | expires_at | Update time display |
| Item hover preview | GET /api/items/{id}/preview | type | Show popover |
| Folder batch hover | GET /api/batches/{batch_id} | entries | Show file list |
| Delete | DELETE /api/items/{id} | ok | Remove from list |
| Download | GET /api/files/{id}/download | — | Browser download |

---

## 17. AI Implementation Notes

AI agents MUST:
- Respect all API stability rules (Section 14)
- Use ItemDTO schema (Section 3) as source of truth
- Never rename existing fields
- Never wrap `GET /api/items` response
- Separate pin / unpin / ttl / preview / batch into distinct handlers
- Not scatter fetch calls inside UI components — use centralized API layer
- Not load all previews on list init — lazy trigger only
- Not persist `preview_supported` — derive it at response assembly time
- Check `is_pinned` before TTL expiry in cleanup logic
