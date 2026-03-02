# AirPaste 前端设计文档（修订版）

> **修订说明**：本文档基于后端测试验证结果更新，所有 API 路径、参数、行为均已与后端实现对齐。

---

## 目录
1. [设计原则](#设计原则)
2. [技术决策书](#技术决策书) 🆕
3. [API 接口规范](#api-接口规范) 🆕
4. [核心页面结构](#核心页面结构)
5. [前端状态模型](#前端状态模型)
6. [分片上传实现](#分片上传实现) 🆕
7. [错误码字典](#错误码字典) 🆕
8. [交互设计](#交互设计)
9. [开发顺序](#开发顺序)
10. [验收标准](#验收标准)

---

## 设计原则

- **明确状态**：用户清楚连接状态、传输状态、错误信息
- **低学习成本**：无需文档即可上手
- **与后端对齐**：前端状态可视化后端状态机
- **稳健性优先**：不做可能导致浏览器崩溃的操作

---

## 技术决策书

> ⚠️ **以下决策为最终定稿，请严格遵守**

### 1. 前端技术栈 ✅ 已确认

| 项目 | 选择 | 说明 |
|------|------|------|
| 框架 | **React 18 + TypeScript** | 与后端文档一致 |
| 状态管理 | **Zustand** | 轻量，适合中小项目 |
| 构建工具 | **Vite** | 快速开发 |
| 样式 | **纯 CSS** 或 TailwindCSS | 二选一 |
| HTTP 客户端 | **fetch API** | 原生，无额外依赖 |

### 2. 通信方式 ✅ 已确认

| 场景 | 方案 | 说明 |
|------|------|------|
| **列表刷新** | 轮询 (Polling) | 每 3-5 秒请求 `GET /api/items` |
| **实时事件** | WebSocket (可选) | 端点 `/api/ws`，已实现 |
| **上传进度** | 客户端计算 | 基于已上传分片数 / 总分片数 |
| **下载进度** | ❌ 不支持 | 使用浏览器原生下载 |

**WebSocket 事件类型**（已实现）：
```typescript
type WSEventType = 'item_created' | 'item_deleted' | 'item_expired';

interface WSEvent {
  type: WSEventType;
  data: {
    id: string;
    // 其他字段取决于事件类型
  };
}
```

> **注意**：WebSocket 用于通知"列表变化"，不用于传输进度推送。上传进度由前端自行计算。

### 3. 下载交互 ✅ 已确认

**采用浏览器原生下载**，不显示进度条。

```typescript
// 推荐实现
function downloadFile(itemId: string, filename: string) {
  const link = document.createElement('a');
  link.href = `/api/files/${itemId}/download`;
  link.download = filename;
  link.click();
}
```

**理由**：
- 后端流式传输，大文件不进内存
- 前端如果用 `fetch` + Blob 缓存，会撑爆浏览器内存
- 符合 AirPaste "稳健性优先" 原则

### 4. 数据模型统一 ✅ 已确认

**后端只有一个列表**：`/api/items`，包含文本和文件两种类型。

前端不再区分"剪贴板"和"文件传输"两个独立模块，统一为**条目列表**。

---

## API 接口规范

> ⚠️ **这是唯一有效的 API 文档，替换原文档中的接口清单**

### Base URL

```
http://localhost:8080
```

所有 API 路径以 `/api` 开头。

---

### 1. 健康检查

```http
GET /
```

**响应**:
```
AirPaste Server
```

---

### 2. 条目管理

#### 2.1 获取条目列表

```http
GET /api/items
```

**响应** (200 OK):
```json
[
  {
    "id": "item_1234567890",
    "type": "text",
    "title": "Hello World",
    "size": 11,
    "mime_type": "text/plain",
    "storage": "memory",
    "created_at": "2026-01-29T10:00:00+08:00",
    "last_access_at": "2026-01-29T10:00:00+08:00",
    "expires_at": "2026-01-31T10:00:00+08:00"
  },
  {
    "id": "item_1234567891",
    "type": "file",
    "title": "document.pdf",
    "size": 1048576,
    "mime_type": "application/pdf",
    "storage": "disk",
    "created_at": "2026-01-29T10:00:00+08:00",
    "last_access_at": "2026-01-29T10:00:00+08:00",
    "expires_at": "2026-01-31T10:00:00+08:00"
  }
]
```

**TypeScript 类型定义**:
```typescript
type ItemType = 'text' | 'image' | 'file';
type StorageType = 'memory' | 'disk';

interface ClipboardItem {
  id: string;
  type: ItemType;
  title: string;
  size: number;
  mime_type: string;
  storage: StorageType;
  created_at: string;      // ISO 8601
  last_access_at: string;  // ISO 8601
  expires_at: string;      // ISO 8601
}
```

#### 2.2 创建文本条目

```http
POST /api/items
Content-Type: application/json
```

**请求体**:
```json
{
  "content": "要保存的文本内容",
  "ttl": "48h"  // 可选，默认 48h，格式: 1h, 30m, 24h 等
}
```

**响应** (201 Created):
```json
{
  "id": "item_1234567890",
  "type": "text",
  "title": "要保存的文本内容",
  "content": "要保存的文本内容",
  "size": 18,
  "mime_type": "text/plain",
  "storage": "memory",
  "created_at": "2026-01-29T10:00:00+08:00",
  "expires_at": "2026-01-31T10:00:00+08:00"
}
```

**错误响应**:
- `400`: `{"error": "content is required"}`
- `400`: `{"error": "invalid TTL format"}`

#### 2.3 删除条目

```http
DELETE /api/items/{id}
```

**响应**:
- `204 No Content`: 删除成功
- `404`: `{"error": "item not found"}`

---

### 3. 文件上传（分片）

#### 3.1 初始化上传

```http
POST /api/upload/init
Content-Type: application/json
```

**请求体**:
```json
{
  "filename": "document.pdf",
  "size": 10485760,
  "mime_type": "application/pdf"
}
```

**响应** (201 Created):
```json
{
  "upload_id": "upload_1234567890",
  "chunk_size": 16777216,
  "chunk_count": 1
}
```

**错误响应**:
- `400`: `{"error": "filename is required"}`
- `400`: `{"error": "size must be positive"}`
- `429`: `{"error": "upload quota exceeded: upload limit exceeded: current=2, limit=2"}`

#### 3.2 上传分片

```http
POST /api/upload/chunk?upload_id={upload_id}&index={chunk_index}
Content-Type: application/octet-stream

[二进制数据]
```

**响应**:
- `204 No Content`: 分片上传成功
- `400`: `{"error": "invalid chunk index"}`
- `404`: `{"error": "upload session not found"}`
- `409`: `{"error": "chunk already uploaded"}`

#### 3.3 完成上传

```http
POST /api/upload/complete
Content-Type: application/json
```

**请求体**:
```json
{
  "upload_id": "upload_1234567890",
  "ttl": "48h"  // 可选
}
```

**响应** (201 Created):
```json
{
  "id": "item_1234567891",
  "type": "file",
  "title": "document.pdf",
  "size": 10485760,
  "mime_type": "application/pdf",
  "storage": "disk",
  "created_at": "2026-01-29T10:00:00+08:00",
  "expires_at": "2026-01-31T10:00:00+08:00"
}
```

> ⚠️ **注意**：Complete 只能调用一次，调用后 upload session 立即销毁。

#### 3.4 取消上传

```http
POST /api/upload/abort
Content-Type: application/json
```

**请求体**:
```json
{
  "upload_id": "upload_1234567890"
}
```

**响应**:
- `204 No Content`: 取消成功

---

### 4. 文件下载

```http
GET /api/files/{item_id}/download
```

**响应** (200 OK):
- Headers:
  - `Content-Type`: 文件 MIME 类型
  - `Content-Length`: 文件大小
  - `Content-Disposition`: `attachment; filename="原始文件名"`
- Body: 二进制流

**错误响应**:
- `400`: `{"error": "item is not a file"}`
- `404`: `{"error": "file not found"}`

---

### 5. WebSocket

```http
GET /api/ws
Upgrade: websocket
```

**消息格式** (JSON):
```json
{
  "type": "item_created",
  "data": {
    "id": "item_1234567890"
  }
}
```

**事件类型**:
| 类型 | 触发时机 |
|------|----------|
| `item_created` | 新条目创建 |
| `item_deleted` | 条目被删除 |
| `item_expired` | 条目 TTL 到期 |

---

## 分片上传实现

### 配置参数

| 参数 | 值 | 说明 |
|------|-----|------|
| **CHUNK_SIZE** | 16 MB (16777216 bytes) | 由后端返回，不要硬编码 |
| **MAX_CONCURRENT_CHUNKS** | 1 | 串行上传，后端按顺序写入 |
| **MAX_CONCURRENT_UPLOADS** | 2 | 同时进行的上传任务数限制 |

### 前端上传流程

```typescript
async function uploadFile(file: File) {
  // 1. 初始化上传
  const initResp = await fetch('/api/upload/init', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      filename: file.name,
      size: file.size,
      mime_type: file.type || 'application/octet-stream'
    })
  });
  
  if (initResp.status === 429) {
    throw new Error('上传队列已满，请稍后再试');
  }
  
  const { upload_id, chunk_size, chunk_count } = await initResp.json();
  
  // 2. 串行上传分片
  for (let i = 0; i < chunk_count; i++) {
    const start = i * chunk_size;
    const end = Math.min(start + chunk_size, file.size);
    const chunk = file.slice(start, end);
    
    const chunkResp = await fetch(
      `/api/upload/chunk?upload_id=${upload_id}&index=${i}`,
      {
        method: 'POST',
        body: chunk
      }
    );
    
    if (!chunkResp.ok) {
      // 上传失败，取消整个上传
      await fetch('/api/upload/abort', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ upload_id })
      });
      throw new Error(`分片 ${i} 上传失败`);
    }
    
    // 更新进度 (客户端计算)
    const progress = ((i + 1) / chunk_count) * 100;
    updateProgress(progress);
  }
  
  // 3. 完成上传
  const completeResp = await fetch('/api/upload/complete', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ upload_id })
  });
  
  return await completeResp.json();
}
```

### 进度计算

上传进度由前端自行计算，不依赖后端推送：

```typescript
// 进度 = 已完成分片数 / 总分片数
const progress = (completedChunks / totalChunks) * 100;
```

---

## 错误码字典

### HTTP 状态码含义

| 状态码 | 含义 | 前端处理 |
|--------|------|----------|
| 200 | 成功 | 正常处理 |
| 201 | 创建成功 | 正常处理 |
| 204 | 操作成功，无返回内容 | 正常处理 |
| 400 | 请求参数错误 | 显示 error 字段 |
| 404 | 资源不存在 | 刷新列表 |
| 409 | 冲突（如重复上传分片） | 忽略，继续下一个 |
| 429 | 配额超限 | 显示"请稍后再试" |
| 500 | 服务器内部错误 | 显示"服务异常" |

### 错误消息映射

```typescript
const ERROR_MESSAGES: Record<string, string> = {
  // 通用错误
  'content is required': '请输入内容',
  'invalid TTL format': 'TTL 格式无效，请使用如 1h, 30m, 24h 格式',
  
  // 上传错误
  'filename is required': '请选择文件',
  'size must be positive': '文件大小无效',
  'upload quota exceeded': '上传队列已满，请稍后再试',
  'upload session not found': '上传会话已过期，请重新上传',
  'chunk already uploaded': '分片已上传',
  'invalid chunk index': '分片索引无效',
  
  // 下载错误
  'item not found': '条目不存在',
  'file not found': '文件不存在',
  'item is not a file': '该条目不是文件',
  
  // 配额错误 (正则匹配)
  'disk quota exceeded': '服务器磁盘空间不足',
  'memory quota exceeded': '服务器内存不足'
};

function getErrorMessage(error: string): string {
  // 精确匹配
  if (ERROR_MESSAGES[error]) {
    return ERROR_MESSAGES[error];
  }
  
  // 模糊匹配
  for (const [key, value] of Object.entries(ERROR_MESSAGES)) {
    if (error.includes(key)) {
      return value;
    }
  }
  
  return error; // 返回原始错误
}
```

---

## 核心页面结构

### 简化版 Dashboard

由于后端将文本和文件统一管理，前端采用**单一列表**视图：

```
┌────────────────────────────────────┐
│ AirPaste        ● 已连接   [设置]  │ ← 顶栏
├────────────────────────────────────┤
│ [+ 粘贴文本] [📁 上传文件]          │ ← 操作区
├────────────────────────────────────┤
│ 📄 Hello World          文本  2分钟前│
│ 📁 document.pdf   10MB  文件  5分钟前│ ← 条目列表
│ 📁 image.png      2MB   文件  10分钟前│
├────────────────────────────────────┤
│ 🔼 上传中: report.pdf   45%  ██░░░ │ ← 上传进度(如有)
└────────────────────────────────────┘
```

### 组件结构

```jsx
<App>
  <Header />           // 标题 + 连接状态 + 设置入口
  <ActionBar />        // 粘贴文本 + 上传文件按钮
  <ItemList>           // 条目列表
    <ItemCard />       // 单个条目
  </ItemList>
  <UploadProgress />   // 当前上传进度 (如果有正在上传的任务)
  <Toast />            // 全局通知
</App>
```

---

## 前端状态模型

```typescript
interface AppState {
  // 条目列表
  items: ClipboardItem[];
  itemsLoading: boolean;
  
  // 上传状态
  uploads: UploadTask[];
  
  // 连接状态
  connected: boolean;
  
  // 错误/通知
  notifications: Notification[];
}

interface UploadTask {
  uploadId: string;
  filename: string;
  totalSize: number;
  chunkCount: number;
  completedChunks: number;
  status: 'uploading' | 'completed' | 'failed' | 'cancelled';
  error?: string;
}

interface Notification {
  id: string;
  type: 'success' | 'error' | 'info';
  message: string;
  timestamp: number;
}
```

---

## 交互设计

### 1. 轮询策略

```typescript
// 每 5 秒刷新列表
useEffect(() => {
  const interval = setInterval(() => {
    fetchItems();
  }, 5000);
  
  return () => clearInterval(interval);
}, []);

// WebSocket 连接时，收到事件立即刷新
ws.onmessage = (event) => {
  const { type } = JSON.parse(event.data);
  if (['item_created', 'item_deleted', 'item_expired'].includes(type)) {
    fetchItems(); // 立即刷新
  }
};
```

### 2. 上传进度显示

- 进度百分比 = 已完成分片 / 总分片 × 100
- 显示当前分片序号和总数
- 失败时显示具体错误原因

### 3. 下载交互

```typescript
// 点击下载按钮
function handleDownload(item: ClipboardItem) {
  if (item.type === 'file') {
    // 触发浏览器下载
    window.location.href = `/api/files/${item.id}/download`;
  } else if (item.type === 'text') {
    // 复制到剪贴板
    navigator.clipboard.writeText(item.content);
    showToast('已复制到剪贴板');
  }
}
```

---

## 开发顺序

1. **项目初始化** - Vite + React + TypeScript + Zustand
2. **API 层** - 封装所有 API 调用
3. **条目列表** - GET /api/items + 轮询
4. **文本创建** - POST /api/items
5. **文件上传** - 分片上传完整流程
6. **文件下载** - 浏览器原生下载
7. **WebSocket** - 可选优化
8. **样式美化**

---

## 验收标准

### 功能验收

- [ ] 文本可创建、查看、删除
- [ ] 文件可上传（显示进度）、下载
- [ ] 超过并发限制时显示友好提示
- [ ] TTL 到期后条目自动从列表消失

### 性能验收

- [ ] 轮询间隔 5 秒不卡顿
- [ ] 上传 100MB 文件内存稳定
- [ ] 下载大文件不阻塞页面

### 错误处理

- [ ] 网络断开有提示
- [ ] 上传失败显示原因
- [ ] 所有 API 错误有友好提示

---

## 附录：原文档问题回答

### Q1: API 路由冲突

**解答**：以后端实际实现为准：
- 列表：`GET /api/items`（包含所有类型）
- 上传：`POST /api/upload/init` → `POST /api/upload/chunk` → `POST /api/upload/complete`
- 下载：`GET /api/files/{id}/download`

### Q2: 实时通信机制

**解答**：
- **主要方式**：轮询 (每 5 秒)
- **辅助方式**：WebSocket `/api/ws`（已实现，可选使用）
- WebSocket 仅推送"变化通知"，不推送进度

### Q3: 下载进度条

**解答**：**不做进度条**，使用浏览器原生下载。理由：
- 后端流式传输，浏览器自带下载管理器已足够
- 前端用 fetch + Blob 会撑爆内存，违反稳健性原则

### Q4: 分片参数

**解答**：
- `CHUNK_SIZE`: 16 MB（由后端 `/api/upload/init` 返回，不要硬编码）
- `MAX_CONCURRENT_CHUNKS`: 1（串行上传）
- `MAX_CONCURRENT_UPLOADS`: 2（可配置，默认值）
