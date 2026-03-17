# AirPaste v1.2

AirPaste 是一个面向局域网（LAN）的跨设备复制粘贴中转工具。
当前版本聚焦可用性与稳定性，提供文本粘贴、文件上传下载、TTL 清理、Pin 置顶、轻量预览、目录上传批次聚合等能力。

## 当前实现状态

- 后端：Go `1.22.x`（`go.mod` 当前为 `go 1.22.2`）
- 前端：React + TypeScript + Vite
- 运行端口（后端直连）：`8080`
- Docker 部署端口（Nginx 反代）：`80` / `443`
- WebSocket：`/api/ws`
- 缓存目录默认：`/data/cache`（可用 `AIRPASTE_CACHE_DIR` 覆盖）

## 关键行为说明

- 系统是“内存索引 + 磁盘缓存”模型，不做重启后持久化恢复保证。
- 服务启动时会清空缓存目录（`/data/cache`），以确保运行态一致性。
- UploadSession 仅存内存；文件分片落地后合并为对象文件。
- TTL 是普通条目的生命周期裁决；`is_pinned=true` 条目跳过 TTL 清理。

## 本地开发

### 1. 后端

```bash
go run ./cmd/airpaste
```

默认监听：`http://localhost:8080`

### 2. 前端

```bash
cd frontend
npm install
npm run dev
```

前端开发服务器默认在 `5173` 端口，开发代理由 `frontend/vite.config.ts` 控制。

### 3. 基础检查

```bash
GOCACHE=/tmp/gocache go test ./...
cd frontend && npm run build
```

## Docker 部署

详细说明见 [DOCKER_DEPLOY.md](./DOCKER_DEPLOY.md)。

最小命令：

```bash
docker build -t airpaste:latest .
docker run -d \
  --name airpaste \
  -p 443:443 \
  -p 80:80 \
  -v airpaste_data:/data/cache \
  -v airpaste_certs:/data/certs \
  airpaste:latest
```

## 环境变量（当前生效）

- `AIRPASTE_CACHE_DIR`：缓存目录（默认 `/data/cache`）
- `AIRPASTE_MAX_MEMORY`：内存上限（默认 `524288000`）
- `AIRPASTE_MAX_DISK`：磁盘上限（默认 `10737418240`）
- `AIRPASTE_LARGE_FILE_THRESHOLD`：大文件阈值（默认 `104857600`）
- `AIRPASTE_DEFAULT_TTL`：默认 TTL（默认 `48h`）
- `AIRPASTE_CLEANUP_INTERVAL`：清理间隔（默认 `5m`）
- `AIRPASTE_CHUNK_SIZE`：上传分片大小（默认 `16777216`）
- `AIRPASTE_UPLOAD_SESSION_TTL`：上传会话 TTL（默认 `10m`）
- `AIRPASTE_MAX_UPLOADS`：最大并发上传数（默认 `1`）

## API 概览（与当前代码一致）

- `POST /api/items`：创建文本
- `GET /api/items`：获取条目列表（支持排序参数）
- `DELETE /api/items/{id}`：删除条目
- `POST /api/items/{id}/pin`：置顶
- `POST /api/items/{id}/unpin`：取消置顶
- `POST /api/items/{id}/ttl`：调整 TTL（`ttl_seconds`）
- `GET /api/items/{id}/preview`：轻量预览
- `GET /api/batches/{batch_id}`：批次详情
- `GET /api/system/status`：系统状态
- `POST /api/upload/init`：初始化上传
- `POST /api/upload/chunk`：上传分片
- `POST /api/upload/complete`：完成上传
- `POST /api/upload/abort`：取消上传
- `GET /api/files/{id}/download`：下载文件
- `GET /api/ws`：WebSocket 事件

说明：统一错误响应为 `{ "error": "..." }`。

## 项目结构（当前）

```text
cmd/airpaste/                 # 程序入口
internal/clipboard/           # 条目与 TTL 清理核心逻辑
internal/config/              # 配置读取
internal/model/               # 数据模型
internal/quota/               # 配额管理
internal/server/              # HTTP 路由与处理器
internal/service/             # 系统状态聚合服务
internal/upload/              # 分片上传与会话清理
internal/websocket/           # WS Hub / 事件发射
frontend/                     # 前端工程
scripts/                      # gate 脚本
docs/                         # 设计/契约/API 文档
```

## 文档入口

- 实施契约：`docs/AirPaste v1.2 实施契约 v2（工程级）.md`
- 详细设计：`docs/AirPaste v1.2 详细设计文档 v2（工程级）.md`
- API 与数据结构总表：`docs/AirPaste v1.2 前后端 API 与数据结构总表.md`
- Docker 部署：`DOCKER_DEPLOY.md`

