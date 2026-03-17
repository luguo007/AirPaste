# AirPaste v1.2 实施契约 v2（工程级）

**Project:** AirPaste  
**Version:** v1.2 Contract v2  
**Document Type:** Engineering Implementation Contract  
**Audience:** AI coding agents / Codex / Claude Code / GPT-based engineering agents / human reviewers  
**Execution Priority:** Invariants > Forbidden Moves > Validation Gates > Implementation Steps > Tests

---

## 1️⃣ Implementation Steps（实施步骤）

### Phase 0:

#### Step 0.1:
**目标：**  
锁定当前基线，建立 v1.2 开发分支，不允许直接在未知状态代码上开始修改。

**输入：**
- 当前后端可运行代码
- 当前前端可运行代码
- README.md
- project_runtime_status.md
- airpaste_frontend_design.md

**输出：**
- 新分支：feature/v1.2
- 基线快照文档：docs/v1.2/baseline_snapshot.md
- 当前 API 清单：docs/v1.2/api_baseline.md

**验证方式：**
- `git branch --show-current` 返回 feature/v1.2
- 后端可启动
- 前端可启动
- 当前主页面仍可上传文本、上传文件、下载文件、删除文件

---

#### Step 0.2:
**目标：**  
建立契约引用目录，确保所有新增结构有明确落点。

**输入：**
- 现有项目目录

**输出：**
- docs/v1.2/
- docs/v1.2/api_schema.md
- docs/v1.2/data_model_changes.md
- docs/v1.2/regression_matrix.md

**验证方式：**
- 目录存在
- 文件存在
- 文件非空

---

#### Step 0.3:
**目标：**  
新增后端与前端的阶段门禁脚本占位，不允许无门禁推进。

**输入：**
- 现有脚本系统

**输出：**
- scripts/gate_v1_2_backend.sh
- scripts/gate_v1_2_frontend.sh
- scripts/gate_v1_2_full.sh

**验证方式：**
- 三个脚本均可执行
- 未实现阶段内容时脚本至少能完成基础构建检测

---

### Phase 1:
**范围**  
系统状态页（System Status）

#### Step 1.1:
**目标：**  
定义系统状态接口响应结构，不允许前端直接拼装推断。

**输入：**
- 当前配置项
- 当前 store 统计能力

**输出：**
- 后端响应结构体：SystemStatusResponse
- 文档条目：GET /api/system/status

**验证方式：**
- 代码中存在 SystemStatusResponse
- 文档中存在字段表
- 字段名与代码一致

---

#### Step 1.2:
**目标：**  
新增后端 service 层聚合器，统一采集配额、使用量、条目数、上传参数。

**输入：**
- Items store
- Upload sessions
- Config
- Large files 目录

**输出：**
- internal/service/system_status_service.go 或等价文件

**验证方式：**
- service 层可被 handler 调用
- 不在 handler 中直接写统计逻辑
- 单元测试至少覆盖空系统与非空系统两种状态

---

#### Step 1.3:
**目标：**  
实现 GET /api/system/status。

**输入：**
- SystemStatusResponse
- system_status_service

**输出：**
- 新增路由
- 返回 JSON

**验证方式：**
- curl /api/system/status 返回 200
- JSON 可解析
- 字段齐全，不得缺项

---

#### Step 1.4:
**目标：**  
将真实默认配置写入响应，不允许前端写死。

**输入：**
- 默认 TTL
- cleanup interval
- upload chunk size
- upload session TTL
- max parallel uploads

**输出：**
- 响应字段包含上述值

**验证方式：**
- 改配置后接口返回同步变化
- 前端无需改代码即可展示变更后的值

---

#### Step 1.5:
**目标：**  
新增前端 SystemStatusTab，不影响现有主列表标签切换。

**输入：**
- 现有顶部标签结构

**输出：**
- 新标签
- 新页面容器

**验证方式：**
- 点击新标签可进入系统状态页
- 切回原标签无异常
- 页面无整页刷新

---

#### Step 1.6:
**目标：**  
实现前端状态接口调用层。

**输入：**
- GET /api/system/status

**输出：**
- api/system.ts 或等价模块
- 查询 hook/store action

**验证方式：**
- 网络请求仅请求该接口
- 不在组件内部散落 fetch

---

#### Step 1.7:
**目标：**  
将系统状态信息按卡片分组展示。

**输入：**
- 接口响应

**输出：**
- 配额卡片
- 使用量卡片
- 生命周期卡片
- 上传限制卡片

**验证方式：**
- 页面上可见上述分组
- 每个字段有标签和数值
- 无 undefined 或空白占位泄漏到用户界面

---

#### Step 1.8:
**目标：**  
增加系统状态页异常态处理。

**输入：**
- 接口失败
- 空数据

**输出：**
- 加载态
- 错误态
- 重试按钮

**验证方式：**
- 人工断开后端后能看到错误态
- 后端恢复后可重试成功

---

### Phase 2:
**范围**  
条目元数据增强：文件图标、排序基础、列表字段规范化

#### Step 2.1:
**目标：**  
扩展条目响应结构，统一输出前端排序与图标识别所需元数据。

**输入：**
- 现有 item 结构

**输出：**
- API 新增字段：extension、mime_type、size、is_pinned、expires_at、created_at

**验证方式：**
- GET /api/items 每个文件条目都包含新增字段
- 文本条目没有文件字段时必须返回空值或明确默认值，禁止字段缺失

---

#### Step 2.2:
**目标：**  
后端补齐扩展名和 MIME 推导逻辑。

**输入：**
- 文件名
- content-type

**输出：**
- 统一推导函数

**验证方式：**
- 相同文件类型输出一致
- 未知类型可回退到 unknown

---

#### Step 2.3:
**目标：**  
实现服务端排序参数，不允许复杂排序全部下沉前端。

**输入：**
- items list API

**输出：**
- sort_by
- sort_order

