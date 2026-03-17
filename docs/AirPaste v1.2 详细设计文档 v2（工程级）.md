AirPaste v1.2 详细设计文档 v2（工程级）

Project: AirPaste
Version: v1.2 Design v2
Document Type: Engineering Detailed Design
Audience: AI coding agents / Codex / Claude Code / GPT-based engineering agents / human reviewers
Priority: Clear semantics > Stable architecture > Low regression risk > Lightweight implementation

## 0. Document Purpose

本文档不是产品介绍文档，而是 **工程实现前的详细设计定义**。
它服务于以下目标：

- 为 AI 开发代理提供 **明确、可判断、低歧义** 的实现边界。
- 为审核代理提供 **结构级审查依据**，避免"代码跑了就算完成"。
- 为后续实施契约、API 文档、数据结构变更表、回归矩阵提供统一设计真相源。
- 保证 v1.2 在新增功能后，仍然维持 AirPaste 当前项目定位：
  - 单机 / 局域网 / 自部署
  - 轻量工具
  - 非数据库驱动
  - TTL 为普通对象生命周期核心
  - 允许重启丢失运行态对象
  - 稳定优先于炫技

## 1. v1.2 Scope

v1.2 目标不是"重做系统"，而是在当前 AirPaste 基线之上做 **可控增量演进**。

本期范围包含：

- 系统状态页（System Status）
- 文件图标增强
- 列表排序增强
- 单文件置顶（Pin）
- 单文件 TTL 动态调整
- 轻量预览
- 目录上传 + 批次展示

本期不做：

- 多用户 / 权限系统
- 数据库持久化
- 跨重启 pinned 保留
- 完整文件管理器 / 文件系统树
- Office / PDF / 视频深度解析
- 重型媒体/文档预览引擎
- 脱离现有 items 模型的第二套主对象模型

## 2. Current Baseline Understanding

### 2.1 当前系统定位

AirPaste 当前是一个 LAN 内个人使用的共享工具。
用户通过 Web UI 粘贴文本或上传文件，后端保存对象，前端展示对象列表，用户可下载或删除对象。

系统的关键基线：

- 普通对象有 TTL
- TTL 决定过期清理
- 上传流程已存在
- 列表主视图已存在
- 前端主交互为单页列表式界面
- 系统允许重启后丢失运行态对象
- 项目强调轻量、直观、可部署

### 2.2 当前架构哲学

v1.2 必须承接而不是推翻当前哲学：

- **单真相源**
  - 列表主真相源仍然是后端 items 集合。
- **弱状态系统**
  - 不引入复杂持久化状态机。
- **前端展示层不做业务真相**
  - 前端不应该"猜测" TTL、配额、服务端状态。
- **新增功能围绕现有链路扩展**
  - 不平行新造一整套上传、对象、预览、目录管理系统。

## 3. Design Principles

### 3.1 Principle-01: Preserve Core Semantics

普通对象生命周期仍由 TTL / expires_at 控制。
任何新增功能都不得模糊这一点。

### 3.2 Principle-02: Pinned Is a Cleanup Exemption, Not Persistence

置顶只是 cleanup 豁免，不是永久存储语义。
它不引入跨重启保留，不引入独立持久化子系统。

### 3.3 Principle-03: Folder Upload Is Batch Aggregation

目录上传不是完整目录树建模。
它的产品语义是：一组文件共享 batch_id，并保留 relative_path，前端按批次聚合展示。

### 3.4 Principle-04: Preview Is Auxiliary

预览是附属能力。
它可以失败，可以不支持，但不能阻断下载、删除、列表显示。

### 3.5 Principle-05: Real Values Come From Backend

系统状态页、TTL、排序字段、preview support、batch metadata 都必须来自后端真值。

### 3.6 Principle-06: AI Agents Must Be Able to Audit

所有结构必须清晰到能让另一个 AI agent 或人类 reviewer 直接判断对错，而不是靠"理解上下文"。

## 4. Feature Map

v1.2 需求可以拆成 3 条主线：

### 4.1 观察性增强

- 系统状态页
- 配额
- 使用量
- 配置展示

### 4.2 列表管理增强

- 图标
- 排序
- 置顶
- TTL 调整

### 4.3 内容理解增强

- 轻量预览
- 目录上传
- 批次内部清单展示

这 3 条线的风险不同：

