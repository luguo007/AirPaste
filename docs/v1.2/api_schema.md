# AirPaste v1.2 API Schema

## GET /api/items（裸数组，不包装 envelope）

返回：`[ItemResponse, ...]`

### ItemResponse 字段（v1.2）

| 字段 | 类型 | 说明 | v1.0/新增 |
|------|------|------|-----------|
| `id` | string | 条目 ID | v1.0 |
| `type` | string | `text \| image \| file` | v1.0 |
| `title` | string | 标题（文件名或文本截断） | v1.0 保留 |
| `size` | int64 | 文件大小（字节） | v1.0 保留 |
| `mime_type` | string | MIME 类型 | v1.0 |
| `storage` | string | `memory \| disk` | v1.0 |
| `created_at` | RFC3339 | 创建时间 | v1.0 |
| `last_access_at` | RFC3339 | 最后访问时间 | v1.0 |
| `expires_at` | RFC3339 | 过期时间 | v1.0 |
| `content` | string | 文本内容（text 类型才有） | v1.0 保留 |
| `extension` | string | 文件扩展名（如 `md`） | **v1.2 新增** |
| `is_pinned` | bool | 是否置顶 | **v1.2 新增** |
| `preview_supported` | bool | 是否支持预览 | **v1.2 新增** |
| `batch_id` | string | 批次 ID（目录上传） | **v1.2 新增** |
| `relative_path` | string | 目录内相对路径 | **v1.2 新增** |
| `batch_display_name` | string | 批次显示名（目录名） | **v1.2 新增** |

> ⚠️ 不添加 `ttl_remaining_seconds` 到响应，前端自行用 `expires_at - now` 计算。
> Pinned 对象前端展示 `Pinned / No TTL Cleanup`，不显示倒计时。

### 查询参数

| 参数 | 类型 | 可选值 | 默认 |
|------|------|--------|------|
| `sort_by` | string | `ttl_remaining \| size \| created_at` | `ttl_remaining` |
| `sort_order` | string | `asc \| desc` | 见下表 |

**排序字段默认方向：**
| 字段 | 默认 |
|------|------|
| `ttl_remaining` | `asc` |
| `size` | `desc` |
| `created_at` | `desc` |

**完整默认排序：** `is_pinned desc → ttl_remaining asc → size desc → created_at desc`

---

## GET /api/system/status

返回：`SystemStatusResponse`

### SystemStatusResponse 字段

```json
{
  "quota": {
    "max_memory_bytes": 524288000,
    "max_disk_bytes": 10737418240,
    "large_file_threshold_bytes": 104857600
  },
  "usage": {
    "memory_used_bytes": 0,
    "disk_used_bytes": 0
  },
  "items": {
    "total": 0,
    "text_count": 0,
    "file_count": 0,
    "pinned_count": 0,
    "batch_count": 0
  },
  "lifecycle": {
    "default_ttl_seconds": 172800,
    "cleanup_interval_seconds": 300
  },
  "upload": {
    "chunk_size_bytes": 16777216,
    "session_ttl_seconds": 600,
    "max_parallel_uploads": 1
  },
  "runtime": {
    "started_at": "2026-03-11T12:00:00Z",
    "server_now": "2026-03-11T13:00:00Z"
  }
}
```

---

## POST /api/items/{id}/pin

请求体：无  
响应：200 + 更新后的 ItemResponse，或 404

---

## POST /api/items/{id}/unpin

请求体：无  
响应：200 + 更新后的 ItemResponse，或 404

**TTL 恢复逻辑：**
- 若 `expires_at > now`：保留原值
- 若 `expires_at <= now`：设置为 `now + default_ttl`

---

## POST /api/items/{id}/ttl

请求体：
```json
{ "ttl_hours": 24 }
```

响应：200 + 更新后 ItemResponse，或 400（非法 TTL），404

**约束：** `ttl_hours > 0`，整数，不超过系统允许上限

---

## GET /api/items/{id}/preview

响应（统一 envelope）：
```json
{
  "preview_type": "text | image | archive | unsupported",
  "supported": true,
  "truncated": false,
  "content": "...",
  "image_url": "/api/files/{id}/download",
  "entries": ["path1", "path2"],
  "reason": "",
  "content_type": "text/plain",
  "size_bytes": 1024
}
```

---

## GET /api/batches/{batch_id}

响应：
```json
{
  "batch_id": "uuid",
  "display_name": "my_folder",
  "file_count": 5,
  "total_size_bytes": 102400,
  "created_at": "...",
  "is_pinned": false,
  "entries": [
    {
      "id": "item_xxx",
      "relative_path": "src/main.go",
      "title": "main.go",
      "size": 2048,
      "mime_type": "text/x-go",
      "expires_at": "..."
    }
  ]
}
```

---

## POST /api/upload/init（v1.2 扩展，保持向后兼容）

请求体新增可选字段：
```json
{
  "filename": "main.go",
  "size": 2048,
  "mime_type": "text/x-go",
  "batch_id": "uuid",
  "batch_display_name": "my_folder",
  "relative_path": "src/main.go"
}
```

普通上传不提供批次字段时，行为与 v1.0 完全一致。

---

## 错误响应格式（不变）

```json
{ "error": "error message string" }
```