**验证方式：**
- 支持 ttl_remaining
- 支持 size
- 支持 created_at
- 不传参数时有明确默认排序

---

#### Step 2.4:
**目标：**  
定义默认排序规则。

**输入：**
- 产品需求

**输出：**
- 规则：is_pinned desc -> ttl_remaining asc -> size desc -> created_at desc

**验证方式：**
- 文档存在
- 代码实现存在
- 实测返回顺序符合规则

---

#### Step 2.5:
**目标：**  
增加前端文件图标映射表。

**输入：**
- 常见扩展名

**输出：**
- iconMap.ts

**验证方式：**
- 至少支持：txt/md/json/yaml/yml/toml/ini/log/csv/tsv/png/jpg/jpeg/gif/webp/pdf/zip/tar/gz/7z/folder/batch/unknown
- 未匹配类型回退到 unknown

---

#### Step 2.6:
**目标：**  
调整列表项 UI，展示图标与元信息。

**输入：**
- API 新字段

**输出：**
- TransferItem 新样式

**验证方式：**
- 每个文件条目显示图标
- 显示大小、创建时间、剩余生存时间
- 现有下载/删除按钮仍可使用

---

#### Step 2.7:
**目标：**  
增加前端排序交互入口。

**输入：**
- 排序 API

**输出：**
- 排序下拉或按钮组

**验证方式：**
- 选择排序项后列表刷新
- 刷新后排序状态保留在当前页面状态中

---

#### Step 2.8:
**目标：**  
增加前端空值与未知类型显示规范。

**输入：**
- 无扩展名文件
- 零字节文件
- 无剩余时间的 pinned 文件

**输出：**
- 统一显示文案

**验证方式：**
- 无出现 NaN
- 无出现 Invalid Date
- pinned 条目 TTL 区域显示 Pinned / No TTL Cleanup

---

### Phase 3:
**范围**  
置顶（Pin）与 TTL 调整

#### Step 3.1:
**目标：**  
在后端数据结构中新增 is_pinned 字段。

**输入：**
- 当前 item model

**输出：**
- item model 更新

**验证方式：**
- 新建普通文件默认 is_pinned=false
- 历史对象在无该字段时按 false 处理

---

#### Step 3.2:
**目标：**  
修改清理器逻辑，使 pinned 条目跳过 TTL 清理。

**输入：**
- 当前 cleanup loop

**输出：**
- cleanup 分支更新

**验证方式：**
- 构造过期 pinned 条目后 cleanup 不删除
- 构造过期普通条目后 cleanup 仍删除

---

#### Step 3.3:
**目标：**  
定义取消置顶后的 TTL 恢复策略，不允许语义模糊。

**输入：**
- 产品需求

**输出：**
- 规则：取消置顶时，若原 expires_at 已早于当前时间，则设置为 now + default_ttl; 若仍晚于当前时间，则保留原 expires_at

**验证方式：**
- 两类情况均有测试
- 文档与实现一致

---

#### Step 3.4:
**目标：**  
实现置顶接口。

**输入：**
- item id

**输出：**
- POST /api/items/{id}/pin

**验证方式：**
- 返回 200
- 对象 is_pinned=true
- 列表排序变更生效

---

#### Step 3.5:
**目标：**  
实现取消置顶接口。

**输入：**
- item id

**输出：**
- POST /api/items/{id}/unpin

**验证方式：**
- 返回 200
- 对象 is_pinned=false
- TTL 恢复规则按设计执行

---

#### Step 3.6:
**目标：**  
实现 TTL 调整接口。

**输入：**
- item id
- ttl_seconds

**输出：**
- POST /api/items/{id}/ttl

**验证方式：**
- 更新 expires_at
- 返回新剩余时间
- 非 pinned 和 pinned 对象都可调用，但 pinned 对象只更新记录值，不参与 cleanup，UI 必须明确显示其 pinned 优先级

---

#### Step 3.7:
**目标：**  
增加 TTL 输入约束。

**输入：**
- 请求体

**输出：**
- 参数校验

**验证方式：**
- ttl_seconds 必须为整数或明确允许的小数并固定规则
- 必须大于 0
- 超过系统允许上限时返回 400
- 非数字返回 400

---

#### Step 3.8:
**目标：**  
前端增加置顶按钮。

**输入：**
- pin/unpin API

**输出：**
- 列表项操作按钮

**验证方式：**
- 点击后按钮状态切换
- pinned 标识立即可见
- 排序位置变化正确

---

#### Step 3.9:
**目标：**  
前端增加 TTL 调整入口。

**输入：**
- ttl API

**输出：**
- TTL modal / drawer

**验证方式：**
- 可输入新 TTL
- 提交成功后 UI 立即更新
- 错误时给出清晰错误提示

---

#### Step 3.10:
**目标：**  
前端明确 pinned 条目展示规则。

**输入：**
- is_pinned

**输出：**
- pinned badge
- pinned 样式

**验证方式：**
- pinned 条目有稳定视觉区分
- pinned 条目始终在普通条目之上

---

### Phase 4:
**范围**  
轻量预览能力

#### Step 4.1:
**目标：**  
定义预览接口统一响应结构。

**输入：**
- 各类文件预览需求

**输出：**
- GET /api/items/{id}/preview
- PreviewResponse

**验证方式：**
- 文档存在
- 响应结构字段固定
- 不同类型共用统一 envelope

---

#### Step 4.2:
**目标：**  
实现文本类文件预览。

**输入：**
- txt/md/json/log/yaml/yml/toml/ini/csv/tsv

**输出：**
- 预览内容

**验证方式：**
- 返回前 N 字节或前 N 行
- 保留换行
- 不做复杂解析
- 超大文本自动截断并返回 truncated=true

---

#### Step 4.3:
**目标：**  
实现图片预览。

**输入：**
- png/jpg/jpeg/gif/webp