| 主线 | 风险 | 原因 |
|------|------|------|
| 观察性增强 | 低 | 基本只读 |
| 列表管理增强 | 中 | 涉及生命周期与排序 |
| 内容理解增强 | 中高 | 涉及预览与目录语义扩展 |

因此实现顺序必须是：

1. 系统状态页
2. 条目元数据与排序
3. Pin + TTL
4. Preview
5. Folder Batch

## 5. Detailed Functional Design

### 5.1 系统状态页（System Status）

#### 5.1.1 功能目标

新增一个顶层标签页，显示系统当前运行配置与使用情况。
它是"读状态"的，不是"改配置"的。

#### 5.1.2 UI 目标

用户进入该标签后，能快速看到：

- 当前内存使用 / 上限
- 当前磁盘使用 / 上限
- 当前条目数量
- 文件条目数量 / 文本条目数量
- pinned 条目数量
- 批次数量
- 默认 TTL
- cleanup 间隔
- 上传分片大小
- 上传 session TTL
- 最大并发上传数
- 大文件阈值
- 服务启动时间
- 当前服务时间

#### 5.1.3 交互规则

- 进入标签时请求一次状态接口
- 支持手动刷新
- 支持错误态重试
- 不做实时秒级刷新
- 页面切换不应破坏主列表当前状态

#### 5.1.4 数据真相源

全部字段由后端统一接口返回。
前端不得写死默认值。

#### 5.1.5 非目标

- 本页不支持直接编辑配置
- 不支持图表
- 不支持历史趋势分析
- 不支持诊断日志查看

### 5.2 文件图标增强（File Icon Mapping）

#### 5.2.1 功能目标

在文件条目左侧显示更符合文件类型的图标，而不是统一图标。

#### 5.2.2 设计约束

图标只影响展示，不影响文件内容、下载、存储、类型判断逻辑。

#### 5.2.3 图标分类建议

至少支持以下类别：

- text
- markdown
- json
- yaml/yml
- toml
- ini
- log
- csv
- tsv
- image
- pdf
- zip
- tar/gz/tgz
- folder batch
- unknown

#### 5.2.4 决策

图标映射主要在前端完成。
后端负责提供：

- extension
- mime_type

前端用这些字段做展示回退策略：

1. 优先 extension
2. 次选 mime_type
3. 最后 unknown

#### 5.2.5 非目标

- 不使用真实 OS 图标提取
- 不做品牌级图标差异
- 不动态下载图标资源

### 5.3 列表排序增强（Sorting）

#### 5.3.1 功能目标

文件列表支持按明确规则排序，使用户更容易看到最重要、最紧急、最大的对象。

#### 5.3.2 默认排序规则

统一默认排序：

```
is_pinned desc
-> ttl_remaining asc
-> size_bytes desc
-> created_at desc
```

解释：

- pinned 永远优先
- 非 pinned 中，越快过期的越靠前
- TTL 相同则大文件优先
- 再相同则新对象优先

#### 5.3.3 用户可选排序项

前端提供排序切换入口，至少支持：

- 生存时间（TTL Remaining）
- 文件大小（Size）
- 创建时间（Created Time）

但即便切换排序，pinned 仍然优先于普通对象。

#### 5.3.4 后端职责

后端负责主排序真相。
前端不应长期维持一套与后端分叉的排序规则。

#### 5.3.5 特殊值处理

- pinned 条目 TTL 显示特殊文案，不参与普通 TTL 可视化
- 无大小文件显示 0 B 或等价规范值
- 历史对象缺少字段时按安全默认值参与排序

#### 5.3.6 非目标

- 不做拖拽排序
- 不做用户自定义多字段排序 DSL
- 不做服务端持久保存用户排序偏好

### 5.4 单文件置顶（Pin）

#### 5.4.1 功能目标

用户可将某个条目标记为置顶。
置顶对象始终显示在列表最上方，并跳过 TTL cleanup。

#### 5.4.2 核心语义

Pinned 的正式定义：

- is_pinned=true
- cleanup 扫描时跳过该对象
- 列表排序时总在普通对象之前
- 不自动跨重启保留
- 不改变项目"允许重启丢失"的基本定位

#### 5.4.3 为什么不等于永久文件

因为项目当前不是数据库型持久对象系统。
如果把 pinned 定义成真正永久，会引入与当前系统定位冲突的新承诺。

#### 5.4.4 expires_at 语义

Pinned 时不要求清空 expires_at。
推荐保留该字段，原因：

