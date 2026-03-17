# AirPaste 项目真实状态分析报告

基于对项目的全面分析，以下为后端和前端的真实实现状态总结：

## 1. 后端当前真实状态

### 当前后端目录结构
符合标准 Go 工程化目录结构：
- `cmd/`: 项目启动入口。
- `internal/`: 核心业务逻辑，包含 `clipboard` (剪贴板管理)、`config` (配置项)、`model` (数据结构)、`quota` (配额与限流)、`server` (路由与 HTTP)、`storage` (存储相关)、`upload` (分片上传)、`websocket` (实时推送)。
- `pkg/`: 公共复用包。
- `test/` 与 `data/`: 测试与数据存储。

### 已实现 API 清单
所有 API 注册在 `internal/server/http.go` 中，以下且均已完整实现：
1. `GET /`: 健康检查
2. `GET /api/items`: 获取所有条目列表
3. `POST /api/items`: 创建文本条目
4. `DELETE /api/items/{id}`: 删除条目
5. `POST /api/upload/init`: 初始化文件分片上传
6. `POST /api/upload/chunk`: 上传文件分片
7. `POST /api/upload/complete`: 完成文件分片上传
8. `POST /api/upload/abort`: 取消上传
9. `GET /api/files/{id}/download`: 下载文件
10. `GET /api/ws`: 获取 WebSocket 连接

### 关键数据结构定义 (`internal/model`)
- **ClipboardItem (`clipboard_item.go`)**：包含 `ID`, `Type` (text/image/file), `Title`, `Content`, `FilePath`, `Size`, `MIMEType`, `Storage` (memory/disk), `CreatedAt`, `LastAccessAt`, `ExpiresAt`。
- **UploadSession (`upload_session.go`)**：包含 `UploadID`, `Filename`, `TotalSize`, `ChunkSize`, `ChunkCount`, `Uploaded` (布尔切片，记录分片状态), `TempDir`, `MIMEType`, `ReservedDiskSize`, 及其对应的 TTL 字段。
- **Config (`internal/config/config.go`)**：具体配置见后文默认值。

### 错误码全集与响应格式约定
- **错误响应格式**统一结构体：`{"error": "message"}`
- **全集对应关系**：
  - `400 Bad Request`: 参数/验证缺失 (如 `content is required`, `invalid index`, `invalid chunk`)
  - `404 Not Found`: 资源缺失 (`item not found`, `upload session not found`)
  - `405 Method Not Allowed`: 请求方法不支持
  - `409 Conflict`: 冲突 (`chunk already uploaded`)
  - `429 Too Many Requests`: `upload quota exceeded` (上传并发等队列超限)
  - `500 Internal Server Error`: 后端内部错误/配额内存磁盘满

### 配置项清单与真实默认值
无需 `.env.example`文件（项目采用代码加载默认值的容错策略），其变量名和真实默认值为：
- **资源限制**：
  - `AIRPASTE_MAX_MEMORY`: `500 MB` (500*1024*1024)
  - `AIRPASTE_MAX_DISK`: `10 GB` (10*1024*1024*1024)
  - `AIRPASTE_LARGE_FILE_THRESHOLD`: `100 MB` (存入 Disk 的阈值)
- **生命周期 (TTL) 与清理**：
  - `AIRPASTE_DEFAULT_TTL`: `48 小时`
  - `AIRPASTE_CLEANUP_INTERVAL`: `5 分钟`
  - `AIRPASTE_UPLOAD_SESSION_TTL`: `10 分钟` (会话最大持有时间)
- **上传策略**：
  - `AIRPASTE_CHUNK_SIZE`: `16 MB` (16*1024*1024)
  - `AIRPASTE_MAX_UPLOADS`: `1` (同时最大并发上传任务数)

### WebSocket 实际消息格式
客户端端点：`/api/ws`，通过原生 `gorilla/websocket` 提供实时推送：
- 结构定义：`{"type": "item_created" | "item_deleted" | "item_expired", "data": { "id": "....", ... } }`
- 并维持服务端 `54秒` 的 Ping Ticker 保持连接存活。

### router / handler 路由注册
由 `internal/server/http.go` 使用标准库 `http.ServeMux` 注册路由 (`mux.HandleFunc(...)`)。


## 2. 前端当前真实状态

### 当前前端目录结构
前端是一个 Vite + React 18 + TS 项目（位于 `frontend` 目录），其 `src` 结构非常清晰：
- `api/`: 所有 fetch 请求的封装。
- `assets/`: 静态资源文件。
- `components/`: UI 视图组件。
- `hooks/`: 自定义 Hooks。
- `pages/`: 页面视图级组件。
- `services/`: 业务与状态结合层的复杂逻辑。
- `store/`: Zustand 的全局状态。
- `types/`: 全局 TS 类型定义。
- `ws/`: Websocket 的客户端监听处理。

### 状态管理是否已经落地？
**✅ 已经落地**
- 采用 **Zustand**，代码位于 `src/store/index.ts`。
- 定义了非常干净的 Store，仅用于存粹数据状态维护，分为四个维度：`items` (条目列表), `uploads` (上传队列与分段进度), `connected` (连接状态), `notifications` (全局通知)。所有副作用异步请求交由 Service 层处理。

### API 调用层是否已封装？
**✅ 完全已封装**
- 位于 `src/api/`，包含 `files.ts`, `health.ts`, `items.ts`, `upload.ts`。
- 纯粹使用 `fetch` 结合 async/await 实现了与后端的强对应，并且统一捕获和处理了后端的 `ApiError` 数据结构。

### 前端页面与组件结构
- **主要页面**：`Dashboard` 担任单一的主页面。因为根据设计文档，文件和文本被合在一个流中处理并获取。
- **关键核心组件**：
  - `ItemCard` / `ItemList`: 列表和单一条目展示；
  - `TextInput`: 发送文本组件；
  - `UploadButton` / `UploadProgress`: 上传按钮与进度状态提示；
  - `Toast`: 顶层通知信息。

### UI 风格与基线
**✅ 纯 CSS 开发，不包含 Tailwind。**
- 每个 UI 组件均配备它独立的纯样式文件 (如 `ItemCard.css`, `TextInput.css`) 以及全局基线重置 `index.css` & `App.css`。
- 提供简单的、偏向稳健展示和清晰进度提示的 UI。
- 设计指导明确标注了“采用浏览器原生下载不显示下载进度条”、“通过轮询和WS辅助的交互模式”。

---
> 所有细节已经与上述文档《AirPaste 前端设计文档（修订版）》和后端真实的 Go 代码实现进行过校验比对，此为确切状态。