**输出：**
- 预览 URL 或可访问下载 URL

**验证方式：**
- 前端悬停可显示图像
- 不额外生成服务端缩略图时也能工作
- 不阻塞列表主接口

---

#### Step 4.4:
**目标：**  
实现 CSV / TSV 结构感知预览。

**输入：**
- csv/tsv

**输出：**
- 预览前几行纯文本

**验证方式：**
- 不渲染复杂表格
- 仅展示原始文本前几行
- 可看出列结构

---

#### Step 4.5:
**目标：**  
实现日志文件预览。

**输入：**
- .log

**输出：**
- 最新几行或前几行策略

**验证方式：**
- 规则必须文档化
- 实现与文档一致
- 推荐采用"前 20KB"统一策略，避免尾读复杂性

---

#### Step 4.6:
**目标：**  
实现配置文件预览。

**输入：**
- .ini/.yaml/.yml/.toml

**输出：**
- 原始文本预览

**验证方式：**
- 保留缩进
- 不做配置解析
- 不做高亮

---

#### Step 4.7:
**目标：**  
实现压缩包清单预览。

**输入：**
- .zip/.tar.gz/.tgz

**输出：**
- 文件清单摘要

**验证方式：**
- 仅展示内部路径列表
- 不解压到持久目录
- 不预览内部文件内容
- 若当前实现成本过高，必须先只支持 .zip，并将 .tar.gz 明确标记为 unsupported_preview

---

#### Step 4.8:
**目标：**  
增加预览缓存与并发防抖，避免鼠标滑动造成风暴请求。

**输入：**
- 前端 hover 事件

**输出：**
- hover delay
- 请求去抖
- 最近预览缓存

**验证方式：**
- 快速扫过列表不会对每个条目都发请求
- 同一条目重复 hover 短时间内不重复请求

---

#### Step 4.9:
**目标：**  
新增前端预览 popover。

**输入：**
- preview API

**输出：**
- PreviewPopover

**验证方式：**
- 鼠标停留达到阈值后显示
- 鼠标移出后关闭
- 不遮挡主要操作按钮到不可用程度

---

#### Step 4.10:
**目标：**  
增加预览失败回退。

**输入：**
- unsupported
- too_large
- binary_unknown

**输出：**
- 统一错误文案

**验证方式：**
- 不因预览失败影响下载
- 不因预览失败影响删除
- UI 无崩溃

---

### Phase 5:
**范围**  
目录上传 + 批次展示

#### Step 5.1:
**目标：**  
定义"目录上传"产品语义，不把它实现成真正文件树系统。

**输入：**
- 需求确认

**输出：**
- 规则：目录上传 = 浏览器递归选择目录 + 上传多个文件 + 写入同一 batch_id + 存储相对路径 + 前端按批次聚合展示

**验证方式：**
- 文档存在
- 实现中不存在完整目录树持久化模型

---

#### Step 5.2:
**目标：**  
扩展后端数据结构以支持批次。

**输入：**
- item model

**输出：**
- batch_id
- relative_path
- batch_display_name

**验证方式：**
- 目录上传的所有子文件共享相同 batch_id
- 每个子文件保留相对路径

---

#### Step 5.3:
**目标：**  
设计目录上传接口，不破坏现有普通文件上传接口。

**输入：**
- 当前分片上传模型

**输出：**
- 方案 A：复用现有上传接口并增加目录元数据字段
- 方案 B：新增 POST /api/upload/folder/init

**验证方式：**
- 最终选一条
- 文档、实现、前端一致
- 不允许同时存在两套未解释语义

---

#### Step 5.4:
**目标：**  
实现 batch 查询接口。

**输入：**
- batch_id

**输出：**
- GET /api/batches/{batch_id}

**验证方式：**
- 可返回批次摘要
- 可返回内部文件列表
- 排序按相对路径稳定输出

---

#### Step 5.5:
**目标：**  
前端增加目录选择能力。

**输入：**
- 浏览器 input

**输出：**
- webkitdirectory

**验证方式：**
- 可选择目录
- 选中后能拿到多文件及相对路径

---

#### Step 5.6:
**目标：**  
前端目录上传复用现有上传流程，不允许重写整套上传系统。

**输入：**
- 当前上传逻辑

**输出：**
- 目录上传适配层

**验证方式：**
- 普通文件上传逻辑文件主体不大改
- 目录上传仅在元数据层扩展

---

#### Step 5.7:
**目标：**  
前端批次聚合展示。

**输入：**
- batch_id

**输出：**
- FolderBatchItem

**验证方式：**
- 列表中目录上传对象显示为一个批次对象
- 展示文件总数、总大小、目录名

---

#### Step 5.8:
**目标：**  
实现目录批次悬停预览。

**输入：**
- GET /api/batches/{batch_id}

**输出：**
- 批次内部文件清单预览

**验证方式：**
- 悬停可查看前若干条内部路径
- 不一次性展示无限长列表
- 有截断提示

---

#### Step 5.9:
**目标：**  
增加目录上传失败补偿。

**输入：**
- 某些子文件失败

**输出：**
- 明确失败统计

**验证方式：**
- 批次状态可区分"全部成功 / 部分失败 / 全部失败"
- UI 有可见反馈

---

### Phase 6:
**范围**  
回归收口、统一审核、文档闭环

#### Step 6.1:
**目标：**  
完成 API Schema 文档。

**输入：**
- 所有新增接口

**输出：**
- docs/v1.2/api_schema.md

**验证方式：**
- 每个接口都包含 method/path/request/response/error codes
- 与代码一致

---

#### Step 6.2:
**目标：**  
完成数据结构变更表。

**输入：**
- 所有 model 变更

**输出：**
- docs/v1.2/data_model_changes.md

**验证方式：**
- 字段新增、默认值、兼容性、读写位置均有记录

---

#### Step 6.3:
**目标：**  
完成回归风险矩阵。