- 降低数据模型破坏
- 取消 pinned 时可基于原值恢复
- 减少未定义状态

#### 5.4.5 取消置顶语义

取消置顶后回到普通 TTL 规则。
恢复策略明确为：

- 若原 expires_at > now，保留原值
- 若原 expires_at <= now，重算为 now + default_ttl

#### 5.4.6 UI 设计

列表项增加：

- Pin / Unpin 按钮
- Pinned badge
- 视觉高亮但不喧宾夺主

#### 5.4.7 非目标

- 不支持批量置顶
- 不支持 pinned 分组页面
- 不支持 pinned 标签搜索

### 5.5 TTL 动态调整

#### 5.5.1 功能目标

用户可直接修改单个对象的剩余生存时间。

#### 5.5.2 正式定义

此功能调整的是 TTL / expires_at，不是 created_at。
created_at 语义保持真实创建时间，不得伪造。

#### 5.5.3 输入模型

用户通过前端输入新的 TTL 小时数，例如：

- 1h
- 6h
- 24h
- 48h
- 自定义整数小时

#### 5.5.4 后端行为

收到新 TTL 后：

```
expires_at = now + ttl_hours
```

若条目为 pinned：

- 允许修改 expires_at 记录值
- 但 cleanup 仍以 is_pinned 为优先，不删除该对象

#### 5.5.5 UI 设计

- 列表项操作区新增 Adjust TTL
- 弹窗展示当前 TTL / 当前剩余时间
- 用户输入后提交
- 成功后局部刷新

#### 5.5.6 校验规则

必须有硬校验：

- ttl_hours > 0
- 必须是 number
- 必须低于系统允许上限
- 非法值返回 400

#### 5.5.7 非目标

- 不支持分钟级精细编辑
- 不支持 cron/定时延长策略
- 不支持"永不过期"普通对象

### 5.6 轻量预览（Preview）

#### 5.6.1 功能目标

当鼠标移动到条目上时，尽量展示该对象的轻量预览，帮助用户快速识别内容，而不需要先下载。

#### 5.6.2 触发方式

- 鼠标 hover 延迟触发
- 不是点击打开详情页
- 不是列表加载时预取全部预览

#### 5.6.3 支持类型

**A. 文本类**

- txt
- md
- json
- yaml / yml
- toml
- ini
- log
- csv
- tsv

**B. 图片类**

- png
- jpg
- jpeg
- gif
- webp

**C. 压缩包类**

- zip
- tar.gz / tgz（可按实现成本降级）

**D. 目录批次类**

- batch folder preview

#### 5.6.4 各类预览语义

**文本预览**

返回前 N 字节或前 N 行原始文本。
保留换行，允许截断。

**CSV / TSV**

本质仍按文本处理。
重点是让用户看到"列结构感"，而不是复杂表格渲染。

**日志文件**

按统一文本策略，不单独引入尾读复杂逻辑，除非文档与实现都明确。

**配置文件**

保留缩进与原始结构，不解析、不高亮。

**图片**

显示小型 hover 预览图。
优先复用已有下载 URL，而不是新造缩略图系统。

**压缩包**

只显示内部路径列表摘要。
不预览内部文件内容，不解压成长期资源。

#### 5.6.5 预览返回结构

预览必须走统一响应 envelope：

- preview_type
- supported
- truncated
- content / image_url / entries
- reason
- content_type
- size_bytes

#### 5.6.6 前端交互规则

- hover 达到阈值才请求
- 快速扫过不触发风暴
- 同条目短时间重复 hover 优先用缓存
- 预览浮层不得遮挡主要操作到无法使用

#### 5.6.7 失败处理

若不支持预览：

- 返回明确 unsupported
- UI 显示"预览不支持"或等价文案
- 不能影响下载/删除

#### 5.6.8 非目标

- 不做 Office 文档预览
- 不做 PDF 页面渲染
- 不做视频/音频播放
- 不做语法高亮编辑器型预览
- 不做全文搜索
- 不做服务器缩略图管线

### 5.7 目录上传 + 批次展示（Folder Upload as Batch）

#### 5.7.1 功能目标

支持用户直接上传一个本地目录。
系统在展示层把它看成一个"批次对象"，并能查看内部文件清单。

#### 5.7.2 正式语义

目录上传不是目录树对象系统。
它的正式定义是：

