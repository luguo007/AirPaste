# AirPaste v1.2 数据模型变更表

**方案：** 方案 A（复用现有上传接口）  
**策略：** 只新增字段，不删除/重命名旧字段

## ClipboardItem 字段变更

| 字段 | v1.0 状态 | v1.2 变更 | Breaking? | 说明 |
|------|-----------|-----------|-----------|------|
| `ID` | 已有 | 不变 | ✅ No | |
| `Type` | 已有(`text/image/file`) | 不变 | ✅ No | 保留 image 类型 |
| `Title` | 已有 | 不变 | ✅ No | 不改名为 name |
| `Content` | 已有 | 不变 | ✅ No | |
| `FilePath` | 已有 | 不变 | ✅ No | |
| `Size` | 已有(int64) | 不变 | ✅ No | JSON 串为 `size`，不改名 |
| `MIMEType` | 已有 | 不变 | ✅ No | |
| `Storage` | 已有(`memory/disk`) | 不变 | ✅ No | |
| `CreatedAt` | 已有 | 不变 | ✅ No | |
| `LastAccessAt` | 已有 | 不变 | ✅ No | `last_access_at` 不变 |
| `ExpiresAt` | 已有 | 不变 | ✅ No | |
| **`IsPinned`** | 无 | **新增 bool** | ✅ No | 默认 false |
| **`Extension`** | 无 | **新增 string** | ✅ No | 上传时从文件名解析，历史对象回退 "" |
| **`BatchID`** | 无 | **新增 string** | ✅ No | 普通对象为 "" |
| **`RelativePath`** | 无 | **新增 string** | ✅ No | 普通对象为 "" |
| **`BatchDisplayName`** | 无 | **新增 string** | ✅ No | 普通对象为 "" |

## UploadSession 字段变更

| 字段 | v1.2 变更 | 说明 |
|------|-----------|------|
| **`BatchID`** | 新增 string | 目录上传时由前端生成 UUID |
| **`BatchDisplayName`** | 新增 string | 目录名 |
| **`RelativePath`** | 新增 string | 文件相对路径 |

## 历史对象兼容策略

新增字段历史对象缺失时安全默认值：

| 字段 | 默认值 |
|------|--------|
| `IsPinned` | `false` |
| `Extension` | `""` |
| `BatchID` | `""` |
| `RelativePath` | `""` |
| `BatchDisplayName` | `""` |

> ⚠️ 历史对象缺失新字段时，系统不得 panic，必须有稳定兼容策略

## 目录上传方案 A 实施规则

1. 前端为同一目录上传生成一个 UUID 作为 `batch_id`
2. 每个子文件上传时，`POST /api/upload/init` 请求体附加可选字段：
   - `batch_id`: 共享 UUID
   - `batch_display_name`: 目录根名称
   - `relative_path`: 文件在目录中的相对路径
3. 普通上传不提供上述字段，行为与 v1.0 完全一致
4. `POST /api/upload/complete` 时，后端从 session 读出批次信息写入 item

## API 响应 ItemResponse 新增字段（JSON）

| JSON Key | 类型 | 历史缺失默认 |
|----------|------|-------------|
| `extension` | string | `""` |
| `is_pinned` | bool | `false` |
| `preview_supported` | bool | `false` |
| `batch_id` | string | `""` |
| `relative_path` | string | `""` |
| `batch_display_name` | string | `""` |

> `preview_supported` 不持久化，在响应组装时用与 preview_service 相同的判断函数派生