**输入：**
- 所有被触达模块

**输出：**
- docs/v1.2/regression_matrix.md

**验证方式：**
- 每个风险项均有触发场景和验证方法

---

#### Step 6.4:
**目标：**  
执行全量门禁并冻结实现。

**输入：**
- 全部阶段代码

**输出：**
- Gate 通过记录

**验证方式：**
- 所有 Gate 通过
- 若任一 Gate 未通过，不允许声明 v1.2 完成

---

## 2️⃣ System Invariants（系统不变量）

```
INVARIANTS:

[INV-01] AirPaste 仍然是单机 / LAN 内 / 自部署工具，不引入多租户模型。

[INV-02] 普通条目的生命周期裁决仍由 TTL / expires_at 决定。

[INV-03] is_pinned=true 的条目必须跳过 TTL 清理逻辑，但不得因此变成跨重启持久对象。

[INV-04] 服务或服务器重启后，系统允许丢失运行态内存对象；v1.2 不得引入"必须跨重启恢复"的新约束。

[INV-05] 普通文件上传、文本粘贴、下载、删除这四条主链路必须继续可用。

[INV-06] v1.2 不得改变现有系统"轻量工具"定位，不得引入数据库作为前置依赖。

[INV-07] v1.2 新功能必须建立在现有 items / upload / download 主模型之上，不得平行创造第二套对象主模型。

[INV-08] 所有新增前端能力必须通过后端明确接口或明确字段驱动，不允许依赖前端猜测服务器状态。

[INV-09] GET /api/items 仍然是主列表数据来源，不得被预览能力替代或拆碎成必须多请求才能显示基础列表。

[INV-10] 预览功能是附属能力，预览失败不得阻断下载、删除、列表展示。

[INV-11] 目录上传在 v1.2 的语义必须是"批次聚合"，不得演化为完整文件系统或目录树持久化子系统。

[INV-12] 目录上传的每个子文件本质上仍然是文件条目，批次只是聚合视图，不是新的存储底层。

[INV-13] 新增字段必须保持向后兼容；历史对象缺失新字段时必须有稳定默认行为。

[INV-14] 所有列表排序必须满足统一优先级：is_pinned desc 优先于所有普通排序规则。

[INV-15] 默认列表排序必须可解释且稳定；相同排序键值下必须有次级稳定排序规则。

[INV-16] 系统状态页显示的数据必须来自后端真实值，不得在前端写死默认值。

[INV-17] 前端所有 API 调用必须集中在 API 层或 store action，不得在多个展示组件中散落网络请求。

[INV-18] 新增接口必须返回稳定 JSON 结构，不允许同一路径在相同成功语义下返回多种结构。

[INV-19] 参数校验失败必须返回 4xx；内部异常必须返回 5xx；不得混用。

[INV-20] 所有新增功能都必须保留错误态、加载态、空态。

[INV-21] 文件图标映射只影响展示，不影响下载、存储、删除行为。

[INV-22] 压缩包预览仅允许展示目录摘要，不允许在 v1.2 进行内部文件内容预览。

[INV-23] 配置文件、日志文件、CSV/TSV 的预览都必须是轻量文本预览，不允许引入重型解析引擎。

[INV-24] 预览请求必须是惰性触发，不得在主列表加载时为每个条目自动请求预览。

[INV-25] 预览并发必须受控；鼠标快速划过列表不得触发无界请求风暴。

[INV-26] v1.2 中 pinned 状态与 TTL 调整必须可同时存在，但 pinned 的 cleanup 豁免优先级高于 TTL 到期判断。

[INV-27] 取消 pinned 后对象必须重新回到普通 TTL 规则下，不允许进入未定义状态。

[INV-28] 所有批次对象的统计数据必须可由其子文件集合推导，不得单独维护不可验证的冗余真相源。

[INV-29] 普通上传与目录上传必须共享同一套底层上传能力，禁止复制一套新的上传引擎。

[INV-30] 任何阶段若破坏上述任一不变量，必须停止推进并回滚到最近通过 Gate 的状态。
```

---

## 3️⃣ Forbidden Moves（禁止操作）

```
FORBIDDEN:

[F-01] 禁止引入数据库、Redis、消息队列作为 v1.2 前置依赖。

[F-02] 禁止将目录上传实现为完整目录树数据库模型。

[F-03] 禁止为了实现 pinned 功能而移除或绕开现有 cleanup 体系。

[F-04] 禁止直接修改 created_at 来模拟 TTL 调整。

[F-05] 禁止将 TTL 调整定义为修改创建时间语义。

[F-06] 禁止在前端硬编码系统状态默认值并把其当作真实运行数据。

[F-07] 禁止为了图标展示去修改服务端实际文件内容或重命名用户文件。

[F-08] 禁止在组件内部直接散落 fetch / axios 调用，绕过统一 API 层。

[F-09] 禁止新增必须在页面初始化时全量请求所有条目预览的逻辑。

[F-10] 禁止把预览失败当成条目不可用处理。

[F-11] 禁止因为预览支持而把大文件完整读入内存。

[F-12] 禁止将压缩包预览实现为解压到长期磁盘目录。

[F-13] 禁止把 CSV/TSV 预览实现为重型表格组件依赖的复杂表格系统。

[F-14] 禁止引入大型 Office/PDF 解析库作为 v1.2 轻量预览默认方案。

[F-15] 禁止新建与现有 items 平行的第二套列表主接口。

[F-16] 禁止未文档化地修改 GET /api/items 原有字段语义。

[F-17] 禁止让 pinned 对象跨重启保留，除非整个项目定位被显式升级，而 v1.2 未授权该升级。

[F-18] 禁止删除现有下载接口或改变其返回格式以迁就预览系统。

[F-19] 禁止重写整套上传系统来实现目录上传。

[F-20] 禁止让目录上传成为一个只能整体下载、看不到内部文件信息的黑盒对象。

[F-21] 禁止在无输入校验的情况下接受 TTL 修改请求。

[F-22] 禁止允许负数 TTL、零 TTL、无限 TTL 作为普通对象合法值。

[F-23] 禁止用测试通过代替契约通过；若不变量被破坏，测试通过也必须判失败。

[F-24] 禁止以"先做出来再说"为由跳过 API Schema、数据结构变更表、回归风险矩阵。

[F-25] 禁止在未通过当前 Phase Gate 时进入下一 Phase。

[F-26] 禁止将 batch 统计值写成唯一真相源而不校验与子文件集合一致性。

[F-27] 禁止新增环形依赖：UI 组件层不得反向依赖具体基础设施层实现细节。

[F-28] 禁止为实现 hover preview 而引入全局不可控定时器洪泛。

[F-29] 禁止改变现有错误码语义而不更新文档与调用方处理逻辑。

[F-30] 禁止在未定义兼容策略前直接修改旧对象序列化结构。

[F-31] 禁止让系统状态页直接读取本地浏览器缓存作为真值。

[F-32] 禁止让前端排序结果与后端默认排序长期分叉。

[F-33] 禁止在生产路径上保留调试专用接口。

[F-34] 禁止把实现决策藏在聊天说明里而不落盘到项目文档。

[F-35] 禁止因追求"炫技 UI"而引入与项目定位不匹配的复杂动画、虚拟文件系统、富媒体预览框架。
```

