# AirPaste 前端技术实施方案（定稿）

## 1. 总目标

> **以最小前端复杂度，100% 映射后端真实行为，构建一个"不自作聪明"的前端实现。**

本方案为工程实施方案，所有步骤可执行、可中断、可验收。

---

## 2. 新对话启动检查清单

当开启新对话进行前端开发时，请按顺序加载以下文件：

| 序号 | 文件 | 说明 |
|------|------|------|
| 1 | `README.md` | 后端设计理念与约束 |
| 2 | `airpaste_frontend_design.md` | 前端设计文档（包含完整 API 规范） |
| 3 | `airpaste_frontend_implementation_plan.md` | 本文档（实施步骤） |
| 4 | `test/reports/test_walkthrough.md` | 后端测试结果（API 行为参考） |

**启动指令示例**：
```
请阅读以上文件，然后按照 implementation_plan 的阶段顺序开发前端。
当前阶段：[阶段 X]
```

---

## 3. 参考文档说明

### 优先级规则
1. **API 行为**：以 `airpaste_frontend_design.md` 中的 API 规范为准
2. **技术栈**：以 `airpaste_frontend_design.md` 中的技术决策为准
3. **开发步骤**：以本文档为准

### 允许的调整
- 如发现后端 API 存在实际问题，可反馈但需记录
- 目录结构可根据实际需要微调
- UI 样式可自由发挥

### 不允许的操作
- 在前端代码中"假设"后端行为
- 吞掉任何后端错误
- 伪造进度或状态

---

## 4. 阶段 1：前端工程骨架

### 目标
工程可启动，但不包含任何业务逻辑。

### 初始化命令
```bash
cd /home/lvguo/trae/AirPaste_v1.0
npm create vite@latest frontend -- --template react-ts
cd frontend
npm install
npm install zustand
```

### 目录结构
```
frontend/
├── src/
│   ├── api/           # 后端 API 映射（纯函数，无状态）
│   │   ├── health.ts
│   │   ├── items.ts
│   │   ├── upload.ts
│   │   └── files.ts
│   ├── ws/            # WebSocket 连接管理
│   │   └── client.ts
│   ├── store/         # Zustand 状态管理
│   │   └── index.ts
│   ├── types/         # TypeScript 类型定义
│   │   └── index.ts
│   ├── services/      # API → State 粘合层（业务逻辑）
│   │   ├── itemService.ts
│   │   └── uploadService.ts
│   ├── hooks/         # React 自定义 Hooks
│   │   └── usePolling.ts
│   ├── components/    # UI 组件
│   │   ├── ItemList.tsx
│   │   ├── ItemCard.tsx
│   │   ├── UploadButton.tsx
│   │   └── UploadProgress.tsx
│   ├── pages/         # 页面组件
│   │   └── Dashboard.tsx
│   ├── styles/        # 样式文件
│   │   └── index.css
│   ├── App.tsx
│   └── main.tsx
├── public/
├── index.html
├── package.json
├── tsconfig.json
└── vite.config.ts
```

### 验收标准
```bash
# 1. 项目能启动
npm run dev
# 浏览器访问 http://localhost:5173 显示页面

# 2. 无编译错误
npm run build
# 构建成功，无 TypeScript 错误
```

---

## 5. 阶段 2：类型定义

### 目标
定义所有 TypeScript 类型，与后端 API 对齐。

### 文件：`src/types/index.ts`
```typescript
// 条目类型
export type ItemType = 'text' | 'image' | 'file';
export type StorageType = 'memory' | 'disk';

export interface ClipboardItem {
  id: string;
  type: ItemType;
  title: string;
  size: number;
  mime_type: string;
  storage: StorageType;
  created_at: string;
  last_access_at: string;
  expires_at: string;
  content?: string;  // 仅创建文本时返回
}

// 上传会话
export interface UploadSession {
  upload_id: string;
  chunk_size: number;
  chunk_count: number;
}

// 上传任务（前端状态）
export type UploadStatus = 'idle' | 'uploading' | 'completed' | 'failed' | 'aborted';

export interface UploadTask {
  uploadId: string;
  filename: string;
  totalSize: number;
  chunkCount: number;
  completedChunks: number;
  status: UploadStatus;
  error?: string;
}

// WebSocket 事件
export type WSEventType = 'item_created' | 'item_deleted' | 'item_expired';

export interface WSEvent {
  type: WSEventType;
  data: { id: string };
}

// API 错误
export interface ApiError {
  error: string;
}
```

