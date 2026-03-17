# AirPaste v1.2 基线快照

**分支：** feature/v1.2  
**基于：** main（v1.0 完整实现）  
**快照时间：** 2026-03-11

## 后端基线状态

- 语言：Go
- 路由：`internal/server/http.go`（标准库 `http.ServeMux`）
- 核心包：`internal/clipboard`, `internal/config`, `internal/model`, `internal/quota`, `internal/upload`, `internal/websocket`

### 已实现 API
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/` | 健康检查 |
| GET | `/api/items` | 获取所有条目（裸数组） |
| POST | `/api/items` | 创建文本条目 |
| DELETE | `/api/items/{id}` | 删除条目 |
| POST | `/api/upload/init` | 初始化分片上传 |
| POST | `/api/upload/chunk` | 上传分片 |
| POST | `/api/upload/complete` | 完成上传 |
| POST | `/api/upload/abort` | 取消上传 |
| GET | `/api/files/{id}/download` | 下载文件 |
| GET | `/api/ws` | WebSocket 连接 |

### 当前 ClipboardItem 字段
`ID, Type, Title, Content, FilePath, Size, MIMEType, Storage, CreatedAt, LastAccessAt, ExpiresAt`

### 配置默认值
- `AIRPASTE_MAX_MEMORY`: 500 MB
- `AIRPASTE_MAX_DISK`: 10 GB
- `AIRPASTE_LARGE_FILE_THRESHOLD`: 100 MB
- `AIRPASTE_DEFAULT_TTL`: 48h
- `AIRPASTE_CLEANUP_INTERVAL`: 5m
- `AIRPASTE_CHUNK_SIZE`: 16 MB
- `AIRPASTE_UPLOAD_SESSION_TTL`: 10m
- `AIRPASTE_MAX_UPLOADS`: 1

## 前端基线状态

- 框架：Vite + React 18 + TypeScript
- 状态：Zustand (`src/store/index.ts`)
- API 层：`src/api/` (files.ts, health.ts, items.ts, upload.ts)
- 样式：纯 CSS，无 Tailwind
- 主页面：`Dashboard` 单页列表

## v1.2 不变量（来自 Decision Patch §21）

1. `GET /api/items` 保持裸数组返回
2. 旧字段（title/size/type/storage/content/last_access_at）全部保留
3. 错误格式保持 `{"error": "string"}`
4. Cleanup 必须增加 `!item.IsPinned` 判断
5. 目录上传选方案 A（复用现有上传接口加可选批次字段）