---

## 4️⃣ Validation Gates（验证关卡）

### Gate-0:

**必须满足：**
- 已建立 feature/v1.2 分支
- 已生成 baseline snapshot
- 当前后端、前端均可启动
- 当前主链路上传/下载/删除功能正常

**验证方法：**
- 手工运行项目
- 执行基础冒烟测试
- 检查文档文件存在

**失败处理：**
- 不允许开始任何 v1.2 功能编码
- 先恢复基线可运行性

---

### Gate-1:

**必须满足：**
- GET /api/system/status 已实现
- 系统状态页可展示真实后端数据
- 系统状态页具备加载态、错误态、重试
- 原主页面功能不受影响

**验证方法：**
- curl /api/system/status
- 前端手工切换标签
- 断开后端验证错误态

**失败处理：**
- 停止进入 Phase 2
- 回滚系统状态页最近改动直到恢复主链路

---

### Gate-2:

**必须满足：**
- GET /api/items 已包含元数据增强字段
- 文件图标展示正确
- 默认排序符合契约
- 选择排序后结果稳定

**验证方法：**
- 构造不同类型、不同大小、不同过期时间文件
- 比对返回顺序
- UI 实测图标与排序变化

**失败处理：**
- 停止进入 Phase 3
- 修正排序实现与文档不一致问题

---

### Gate-3:

**必须满足：**
- pin / unpin / ttl 调整三接口已实现
- pinned 条目跳过 cleanup
- 取消 pinned 后恢复普通 TTL 规则
- 前端有清晰 pinned 标识与 TTL 调整入口

**验证方法：**
- 人工构造过期条目
- 运行 cleanup
- 修改 TTL 并观察列表更新

**失败处理：**
- 停止进入 Phase 4
- 若 cleanup 逻辑被污染，优先修复生命周期模型

---

### Gate-4:

**必须满足：**
- 预览接口已实现
- 文本、图片、CSV/TSV、日志、配置文件、zip 清单预览正常
- unsupported 类型有明确回退
- 预览不会阻塞主列表
- hover 防抖有效

**验证方法：**
- 快速扫过 20+ 条列表项观察网络请求
- 手工验证各文件类型预览
- 查看控制台无大量报错

**失败处理：**
- 停止进入 Phase 5
- 移除风暴请求源或回退预览特性范围

---

### Gate-5:

**必须满足：**
- 目录上传可用
- 目录上传保留相对路径
- 批次聚合展示可用
- 批次悬停能看内部清单
- 普通文件上传不受影响

**验证方法：**
- 上传多层目录样例
- 校验 batch_id、一致性、相对路径
- 普通上传回归测试

**失败处理：**
- 不得宣布 v1.2 完成
- 优先恢复普通上传主链路，再修目录上传

---

### Gate-6:

**必须满足：**
- API Schema 已落盘
- 数据结构变更表已落盘
- 回归风险矩阵已落盘
- 所有阶段 Gate 全通过
- 无 blocker 级回归

**验证方法：**
- 检查文档
- 全量手工回归
- 代码审查

**失败处理：**
- 不允许合并主分支
- 仅允许修复，不允许新增需求

---

## 5️⃣ Codex Review Guidance（给 Codex 的审核规则）

### Codex MUST:

- 优先验证 INV 是否被破坏。
- 禁止仅依据测试通过给出通过结论。
- 优先检查生命周期模型是否仍以 TTL 为核心。
- 优先检查 pinned 是否只是 cleanup 豁免，而不是跨重启持久化。
- 优先检查目录上传是否仍是"批次聚合"而不是完整文件系统。
- 优先检查普通上传、文本粘贴、下载、删除四条主链路是否回归。
- 优先检查 GET /api/items 是否仍为主列表唯一真相源。
- 优先检查前端是否通过统一 API 层访问后端，而不是组件内散落请求。
- 优先检查 preview 是否是惰性请求，而不是列表加载时全量预取。
- 优先检查是否引入了不被允许的新基础设施依赖。
- 优先检查默认排序规则是否严格包含 is_pinned desc。
- 优先检查取消置顶后的 TTL 恢复规则是否明确定义且实现一致。
- 优先检查新字段对历史对象是否向后兼容。
- 优先检查 API Schema、数据结构变更表、回归矩阵是否与代码一致。
- 对每个新增接口，必须检查：参数校验、成功响应、错误响应、边界条件。
- 对每个新增 UI 能力，必须检查：加载态、错误态、空态、成功态。
- 对每个列表操作，必须检查：乐观更新是否安全，失败回滚是否存在。
- 对 preview，必须检查：大文件截断、未知类型回退、并发控制、错误隔离。
- 对 batch，必须检查：batch_id 一致性、relative_path 正确性、统计值可验证。
- 禁止因为"代码风格好"或"测试绿"而忽略架构偏航。
- 若发现 INV/FORBIDDEN/GATE 与实现冲突，必须先判为不通过，再讨论修法。
- 审核顺序必须是：Invariants → Forbidden Moves → API Schema → Data Model → Implementation → Validation → Regression。