### 验收标准
- 类型定义与 `airpaste_frontend_design.md` 中的规范一致
- 无 `any` 类型

---

## 6. 阶段 3：API Client 层

### 目标
将后端 API 原样映射为前端函数，不包含状态逻辑。

### 示例：`src/api/items.ts`
```typescript
import type { ClipboardItem, ApiError } from '../types';

const BASE_URL = 'http://localhost:8080';

export async function getItems(): Promise<ClipboardItem[]> {
  const res = await fetch(`${BASE_URL}/api/items`);
  if (!res.ok) {
    const err: ApiError = await res.json();
    throw new Error(err.error);
  }
  return res.json();
}

export async function createTextItem(
  content: string, 
  ttl?: string
): Promise<ClipboardItem> {
  const res = await fetch(`${BASE_URL}/api/items`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ content, ttl }),
  });
  if (!res.ok) {
    const err: ApiError = await res.json();
    throw new Error(err.error);
  }
  return res.json();
}

export async function deleteItem(id: string): Promise<void> {
  const res = await fetch(`${BASE_URL}/api/items/${id}`, {
    method: 'DELETE',
  });
  if (res.status !== 204) {
    const err: ApiError = await res.json();
    throw new Error(err.error);
  }
}
```

### 验收标准
```bash
# 在浏览器控制台测试
import { getItems } from './api/items';
await getItems();  // 应返回数组，与 curl 结果一致
```

---

## 7. 阶段 4：状态管理（Zustand Store）

### 目标
创建全局状态，store 本身不包含异步逻辑。

### 文件：`src/store/index.ts`
```typescript
import { create } from 'zustand';
import type { ClipboardItem, UploadTask } from '../types';

interface AppState {
  // 条目列表
  items: ClipboardItem[];
  itemsLoading: boolean;
  setItems: (items: ClipboardItem[]) => void;
  setItemsLoading: (loading: boolean) => void;
  
  // 上传任务
  uploads: UploadTask[];
  addUpload: (task: UploadTask) => void;
  updateUpload: (uploadId: string, updates: Partial<UploadTask>) => void;
  removeUpload: (uploadId: string) => void;
  
  // 连接状态
  connected: boolean;
  setConnected: (connected: boolean) => void;
  
  // 通知
  error: string | null;
  setError: (error: string | null) => void;
}

export const useStore = create<AppState>((set) => ({
  items: [],
  itemsLoading: false,
  setItems: (items) => set({ items }),
  setItemsLoading: (loading) => set({ itemsLoading: loading }),
  
  uploads: [],
  addUpload: (task) => set((s) => ({ uploads: [...s.uploads, task] })),
  updateUpload: (uploadId, updates) => set((s) => ({
    uploads: s.uploads.map((u) => 
      u.uploadId === uploadId ? { ...u, ...updates } : u
    ),
  })),
  removeUpload: (uploadId) => set((s) => ({
    uploads: s.uploads.filter((u) => u.uploadId !== uploadId),
  })),
  
  connected: true,
  setConnected: (connected) => set({ connected }),
  
  error: null,
  setError: (error) => set({ error }),
}));
```

### 禁止事项
- 不在 store 中调用 fetch
- 不在 store 中处理 WebSocket
- store 只管理数据，不管理副作用

### 验收标准
```typescript
// 可在控制台手动测试
useStore.getState().setItems([{ id: 'test', ... }]);
console.log(useStore.getState().items); // 应该有数据
```

---

## 8. 阶段 5：Service 层（业务逻辑）

### 目标
这是唯一允许存在业务逻辑的位置：调用 API + 更新 Store。