- 浏览器递归选取目录内文件
- 每个子文件仍作为文件条目上传
- 所有子文件共享同一个 batch_id
- 每个子文件保留自己的 relative_path
- 前端列表将这组对象聚合成一个"目录批次条目"

#### 5.7.3 为什么不用真实目录树建模

因为真实目录树建模会带来：

- 新的持久对象模型
- 新的删除/恢复语义
- 新的遍历/下载/冲突策略
- 明显超出 v1.2 轻量范围

#### 5.7.4 数据设计

每个目录上传子文件新增字段：

- batch_id
- relative_path
- batch_display_name

#### 5.7.5 列表展示设计

主列表中目录批次显示为一个聚合条目，展示：

- 目录名
- 文件数
- 总大小
- 创建时间
- TTL / pinned 状态
- 悬停预览入口

#### 5.7.6 批次详情接口

后端新增 GET /api/batches/{batch_id}，返回：

- batch 基本信息
- 子文件列表
- 可截断的 entries

#### 5.7.7 上传实现策略

目录上传必须尽量复用现有上传主链路。
允许两种实现之一：

**方案 A：复用原有上传接口**

每个子文件附加 batch metadata。

**方案 B：新增轻量 init 接口**

先拿 batch_id，再按已有上传逻辑上传每个文件。

但无论选哪种，最终系统中都不能形成第二套完全独立上传引擎。

#### 5.7.8 批次失败状态

目录上传可能出现：

- 全部成功
- 部分失败
- 全部失败

这三种状态必须可判断，前端有清晰反馈。

#### 5.7.9 非目标

- 不做目录树展开浏览器
- 不做文件夹内全文检索
- 不做批次级复杂权限
- 不做"下载整个目录为 zip"作为 v1.2 必做项

## 6. Data Model Design

### 6.1 Item Model Evolution

v1.2 不应创建新的主模型，而是在现有 item model 基础上演化。

新增或规范化字段如下：

- size_bytes
- extension
- mime_type
- is_pinned
- ttl_remaining_seconds   (可派生)
- preview_supported       (可派生)
- batch_id
- relative_path
- batch_display_name

### 6.2 Field Semantics

**size_bytes**

真实文件大小。
历史对象缺失时可回退为 0。

**extension**

文件扩展名，仅用于展示和轻量预览路由判断。
缺失不应引发异常。

**mime_type**

内容类型。
可由上传时或读取时推导。

**is_pinned**

对象是否处于 cleanup 豁免状态。
默认 false。

**ttl_remaining_seconds**

建议作为查询时派生值，而不是持久真相源。

**preview_supported**

可作为派生值，也可在响应组装时推导。

**batch_id**

目录上传批次号。
为空表示普通对象。

**relative_path**

目录上传对象在原目录中的相对路径。
普通对象为空。

**batch_display_name**

目录批次显示名，例如目录根名称。

### 6.3 Backward Compatibility

历史对象缺失新增字段时，系统必须有稳定兼容策略：

| 字段 | 历史缺失默认值 |
|------|----------------|
| size_bytes | 0 |
| extension | "" |
| mime_type | application/octet-stream |
| is_pinned | false |
| preview_supported | false |
| batch_id | "" |
| relative_path | "" |
| batch_display_name | "" |

不得因为旧对象缺字段而 panic。

## 7. API Design

### 7.1 API Overview

v1.2 新增或增强以下接口：

- GET /api/system/status
- GET /api/items 增强字段与排序参数
- POST /api/items/{id}/pin
- POST /api/items/{id}/unpin
- POST /api/items/{id}/ttl
- GET /api/items/{id}/preview
- GET /api/batches/{batch_id}
- 目录上传元数据扩展接口或复用现有上传接口

### 7.2 GET /api/system/status

**目的**

为系统状态页提供统一数据来源。

**关键要求**

- 必须稳定 JSON
- 必须全部来自后端真值
- 不得前端推断

**数据范围**

- 配额
- 使用量
- 条目数
- TTL 配置
- 上传配置
- 服务时间

### 7.3 GET /api/items

**增强点**

每个条目统一补充：

- size_bytes
- extension
- mime_type
- is_pinned
- ttl_remaining_seconds
- preview_supported
- batch_id
- relative_path

**排序参数**

- sort_by
- sort_order

**设计要求**

即便用户选择其他排序项，is_pinned desc 仍必须优先。

### 7.4 POST /api/items/{id}/pin