### 结论必须明确分级：

- **PASS**
- **PASS WITH MINOR ISSUES**
- **BLOCKED**
- **FAIL**

**若为 PASS WITH MINOR ISSUES，问题必须不触碰 INV/FORBIDDEN/GATE。**  
**若触碰任一 INV 或 FORBIDDEN，必须至少判定为 BLOCKED。**  
**若主链路回归，必须判定为 FAIL。**

**禁止把"后续再补文档"视作可接受状态；本文档要求文档与实现同步完成。**

---

## 文档术语与字段标准汇编

为防止后续再次出现由于旧别名带来的一致性问题，对全系统数据实体的字段命名前后缀、单位等做出最终明确定义（**所有 API 契约和实现中不得混用旧别名**）：

- **Item 对象体积**: 统一使用 `size`（整数，Byte 值），淘汰 `size_bytes`。
- **Batch 汇总大小**: 目录批次下各文件汇总的大小使用 `total_size_bytes`。
- **TTL 调整下发**: 对单个条目进行存活期调整的接口参数统一使用 `ttl_seconds`（整数秒），淘汰 `ttl_hours`。
- **全局状态只读**: 系统运行状态接口 `/api/system/status` 内只读显示的默认过期策略使用 `default_ttl_hours`，不与 `ttl_seconds` 混淆。
- **时间戳**: 任何 API 返回中的日期和时间均统一使用 Unix 的基于秒数时间戳（如 `created_at`: 1773630000），淘汰 RFC3339 日期字符串。

---

## Appendix A — API Schema（完整 API Schema）

**说明：** 以下为 v1.2 新增或变更接口契约。字段名必须与实现一致。若实现采用驼峰或蛇形命名，必须全局一致，不得混用。

### A.1 GET /api/system/status

**Purpose**  
返回当前系统运行配置与使用情况。

**Request**  
无请求体。

**Response 200**
```json
{
  "memory_usage_mb": 120,
  "memory_limit_mb": 500,
  "disk_usage_bytes": 2147483648,
  "disk_limit_bytes": 10737418240,
  "items_count": 12,
  "text_items_count": 5,
  "file_items_count": 7,
  "pinned_items_count": 2,
  "batch_items_count": 1,
  "default_ttl_hours": 48,
  "cleanup_interval_minutes": 5,
  "upload_chunk_size_mb": 16,
  "upload_session_ttl_minutes": 10,
  "max_parallel_uploads": 1,
  "large_file_threshold_mb": 100,
  "server_started_at": 1773630459,
  "now": 1773631800
}
```

**Error**
- 500 Internal Server Error

**Notes**
- 所有数值必须来自后端真实值。
- now 用于前端展示时间差时校准。
- default_ttl_hours 仅用于系统状态展示；TTL 调整接口统一使用 ttl_seconds。

---

### A.2 GET /api/items

**Purpose**  
返回主列表条目。

**Query**
- `sort_by`: ttl_remaining | size | created_at
- `sort_order`: asc | desc

**Response 200（示例）**
```json
[
  {
    "id": "item_001",
    "type": "file",
    "title": "README.md",
    "content": "",
    "size": 20480,
    "extension": "md",
    "mime_type": "text/markdown",
    "storage": "disk",
    "created_at": 1773630459,
    "last_access_at": 1773630459,
    "expires_at": 1773803259,
    "is_pinned": false,
    "preview_supported": true,
    "batch_id": "",
    "batch_display_name": "",
    "relative_path": ""
  }
]
```

**Required Compatibility**
- 文本条目也必须有统一字段，只是文件相关字段可为空值或默认值。
- is_pinned 必须始终存在。

---

### A.3 POST /api/items/{id}/pin

**Purpose**  
将条目标记为 pinned。

**Request Body**  
无。

**Response 200**
```json
{
  "id": "item_001",
  "is_pinned": true,
  "expires_at": 1773803259
}
```

**Errors**
- 404 item not found
- 500 internal error

**Notes**
- pin 不应强制清空 expires_at
- cleanup 逻辑中跳过 pinned

---

### A.4 POST /api/items/{id}/unpin

**Purpose**  
取消条目 pinned 状态。

**Request Body**  
无。

**Response 200**
```json
{
  "id": "item_001",
  "is_pinned": false,
  "expires_at": 1773803259,
  "ttl_recomputed": true
}
```

**Notes**
- 若原 expires_at 已失效，则重算为 now + default_ttl
- 若仍有效，则保持原值

---

### A.5 POST /api/items/{id}/ttl

**Purpose**  
调整条目 TTL。

**Request Body**
```json
{
  "ttl_seconds": 86400
}
```

**Response 200**
```json
{
  "id": "item_001",
  "is_pinned": false,
  "expires_at": 1773803259
}
```

**Errors**
- 400 invalid ttl
- 404 item not found
- 500 internal error

**Validation Rules**
- ttl_seconds > 0
- 上限建议文档化，例如 ttl_seconds <= 2592000 (30 days)
- 必须是 number；若仅允许整数，文档与实现一致

---

### A.6 GET /api/items/{id}/preview

**Purpose**  
返回条目轻量预览内容。

**Response 200（文本预览）**
```json
{
  "type": "text",
  "supported": true,
  "truncated": true,
  "content": "first lines..."
}
```