### 示例：`src/services/itemService.ts`
```typescript
import * as api from '../api/items';
import { useStore } from '../store';

export async function fetchItems() {
  const { setItems, setItemsLoading, setError } = useStore.getState();
  
  setItemsLoading(true);
  try {
    const items = await api.getItems();
    setItems(items);
    setError(null);
  } catch (e) {
    setError(e instanceof Error ? e.message : '获取列表失败');
  } finally {
    setItemsLoading(false);
  }
}

export async function createItem(content: string, ttl?: string) {
  const { setError } = useStore.getState();
  
  try {
    await api.createTextItem(content, ttl);
    await fetchItems(); // 刷新列表
    return true;
  } catch (e) {
    setError(e instanceof Error ? e.message : '创建失败');
    return false;
  }
}
```

### 原则
- UI 组件不直接调用 API
- API 层不关心状态
- Service 是唯一桥梁

---

## 9. 阶段 6：上传状态机实现

### 状态流转
```
idle → uploading → completed
                 ↘ failed
                 ↘ aborted
```

### 关键约束
| 约束 | 说明 |
|------|------|
| Complete 只调用一次 | 后端调用后 session 立即销毁 |
| Abort 后冻结任务 | 不允许继续上传 |
| 进度基于分片数 | `progress = completedChunks / totalChunks * 100` |

### 验收标准
- 上传成功后，列表自动刷新
- 上传失败显示具体错误
- 429 错误显示"上传队列已满"

---

## 10. 阶段 7：WebSocket 接入

### 目标
接收后端事件，触发列表刷新。

### 文件：`src/ws/client.ts`
```typescript
import type { WSEvent } from '../types';
import { fetchItems } from '../services/itemService';
import { useStore } from '../store';

let ws: WebSocket | null = null;

export function connectWebSocket() {
  ws = new WebSocket('ws://localhost:8080/api/ws');
  
  ws.onopen = () => {
    useStore.getState().setConnected(true);
  };
  
  ws.onclose = () => {
    useStore.getState().setConnected(false);
    // 3 秒后重连
    setTimeout(connectWebSocket, 3000);
  };
  
  ws.onmessage = (event) => {
    const data: WSEvent = JSON.parse(event.data);
    if (['item_created', 'item_deleted', 'item_expired'].includes(data.type)) {
      fetchItems(); // 刷新列表
    }
  };
}

export function disconnectWebSocket() {
  ws?.close();
  ws = null;
}
```

### 验收标准
- WebSocket 断开后自动重连
- 其他客户端创建/删除条目，本地列表实时更新

---

## 11. 阶段 8：UI 组件

### 目标
UI 只是 State 的投影，不包含业务逻辑。

### 组件列表
| 组件 | 职责 |
|------|------|
| `Dashboard` | 主页面容器 |
| `ItemList` | 条目列表 |
| `ItemCard` | 单个条目卡片 |
| `UploadButton` | 上传文件按钮 |
| `UploadProgress` | 上传进度显示 |
| `TextInput` | 文本输入框 |
| `ErrorToast` | 错误提示 |

### 验收标准
- 使用 UI 可完整复现后端测试用例行为
- 所有错误都有明确提示

---

## 12. 最终验收清单

开发完成后，逐项检查：

- [ ] `npm run dev` 能正常启动
- [ ] `npm run build` 无错误
- [ ] 能创建文本条目
- [ ] 能查看条目列表
- [ ] 能删除条目
- [ ] 能上传文件（显示进度）
- [ ] 能下载文件（浏览器下载）
- [ ] 上传队列满时显示友好提示
- [ ] 网络断开有提示
- [ ] 页面刷新后状态清空（符合预期）
- [ ] 前端行为与后端测试 100% 一致

---

## 13. 版本记录

| 版本 | 日期 | 变更 |
|------|------|------|
| v1.0 | 2026-01-29 | 初始版本 |
| v1.1 | 2026-01-29 | 精简重复内容，增加代码示例和验收命令 |

---

**文档状态**：定稿  
**允许操作**：实现 / 验证 / 修复 bug  
**禁止操作**：重新设计后端语义