**行为**

将对象置为 pinned。

**关键要求**

- 不清空 expires_at
- 不制造永久化语义
- pin 后列表顺序立即可反映变化

### 7.5 POST /api/items/{id}/unpin

**行为**

取消 pinned 状态。

**关键要求**

必须执行明确定义的 TTL 恢复策略，不得留给前端猜测。

### 7.6 POST /api/items/{id}/ttl

**行为**

更新对象 TTL。

**关键要求**

- 修改的是 expires_at
- 不是 created_at
- 非法 TTL 必须 400

### 7.7 GET /api/items/{id}/preview

**行为**

返回轻量预览结果。

**设计要求**

- 统一 envelope
- 不做大数据量正文回传
- 不作为下载接口替代

### 7.8 GET /api/batches/{batch_id}

**行为**

返回目录批次详情与内部清单。

**设计要求**

- 批次信息可核验
- 文件列表稳定排序
- 可截断返回

## 8. Frontend Design

### 8.1 Frontend Architecture Strategy

v1.2 前端实现必须遵循：

- API 请求集中管理
- 组件负责展示，不承担业务真相
- 新能力尽量在现有页面结构上增量扩展
- 不为了局部功能重写全局状态模型

### 8.2 Main Navigation

顶部标签建议为：

- 粘贴文本
- 上传文件
- 系统状态

若目录上传使用同一上传入口，则无需新增单独顶层标签。

### 8.3 TransferItem Evolution

现有列表项建议扩展为以下区域：

**左侧**

- 文件图标 / 批次图标

**中部**

- 文件名 / 批次名
- 大小
- 创建时间
- TTL / pinned 状态
- 额外标签：Pinned / Folder Batch

**右侧**

- Download
- Delete
- Pin / Unpin
- Adjust TTL

### 8.4 SystemStatusTab Layout

建议用卡片分组：

**Resource Usage**

- Memory
- Disk

**Object Statistics**

- Items
- Text Items
- File Items
- Pinned Items
- Batch Items

**Lifecycle**

- Default TTL
- Cleanup Interval

**Upload Limits**

- Chunk Size
- Session TTL
- Max Parallel Uploads
- Large File Threshold

**Runtime**

- Server Started At
- Server Now

### 8.5 Sorting UI

建议为轻量下拉选择器或 segmented control。
不建议使用复杂多条件弹窗。

文案可用：

- 按生存时间
- 按文件大小
- 按创建时间

页面上应有当前排序状态可见性。

### 8.6 Pin / TTL UI

**Pin**

- 图钉按钮
- 已置顶时高亮
- hover 提示清晰说明："置顶对象跳过 TTL 清理，重启后仍可能消失"

**TTL**

- Modal
- 显示当前过期时间与剩余时间
- 预设快捷按钮 + 自定义输入

### 8.7 Preview UI

**展示方式**

建议使用 Popover / Hover Card，不做全屏弹窗。

**文本**

- pre-wrap
- 限高滚动
- 截断提示

**图片**

- 小尺寸 hover 预览

**压缩包**

- 路径列表
- 限长
- 截断提示

**不支持**

- 显示统一 fallback 文案

### 8.8 Folder Batch UI

目录上传后主列表显示一条聚合项：

- 文件夹图标
- 目录名
- 文件总数
- 总大小
- TTL / pinned
- hover 可查看内部路径前若干条

不建议 v1.2 做成可展开树。

## 9. Backend Design

### 9.1 Backend Architecture Strategy

后端应在现有结构上增加：

- system_status_service
- item metadata enrich path
- pin / unpin / ttl mutation handlers
- preview service
- batch aggregation query

设计重点不是"多写几个接口"，而是保持语义集中、逻辑收敛。

### 9.2 Service Layer Responsibilities

**system_status_service**

聚合系统状态数据。

**item_enricher**

为 items list 增加前端所需派生字段。

**lifecycle_service**

处理 pin / unpin / ttl 相关规则。

**preview_service**

统一处理 preview dispatch。

**batch_service**

提供批次摘要与明细。

### 9.3 Cleanup Logic Update

cleanup 逻辑必须改为：

```
for each item:
  if item.is_pinned == true:
      skip
  else if item.expires_at <= now:
      delete
```

这条规则必须明确写进实现与测试。

### 9.4 Preview Dispatch Strategy

推荐按类型分发：

- text preview
- image preview
- archive listing preview
- unsupported preview

