# AirPaste 前端设计文档

## 目录
1. [设计原则](#设计原则)
2. [前端形态](#前端形态)
3. [核心页面结构](#核心页面结构)
4. [前端状态模型](#前端状态模型)
5. [错误设计](#错误设计)
6. [交互设计](#交互设计)
7. [技术选型](#技术选型)
8. [开发顺序](#开发顺序)
9. [Dashboard 组件拆解](#dashboard-组件拆解)
10. [前端 API 接口清单](#前端-api-接口清单)
11. [前端状态机](#前端状态机)
12. [前端验收标准](#前端验收标准)

---

## 设计原则
- 明确状态：用户清楚连接状态、传输状态、错误信息。
- 低学习成本：无需文档即可上手。
- 与后端一一映射：前端状态可视化后端状态机。

## 前端形态
- 本地 Web UI（SPA），浏览器访问 `http://localhost:xxxx`。
- 后续可升级为 Tray / Tauri / Electron。
- 不采用复杂 UI 框架或原生桌面应用。

## 核心页面结构
### 首页 / Dashboard
```
┌──────────────────────────┐
│ AirPaste   ● Connected   │ ← 全局状态条
├──────────────────────────┤
│ 剪贴板状态               │
│  [文本] [图片] [文件]   │
│  最后更新时间            │
├──────────────────────────┤
│ 文件传输区               │
│  ↑ 发送文件              │
│  ↓ 接收文件              │
│  传输队列 + 进度条        │
├──────────────────────────┤
│ 最近事件 / 错误日志      │
└──────────────────────────┘
```

### 传输详情页
- 显示 Session ID、文件名、大小、Chunk 数量、已传输 bytes、速率、重试次数、错误码。

### 设置页
- 监听端口
- 保存目录
- 自动接收 / 需确认
- 剪贴板同步开关

## 前端状态模型
```ts
AppState {
  backend: { status, version, latency },
  clipboard: { type, updatedAt, source },
  transfers: { sessions: UploadSession[], activeCount },
  ui: { notifications[], modals }
}
```
- UI 状态必须来源于后端事件或接口。

## 错误设计
### 用户级错误
- 网络中断、文件占用、权限不足。
- Toast 提示 + 建议操作。

### 系统级错误
- ErrorCode、SessionID、时间戳。
- 可展开查看。

### Debug 级
- 原始错误栈、JSON 响应。
- 可复制诊断。

## 交互设计
- 禁止无反馈点击、进度跳变、错误闪现。
- 所有耗时操作显示状态。
- 所有失败显示原因。
- 中断操作可恢复或明确失败。

## 技术选型
- 框架：Vue 3 / React
- 状态管理：Pinia / Zustand
- 样式：纯 CSS / 少量 utility
- 通信：REST + WebSocket/SSE

## 开发顺序
1. 画状态图
2. 定义前端 State Schema
3. 对齐后端事件 & 接口
4. 先做 Dashboard
5. 后续优化 UI

## Dashboard 组件拆解
### 页面结构
```
<App>
 ├─ <GlobalStatusBar />
 ├─ <Dashboard>
 │   ├─ <ClipboardPanel />
 │   ├─ <TransferPanel />
 │   ├─ <EventLogPanel />
 ├─ <SettingsPage />
 └─ <GlobalNotifications />
</App>
```

### GlobalStatusBar
- 显示后端状态、版本、延迟。
- 状态变化有视觉反馈。

### ClipboardPanel
- 显示剪贴板内容和来源。
- 子组件：ClipboardTypeBadge、ClipboardPreview、ClipboardMeta。

### TransferPanel
- 子组件：SendFileButton、TransferQueue、TransferItem。
- TransferItem 显示 SessionID、文件名、大小、方向、状态、进度、速率、错误摘要。
- 状态映射：Created → 灰色、InProgress → 蓝色、Completed → 绿色、Failed → 红色。

### EventLogPanel
- 显示最近事件/错误，用户可理解。
- 每条事件可展开复制。

## 前端 API 接口清单
### GET /health
```json
{ "status": "ok", "version": "1.2.0", "uptime": 123456 }
```
### GET /clipboard
```json
{ "type": "text|image|file|empty", "updatedAt": "...", "source": "local|remote", "preview": "..." }
```
### POST /upload
```json
{ "sessionId": "uuid" }
```
### GET /transfers
```json
[{ "sessionId", "filename", "size", "direction", "status", "uploadedBytes", "totalBytes", "speed" }]
```
### GET /transfers/{id}
- 用于传输详情页。

### WebSocket / SSE /events
- clipboard.updated
- transfer.created
- transfer.progress
- transfer.completed
- transfer.failed

## 前端状态机
### Backend 状态机
```
INIT → CONNECTING → CONNECTED ── heartbeat fail → DISCONNECTED
                  │
                  └─ fatal error → ERROR
```

### TransferSession 状态机
```
CREATED → IN_PROGRESS → COMPLETED
                     ↘ FAILED → USER_ACK
```
- FAILED 必须人工确认。
- COMPLETED 可自动归档。

### UI 状态依赖
- UI = f(BackendState, TransferState)
- 不允许 UI 自主生成状态。

## 前端验收标准
### 功能验收
- 后端停止 → 前端 3 秒内感知
- 任意传输状态显示正确
- 多 session 不错乱
- 刷新页面后状态可恢复

### 状态透明性
- 所有耗时操作有明确状态
- 所有失败显示原因 + 时间
- 用户可说清楚系统当前状态

### 错误可诊断性
- 每个错误有 ErrorCode/SessionID
- 一键复制诊断信息
- 前端不吞错误

### 工程性要求
- 无魔法常量
- 所有状态集中管理
- UI 与 API 解耦
- 可独立 mock 后端