**Response 200（图片预览）**
```json
{
  "type": "image",
  "supported": true
}
```

**Response 200（压缩包清单）**
```json
{
  "type": "archive_listing",
  "supported": true,
  "entries": [
    "docs/README.md",
    "src/main.go",
    "assets/logo.png"
  ],
  "truncated": true
}
```

**Response 200（不支持）**
```json
{
  "type": "unsupported",
  "supported": false,
  "reason": "unsupported type"
}
```

**Errors**
- 404 item not found
- 500 internal error

**Notes**
- 不允许返回巨大正文
- 不允许在此接口上做完整下载替代

---

### A.7 GET /api/batches/{batch_id}

**Purpose**  
返回目录上传批次详情。

**Response 200**
```json
{
  "batch_id": "batch_001",
  "display_name": "project_docs",
  "file_count": 2,
  "total_size_bytes": 3072,
  "created_at": 1773630459,
  "is_pinned": false,
  "expires_at": 1773803259,
  "truncated": false,
  "entries": [
    {
      "item_id": "item_01",
      "name": "README.md",
      "relative_path": "README.md",
      "size": 1024,
      "extension": "md"
    },
    {
      "item_id": "item_02",
      "name": "main.go",
      "relative_path": "src/main.go",
      "size": 2048,
      "extension": "go"
    }
  ]
}
```

**Errors**
- 404 batch not found
- 500 internal error

---

### A.8 目录上传接口

目录上传具体复用哪条现有上传主链路，可按现有后端结构落地，但必须文档化。推荐复用原上传接口并添加目录元数据。

**Required Metadata**
- batch_id
- batch_display_name
- relative_path

**Required Behavior**
- 同一目录批次的所有文件共享同一 batch_id
- 每个子文件写入自身 relative_path

---

## Appendix B — 数据结构变更表（Data Model Changes）

### B.1 Clipboard / Item Model

| 字段名 | 类型 | 默认值 | 新增/旧有 | 说明 | 写入时机 | 读取方 | 兼容策略 |
|--------|------|--------|----------|------|----------|--------|----------|
| id | string | 无 | 旧有 | 唯一标识 | 创建时 | 全部 | 保持不变 |
| type | string | 无 | 旧有 | text/file/batch_view | 创建时 | 全部 | 保持不变 |
| title | string | "" | 旧有 | 显示名称 | 创建时 | 前后端 | 保持不变 |
| content | string | "" | 旧有 | 文本内容 | 文本条目创建时 | 前后端 | 保持不变 |
| size | int64 | 0 | 新增/规范化 | 文件大小 | 文件创建时 | 前后端 | 历史对象缺失时按 0 |
| extension | string | "" | 新增 | 文件扩展名 | 文件创建时推导 | 前端 | 缺失时按空字符串 |
| mime_type | string | "application/octet-stream" | 新增 | MIME 类型 | 文件创建时推导 | 前后端 | 缺失时回退默认值 |
| created_at | time | 无 | 旧有 | 创建时间 | 创建时 | 全部 | 不得改变语义 |
| expires_at | time | 计算值 | 旧有 | TTL 截止时间 | 创建/调 TTL/取消 pin 时更新 | 全部 | 保持 TTL 真相源 |
| is_pinned | bool | false | 新增 | 置顶状态 | pin/unpin 时更新 | 全部 | 缺失按 false |
| ttl_remaining_seconds(已废弃) | int64 | 派生值 | 旧有 | 剩余 TTL | 建议端侧计算 | 前端 | 不持久化 |
| preview_supported | bool | false | 新增/派生 | 是否可预览 | 查询时或创建时推导 | 前端 | 缺失按 false |
| batch_id | string | "" | 新增 | 目录上传批次 ID | 目录上传时写入 | 前后端 | 缺失按空 |
| relative_path | string | "" | 新增 | 相对路径 | 目录上传时写入 | 前后端 | 缺失按空 |
| batch_display_name | string | "" | 新增 | 批次显示名 | 目录上传时写入 | 前后端 | 缺失按空 |

---

### B.2 SystemStatusResponse

| 字段名 | 类型 | 来源 | 说明 |
|--------|------|------|------|
| memory_usage_mb | number | runtime/store | 当前内存使用 |
| memory_limit_mb | number | config | 内存上限 |
| disk_usage_bytes | number | fs scan | 磁盘占用 |
| disk_limit_bytes | number | config | 磁盘上限 |
| items_count | number | items store | 总条目数 |
| text_items_count | number | items store | 文本条目数 |
| file_items_count | number | items store | 文件条目数 |
| pinned_items_count | number | items store | pinned 数量 |
| batch_items_count | number | items store | 批次数量 |
| default_ttl_hours | number | config | 默认 TTL |
| cleanup_interval_minutes | number | config | 清理间隔 |
| upload_chunk_size_mb | number | config | 分片大小 |
| upload_session_ttl_minutes | number | config | 上传会话 TTL |
| max_parallel_uploads | number | config | 最大并发上传 |
| large_file_threshold_mb | number | config | 大文件阈值 |
| server_started_at | number (unix) | runtime | 服务启动时间 |
| now | number (unix) | runtime | 当前服务时间 |

---

### B.3 PreviewResponse

| 字段名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| type | string | 是 | text/image/archive_listing/unsupported |
| supported | bool | 是 | 是否支持 |
| truncated | bool | 否 | 是否截断 |
| content | string | 仅 text | 文本内容 |
| image_url | string | 仅 image | 图片 URL |
| entries | string[] | 仅 archive_listing | 压缩包内部路径列表 |
| reason | string | unsupported | 不支持原因 |
| content_type | string | 否 | 内容类型 |
| size | number | 否 | 原文件大小 |

---

## Appendix C — 回归风险矩阵（Regression Risk Matrix）

