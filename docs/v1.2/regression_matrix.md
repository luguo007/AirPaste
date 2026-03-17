# AirPaste v1.2 回归矩阵

## 核心功能回归项

| 功能 | 测试场景 | 预期结果 | 相关 Phase |
|------|---------|---------|-----------|
| 文本粘贴 | 正常创建文本 | 200/201，数据可见 | 全程验证 |
| 文件上传（单文件） | 分片上传正常文件 | 文件出现在列表，可下载 | 全程验证 |
| 文件下载 | GET /api/files/{id}/download | 200，正确文件内容 | 全程验证 |
| 文件删除 | DELETE /api/items/{id} | 204，列表消失 | 全程验证 |
| WebSocket | 增删后有推送 | WS 收到 item_created/item_deleted | 全程验证 |

## v1.2 新功能门禁

| 功能 | 测试场景 | 预期结果 | Phase |
|------|---------|---------|-------|
| 系统状态页 | GET /api/system/status | 200，字段完整 | Phase 1 |
| items 新字段 | GET /api/items 每条目 | extension/is_pinned/preview_supported 存在 | Phase 2 |
| 排序 | GET /api/items?sort_by=size | 大文件靠前 | Phase 2 |
| Pin | POST /api/items/{id}/pin | is_pinned=true，cleanup 跳过 | Phase 3 |
| Unpin | POST /api/items/{id}/unpin | TTL 恢复策略正确 | Phase 3 |
| TTL 调整 | POST /api/items/{id}/ttl | expires_at 变化 | Phase 3 |
| 预览：文本 | GET /api/items/{id}/preview（txt） | 返回文本内容 | Phase 4 |
| 预览：图片 | 同上（png） | 返回 image_url | Phase 4 |
| 预览：zip | 同上（zip） | 返回 entries 路径列表 | Phase 4 |
| 预览：不支持 | 同上（exe） | supported=false | Phase 4 |
| 目录上传 | 上传含子目录的目录 | 所有文件共享 batch_id | Phase 5 |
| 批次查询 | GET /api/batches/{batch_id} | 返回文件列表 | Phase 5 |

## Cleanup 回归（关键）

| 测试场景 | 预期结果 |
|---------|---------|
| 过期普通对象 | 被 cleanup 删除 |
| 过期 pinned 对象 | **不** 被删除 |
| 取消 pin 后的过期对象 | 再次进入 cleanup 范围 |

## 前端回归项

| 场景 | 预期 |
|------|------|
| 首页列表显示 | 无崩溃，有图标、大小、TTL |
| 普通文件 pinned badge 正确显示 | |
| 历史对象（缺新字段）显示正常 | 无 NaN、无 Invalid Date |
| 排序切换 | 列表重新排序正确 |
| 目录上传后聚合展示 | 显示一条 batch 条目，而非多条 |