不要做"万能 preview handler + 一堆隐藏分支"的黑盒。

### 9.5 Batch Aggregation Strategy

batch 不应作为独立底层对象持久化真相源。
推荐做法：

- 子文件对象保存 batch_id
- 查询时按 batch_id 聚合
- 统计值从子文件集合推导

这样更稳，也更符合轻量原则。

## 10. State and Lifecycle Design

### 10.1 Normal Item Lifecycle

```
created
-> active
-> ttl counting
-> expired
-> cleanup deleted
```

### 10.2 Pinned Item Lifecycle

```
created
-> active
-> pinned
-> ttl may still be editable
-> cleanup skipped
-> unpin
-> back to normal ttl lifecycle
```

### 10.3 Folder Batch Lifecycle

```
directory selected
-> files enumerated
-> batch_id assigned
-> child files uploaded
-> batch displayed
-> batch queried
```

## 11. Error Handling Design

### 11.1 Error Philosophy

错误必须清晰、可判断、可回退。
不能因为是"轻量工具"就放弃错误模型。

### 11.2 Frontend Error Classes

- 网络失败
- 参数非法
- 预览不支持
- 批次查询失败
- pin/ttl 操作失败

### 11.3 Backend Error Classes

- ITEM_NOT_FOUND
- BATCH_NOT_FOUND
- INVALID_TTL
- INVALID_SORT_BY
- INVALID_SORT_ORDER
- INTERNAL_ERROR

### 11.4 Error Isolation

- 预览失败只影响预览
- 状态页失败只影响状态页
- batch 查询失败只影响 batch hover
- 不允许一个附属功能失败导致主列表 unusable

## 12. Performance Design

### 12.1 System Status

状态页不需要高频轮询。
手动刷新 + 进入页面加载即可。

### 12.2 Sorting

排序主真相放后端，避免前后端长期分叉。
若前端局部优化，也必须不偏离后端返回顺序。

### 12.3 Preview

必须控制：

- hover delay
- 请求去抖
- 小缓存
- 截断读取

### 12.4 Batch Query

大目录批次返回时必须允许截断，避免一次返回无限清单。

## 13. Security and Safety Boundaries

### 13.1 目录上传边界

只保留相对路径。
不得信任浏览器传入路径做服务器绝对路径写入。

### 13.2 Preview 边界

preview 只做轻量读取。
不得因预览需求打破当前文件存储安全边界。

### 13.3 Archive Listing 边界

压缩包预览只做清单摘要。
不得为此引入长期解压目录污染磁盘。

## 14. Regression Focus Areas

v1.2 重点回归区域：

- 普通上传是否被目录上传改坏
- cleanup 是否被 pin 逻辑污染
- 列表主接口字段变更是否导致前端崩溃
- preview 是否引发请求风暴
- 默认排序是否偏离契约
- 历史对象是否因缺新字段崩溃

## 15. Non-Goals Clarification

下面这些看起来"顺手可以做"，但 v1.2 明确不做：

- 设置页中直接编辑系统配置
- pinned 永久保存
- 目录树展开浏览
- 批量 pin / 批量 TTL 编辑
- 多标签复杂筛选器
- 文本搜索
- 全文检索
- 文件内容 diff
- 在线编辑
- 媒体播放
- PDF 渲染
- Office 预览
- 数据库存储迁移

## 16. Review Checklist

### 16.1 Architecture Review

- 是否仍以 items 为主模型
- 是否仍以 TTL 为普通对象生命周期真相源
- 是否把 pinned 做成 cleanup 豁免而非永久存储
- 是否把 folder upload 实现成 batch aggregation 而不是目录树系统

### 16.2 API Review

- 是否新增字段稳定
- 是否错误码明确
- 是否响应结构可预测
- 是否前后端文档一致

### 16.3 Frontend Review

- 是否有统一 API 层
- 是否 hover 请求受控
- 是否状态页不写死默认值
- 是否 TransferItem 未被破坏

### 16.4 Backend Review

- cleanup 是否正确
- preview 是否轻量
- batch 聚合是否可验证
- 历史对象兼容是否健壮

## 17. Design Decision Log

**DD-01**

TTL 调整只修改 expires_at，不修改 created_at。

原因：

- created_at 必须保持真实语义
- 否则排序与历史解释会污染

**DD-02**

Pinned 是 cleanup 豁免，不是永久对象。

原因：