| 风险 ID | 模块 | 风险描述 | 触发原因 | 严重级别 | 验证方法 | 必须结果 |
|---------|------|----------|----------|----------|----------|----------|
| R-01 | items list | 新增字段导致旧列表解析失败 | 前端类型未同步 | High | 打开主列表 | 不崩溃 |
| R-02 | cleanup | pinned 逻辑污染普通 TTL 清理 | cleanup 分支修改错误 | Critical | 构造普通过期条目 | 普通条目仍会被删 |
| R-03 | cleanup | pinned 条目被误删 | 未跳过 cleanup | Critical | 构造过期 pinned 条目 | pinned 不被删 |
| R-04 | unpin | 取消置顶后对象进入无 TTL 状态 | TTL 恢复策略未定义 | High | pin 后再 unpin | 有有效 expires_at |
| R-05 | upload | 目录上传改坏普通上传 | 复用上传逻辑时侵入过深 | Critical | 普通文件上传回归 | 必须正常 |
| R-06 | preview | hover 导致请求风暴 | 无防抖 | High | 快速划过列表 | 请求数量受控 |
| R-07 | preview | 大文件预览占用过高内存 | 读取全文件 | High | 预览大文本 | 必须截断 |
| R-08 | preview | zip 预览写脏磁盘 | 临时解压策略错误 | Medium | 预览压缩包 | 不产生长期垃圾 |
| R-09 | status | 系统状态页显示假值 | 前端写死配置 | Medium | 改配置后刷新 | 显示同步变化 |
| R-10 | sorting | 前后端排序不一致 | 双端逻辑分叉 | High | 对比 API 与 UI | UI 与 API 一致 |
| R-11 | icon map | 未知类型显示异常 | 没有回退图标 | Low | 上传未知扩展名 | 显示 unknown 图标 |
| R-12 | api layer | 组件散落请求难维护 | 快速开发偷懒 | Medium | 代码审查 | 请求集中 |
| R-13 | schema | 文档与实现不一致 | 先写代码后忘记更新文档 | Medium | 对照审查 | 必须一致 |
| R-14 | batch | 批次统计与子文件不一致 | 冗余统计未校验 | Medium | 对比 sum(size) | 必须一致 |
| R-15 | delete | 删除批次子文件后批次展示异常 | 聚合逻辑不完整 | Medium | 删除批次成员 | UI 不崩溃，统计更新 |
| R-16 | websocket/polling | 新增字段导致实时刷新异常 | payload 类型不兼容 | Medium | 上传/删除后实时刷新 | 列表正常更新 |
| R-17 | ttl adjust | 非法 TTL 未拦截 | 参数校验缺失 | High | 传 0 / -1 / string | 返回 400 |
| R-18 | pinned UI | pinned 样式有但排序没变 | 仅 UI 更新 | Medium | pin 一条普通对象 | 必须顶到最上 |
| R-19 | batch preview | 目录悬停一次拉全量超大列表 | 无截断 | Medium | 大目录悬停 | 有截断 |
| R-20 | compatibility | 历史对象无新增字段导致 panic | 兼容处理缺失 | Critical | 用旧数据启动 | 不 panic |

---

## Appendix D — 错误码与错误响应规则

### D.1 错误响应统一格式

```json
{
  "error": "ttl_seconds must be greater than 0"
}
```
*(注：嵌套的 code/message 对象结构为 v2.0 规划，v1.2 阶段统一返回简单的 `error` 字符串)*

### D.2 建议错误场景语义

*(以下 error code 仅为语义对照，实际实现中 HTTP status code 优先，body 直接返回错误字符串即可)*

| 场景 | HTTP | 说明 |
|------|------|------|
| ITEM_NOT_FOUND | 404 | 条目不存在 |
| BATCH_NOT_FOUND | 404 | 批次不存在 |
| INVALID_TTL | 400 | TTL 非法 |
| INVALID_SORT_BY | 400 | 排序字段非法 |
| INVALID_SORT_ORDER | 400 | 排序方向非法 |
| PREVIEW_UNSUPPORTED | 400/200 | 预览不支持，建议 200 + supported=false |
| INTERNAL_ERROR | 500 | 内部错误 |

---

## Appendix E — 测试样本建议

### E.1 文件样本

- README.md
- config.yaml
- app.log
- data.csv
- table.tsv
- image.png
- archive.zip
- unknown.bin

### E.2 目录样本

```
project_docs/
  README.md
  src/
    main.go
    util.go
  docs/
    api.md
  assets/
    logo.png
```

### E.3 TTL 样本

- 普通条目，TTL 48h
- 普通条目，TTL 1h
- pinned 条目
- 过期普通条目
- 过期 pinned 条目

---

## Appendix F — 完成定义（Definition of Done）

v1.2 只有在以下条件全部满足时才可判定完成：

1. 所有 Invariants 未被破坏。
2. 所有 Forbidden Moves 均未发生。
3. Gate-0 到 Gate-6 全部通过。
4. API Schema、数据结构变更表、回归风险矩阵均已落盘。
5. 普通上传、文本粘贴、下载、删除无回归。
6. 系统状态页、图标、排序、pin、TTL 调整、预览、目录上传批次展示均可用。
7. 代码审查结论至少为 PASS WITH MINOR ISSUES，且 minor issue 不触碰 INV/FORBIDDEN/GATE。
8. 若任一 blocker 未关闭，不得声明完成。

---

## Appendix G — 交接规则（给下一位 AI Agent）

1. 先读本契约，再读代码。
2. 先检查 Invariants，再改代码。
3. 先做当前 Phase，再做下一 Phase。
4. 任何未写进本契约的新增设计决策，必须先落盘再实施。
5. 发现契约与现状冲突时，不得私自改契约，必须先标注冲突点。
6. 不允许"顺手优化"到超出 v1.2 范围。
7. 不允许把 Phase 4/5 的复杂度倒灌到 Phase 1/2 基础模块。
8. 所有实现必须能被另一个 AI 或人类 reviewer 通过文档直接审计。