- 保持项目轻量定位
- 不引入跨重启持久化承诺

**DD-03**

目录上传采用 batch aggregation。

原因：

- 满足用户使用场景
- 避免过重目录树建模

**DD-04**

Preview 只做轻量预览。

原因：

- 不让附属功能吞噬项目复杂度
- 不让 AI 实现时越界

**DD-05**

系统状态页只读，不可写。

原因：

- 将"观察"与"配置修改"分离
- 降低错误面

## 18. Recommended File/Module Changes

以下不是强制具体路径，但建议保持结构清晰。

### Backend

```
internal/
  service/
    system_status_service.go
    lifecycle_service.go
    preview_service.go
    batch_service.go
  http/
    handlers/
      system_status_handler.go
      item_pin_handler.go
      item_ttl_handler.go
      preview_handler.go
      batch_handler.go
```

### Frontend

```
src/
  api/
    system.ts
    items.ts
    preview.ts
    batches.ts
  components/
    SystemStatusTab.tsx
    TransferItem.tsx
    PreviewPopover.tsx
    TTLModal.tsx
    SortDropdown.tsx
    FolderBatchItem.tsx
  utils/
    iconMap.ts
```

## 19. Definition of Design Complete

本详细设计文档只有在以下条件满足时，才能视为"设计完成"：

- 每个功能都有明确语义，不存在关键歧义。
- 所有核心边界都已写明：TTL、pinned、preview、batch。
- API、前端、后端、状态、错误、性能、兼容性均已覆盖。
- 另一位 AI agent 可以直接基于此文档进入实施，而不需要再次追问功能定义。
- 审核代理可以仅根据本设计文档判断实现是否偏航。

## 20. Handoff Instruction for Next AI Agent

你如果是下一位开发 AI agent，必须按以下顺序行动：

1. 先读本设计文档。
2. 再读实施契约文档。
3. 先核对系统不变量。
4. 再查看代码现状与本文档是否冲突。
5. 任何新增设计决策都必须先落盘，再编码。
6. 禁止顺手扩需求。
7. 禁止跳过 batch / preview / pinned 的正式语义检查。
8. 若设计与代码冲突，先标记冲突点，不得私自改语义。

---

## 21. AirPaste v1.2 决策修订补丁（Decision Patch）

**Version:** v1.2  
**Purpose:** 修正 v1.2 文档中的未决设计点，消除实施歧义  
**Scope:** API 协议、字段命名、目录上传、Pin/TTL 语义、排序规则

> ⚠️ **本补丁一旦加入文档体系，其内容优先级高于旧文档描述。AI 实现者必须遵守此补丁。**
>
> **优先级：Decision Patch > Implementation Contract > Detailed Design**

---

### 21.1 API Response Envelope 决策

#### GET /api/items 保持裸数组

**决策：** `GET /api/items` 继续返回裸数组。

不采用：

```json
{ "items": [...] }
```

而是保持：

```json
[ {...}, {...} ]
```

**原因：**
- 当前 v1.0 前端已按裸数组消费
- 改为 envelope 会造成 Breaking Change
- v1.2 目标是功能增强而非 API 重构

**实施规则：**
- ✅ 允许：在 item 内新增字段
- ❌ 禁止：修改顶层返回结构；引入 `{ "items": [...] }` 包装

---

### 21.2 字段命名兼容策略

#### v1.2 不进行全局字段重命名

为避免破坏现有 API，以下字段**保持 v1.0 名称**：

| 字段 | 状态 |
|------|------|
| `title` | 保留 |
| `size` | 保留 |
| `type` | 保留 |
| `storage` | 保留 |
| `last_access_at` | 保留 |
| `content` | 保留 |

**不执行以下变更：**
- `title` → `name`
- `size` → `size_bytes`
- `content` → `text_content`

**新字段策略：** v1.2 只允许**新增字段**，不替换旧字段。

新增字段包括：
- `is_pinned`
- `extension`
- `batch_id`
- `relative_path`
- `batch_display_name`
- `preview_supported`

---

### 21.3 ItemType 兼容策略

#### 保留 image 类型

v1.2 的 `type` 字段允许：`text` | `image` | `file`

**不执行：** `image` → `file`

**原因：** v1.0 已存在 `image` 类型，删除会导致前端识别错误。

---

### 21.4 错误响应格式

#### v1.2 不升级结构化错误对象

保持现有格式：

```json
{ "error": "item not found" }
```

不采用：

```json
{ "error": { "code": "...", "message": "..." } }
```

**原因：** 当前前端 `ApiError` 类型为 `{ error: string }`，升级结构化错误会产生 Breaking Change。

**未来升级策略：** 结构化错误码可在 v2.0 再进行统一迁移。

---

### 21.5 目录上传实现方案

#### 选择方案 A

复用现有上传流程：`POST /api/upload/init` → `POST /api/upload/chunk` → `POST /api/upload/complete`

在 `upload/init` 请求体中新增**可选字段**：

```json
{
  "filename": "main.go",
  "size": 2048,
  "mime_type": "text/x-go",
  "batch_id": "uuid",
  "batch_display_name": "folder_name",
  "relative_path": "src/main.go"
}
```

| 字段 | 说明 |
|------|------|
| `batch_id` | 同一目录上传共享，由前端生成 UUID |
| `batch_display_name` | 目录名 |
| `relative_path` | 文件相对路径 |

**普通上传：** 若未提供上述字段，按普通文件上传处理。

---

### 21.6 批次 Pin 行为

#### v1.2 不提供批次 Pin API

不新增：
- `POST /api/batches/{batch_id}/pin`
- `POST /api/batches/{batch_id}/unpin`

**BatchSummaryModel 中的 `is_pinned`：** 该字段仅用于聚合展示。

计算规则：
```
batch.is_pinned = 所有子文件 is_pinned=true
```

---

### 21.7 Pinned 对象 TTL 展示规则

#### Pinned 条目 TTL 不显示倒计时

**服务端行为：** 对 `is_pinned=true` 的条目，响应中 `ttl_remaining_seconds = null`

**前端展示：** 显示 `Pinned / No TTL Cleanup`，不显示倒计时。

`expires_at` 字段可以保留记录值，但 UI 不用于倒计时。

---

### 21.8 TTL 剩余时间计算策略

#### 前端自行计算 TTL

普通对象 TTL 由前端计算：

```typescript
const ttl_remaining_ms = new Date(item.expires_at).getTime() - Date.now();
```

**不依赖 `ttl_remaining_seconds`**

**原因：**
- `GET /api/items` 未提供 `server_now`
- 项目为 LAN 场景，客户端/服务端时钟漂移可忽略

---

### 21.9 Cleanup 生命周期修正

#### Cleanup 必须感知 is_pinned

**原逻辑：**

```go
if item.ExpiresAt.Before(now) {
    delete(item)
}
```

**修改为：**

```go
if !item.IsPinned && item.ExpiresAt.Before(now) {
    delete(item)
}
```

> ⚠️ **这是 v1.2 最高优先级改动。** 必须添加测试：*Pinned items are never deleted by TTL cleanup*

---

### 21.10 批次删除语义

#### v1.2 不提供批次删除 API

不新增：`DELETE /api/batches/{batch_id}`

**删除行为：** 用户逐个删除子文件。当批次内文件全部删除后，batch 自动消失（聚合查询返回空）。

---

### 21.11 排序默认方向

明确每个排序字段的默认方向：

| 字段 | 默认排序 |
|------|----------|
| `ttl_remaining` | `asc`（越快过期越靠前） |
| `size` | `desc`（越大越靠前） |
| `created_at` | `desc`（越新越靠前） |

**排序优先级：** 无论用户选什么排序，`is_pinned desc` 永远优先。

---

### 21.12 extension 字段推导策略

- `extension` 在**上传时**从文件名解析并存储（例：`README.md` → `md`）
- 历史对象（缺失该字段）：在响应组装时 fallback 推导，推导失败返回 `""`

---

### 21.13 preview_supported 字段

- 该字段**不持久化**
- 在 `GET /api/items` 响应组装时派生
- 判定逻辑必须与 `preview_service` 使用**同一函数**，避免展示与实际预览行为不一致

---

### 21.14 Phase 0 新增准备任务

在正式开发前必须完成：

- **Task 1**：编写字段映射表（v1.0 → v1.2），逐一标注 Breaking / Non-Breaking
- **Task 2**：落盘目录上传方案 A 到 `docs/v1.2/data_model_changes.md`
- **Task 3**：更新 cleanup 生命周期测试（覆盖 pinned 豁免场景）
- **Task 4**：确认 `GET /api/items` 裸数组契约并同步到 `docs/v1.2/api_schema.md`
