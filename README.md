# AirPaste

AirPaste 是一个面向 **局域网（LAN）环境** 的跨设备复制粘贴中转工具，基于浏览器访问与 HTTP/WebSocket 通信实现。

本项目为 **个人使用场景设计**，核心目标不是极致性能或功能完备，而是：

> **在普通服务器或家用设备条件下，长期稳定运行，不因大文件、异常操作或资源受限而失控。**

---

## 一、设计总纲（必须先读）

### 1.1 核心设计原则

1. **稳健性优先于性能**
2. **内存是索引，不是数据仓库**
3. **磁盘是缓存，不是状态源**
4. **任何大文件禁止整体进入内存**
5. **TTL 是唯一生命周期裁决者**

AirPaste 允许数据丢失，但不允许：
- OOM
- GC 失控
- 磁盘垃圾无限增长

---

### 1.2 一句话系统定义（定稿）

> **AirPaste 是一个“剪贴板元数据常驻内存，大文件内容以流式方式受控缓存于磁盘”的局域网中转服务。**

---

## 二、适用场景与非目标

### 2.1 适用场景
- 局域网环境（≥ 1Gbps）
- 多台电脑之间快速复制：文本 / 图片 / 文件
- 浏览器即可使用（无需客户端安装）
- 单文件最大支持 8GB

### 2.2 明确的非目标（刻意不做）

以下能力 **明确不在设计范围内**：

- ❌ 公网访问 / NAT 穿透
- ❌ 用户系统、权限系统
- ❌ 长期或可靠持久化存储
- ❌ 文件分享 / 外链
- ❌ 多节点或分布式部署
- ❌ 高并发或多租户

---

## 三、整体架构

```
Browser A  ──HTTP/WebSocket──▶  AirPaste Server  ◀──HTTP──  Browser B
                                     │
                                     ▼
                         In-Memory Metadata Index
                         Controlled Disk Cache
```

- 服务端是 **唯一中转点**
- 客户端仅负责上传 / 下载，不保存状态
- 所有对象都由服务端统一管理生命周期

---

## 四、核心工作流

### 4.1 上传（电脑 A）
1. 浏览器将文本 / 图片 / 文件提交到服务端
2. 服务端创建对象索引（元数据）
3. 小对象直接完成；大文件进入分片上传流程

### 4.2 缓存（服务端）
- 元数据始终存在于内存
- 内容根据大小与内存压力，存在于：
  - 内存（小对象）
  - 磁盘（大对象）

### 4.3 下载（电脑 B）
- 浏览器拉取对象列表
- 选择需要的条目
- 服务端以 **流式方式** 输出数据

---

## 五、分层缓存设计（完整定稿）

### 5.1 缓存分层

| 层级 | 用途 | 容量上限 | 说明 |
|----|----|----|----|
| 内存 | 元数据 + 小对象 | **500MB（硬限制）** | 稳定性关键 |
| 磁盘 | 大文件 + 冷对象 | **10GB（逻辑上限）** | 受控缓存 |

> 内存限制是硬限制，达到即触发降级或驱逐。

### 5.1.1 磁盘缓存写满后的清理策略

当磁盘使用量接近 10GB 上限时：

1. **触发条件**：若当前磁盘使用量 + 本次待缓存内容 > 10GB，触发清理
2. **清理策略**：自动清理**最先写入磁盘**的对象（按 CreatedAt 排序），可同时清理多个对象，直至满足本次容量需求
3. **清理对象**：优先清理已标记为 `Cold`（长时间未访问）的磁盘对象
4. **上传拒绝**：若清理后仍无法满足本次上传需求，可拒绝新上传请求

---

### 5.2 单对象存储决策规则

| 类型 | 大小 | 存储策略 |
|----|----|----|
| 文本 | 任意 | 内存 |
| 图片 | ≤100MB | 内存 |
| 图片 | >100MB | 磁盘 |
| 文件 | ≤100MB | 内存 |
| 文件 | >100MB | **磁盘（强制）** |

**决策时机**：在上传前根据对象大小预判存储策略

> **任何 >100MB 的对象，禁止整体进入内存。**

---

### 5.3 内存压力下的降级规则

当内存使用量 **达到 500MB** 时触发降级：

1. **预测内存即将超限**：若当前内存 + 本次待缓存内容 > 500MB，触发清理
2. **清理策略**：自动清理**最先进入缓存**的对象（按 CreatedAt 排序），可同时清理多个对象，直至满足本次缓存需求
3. **降级顺序**：
   - 优先将大对象（>100MB）标记为 `Disk`，内存中仅保留元数据
   - 最后才清理文本对象
4. **上传场景**：在上传过程中预判内存使用，必要时提前降级或清理，确保上传完成后不超限

---

## 六、对象生命周期模型

### 6.1 状态定义

```
Init → Uploading → Ready(Memory / Disk) → Cold → Expired → Deleted
```

### 6.2 生命周期规则

- TTL 到期：对象立即进入 Expired
- Expired 对象会被后台任务彻底删除
- 删除动作必须同时清理：
  - 内存索引
  - 磁盘文件

---

## 七、磁盘“零垃圾”保障机制

### 7.1 统一目录结构

```
/data/
├── uploads/   # 上传中分片（短 TTL）
└── objects/   # 已完成对象（受 TTL 管理）
```

### 7.2 启动一致性扫描（必需）

服务启动时：

- 扫描 `/data` 目录
- 若磁盘对象在内存索引中不存在：
  - 立即删除

该机制用于处理异常退出或崩溃场景。

---

## 八、大文件上传与传输策略

### 8.1 技术选择（已定）

- 分片上传（Chunk Upload）
- 支持断点续传
- 服务端流式写盘
- 下载时流式读取

### 8.2 关键约束

- 分片大小可配置（如 8–32MB）
- 服务端不缓存完整文件内容
- 上传会话具备 TTL，超时自动清理

### 8.3 UploadSession 生命周期规则

**存储位置**
- UploadSession **仅存在于内存**，不落盘
- 分片文件临时存储于磁盘 `uploads/` 目录，UploadSession 完成后立即清理

**TTL 规则**
- UploadSession TTL：**短**（推荐 5～15 分钟）
  - 防止"半截上传"长期占用资源
- ClipboardItem TTL：**长**（推荐 48 小时 / 永久 / 手动清除 / 触发内存容量限制清除）
  - 由用户在上传时指定或使用默认值

**状态转换**
```
UploadSession (内存中) ──完成上传──▶ ClipboardItem (新 TTL 开始计算)
                                    │
                                    ▼
                            UploadSession 立即销毁
                            分片临时文件清理
```

**断点续传规则**
- 支持单次运行内的断点续传（上传中途断开，重连后可继续）
- **不支持跨重启的断点续传**（服务重启后，UploadSession 丢失，半截上传需重新开始）

---

## 九、最终 Go 数据结构定义（定稿）

> 以下结构是设计红线，禁止在实现中引入大对象内存缓存。

### 9.1 ClipboardItem

```go
type ItemType string

const (
    TypeText  ItemType = "text"
    TypeImage ItemType = "image"
    TypeFile  ItemType = "file"
)

type StorageType string

const (
    StorageMemory StorageType = "memory"
    StorageDisk   StorageType = "disk"
)

type ClipboardItem struct {
    ID           string
    Type         ItemType
    Title        string

    // 仅文本使用
    Content      string

    // 文件 / 图片
    FilePath     string

    Size         int64
    MIMEType     string
    Storage      StorageType

    CreatedAt    time.Time
    LastAccessAt time.Time
    ExpiresAt    time.Time
}
```

### 9.1.1 LastAccessAt 语义与更新规则

**核心定义**
- `LastAccessAt` 是**体验字段**，不是**资源管理字段**
- TTL 只从 `CreatedAt` 计算，不做滑动续期

**更新时机（算"访问"）**
- 用户点击「下载文件」
- 用户点击「复制文本」
- 用户点击「查看 / 打开图片」

**不更新时机（不算"访问"）**
- 前端轮询 `/api/items`
- 列表刷新
- 浏览器预请求 / 预加载
- Range 请求（如视频拖动进度条）
- 底层 IO 操作

**语义说明**
- `LastAccessAt` 表示"用户最后一次真正使用该对象的时间"
- 用于前端显示："刚刚使用"、"5 分钟前查看"
- 可作为列表排序参考（可选）
- 帮助用户判断：哪些内容已经用过、哪些是新来的
```

---

### 9.2 UploadSession

```go
type UploadSession struct {
    UploadID   string
    Filename   string
    TotalSize  int64
    ChunkSize  int64
    ChunkCount int

    Uploaded   []bool
    TempDir    string

    MIMEType   string
    CreatedAt  time.Time
    ExpiresAt  time.Time
}
```

> **UploadSession 仅用于控制上传过程，不保存文件内容。**

---

### 9.3 Config

```go
type Config struct {
    MaxMemoryBytes     int64
    MaxDiskBytes       int64
    LargeFileThreshold int64
    DefaultTTL         time.Duration
    CleanupInterval    time.Duration
}
```

---

## 十、关键接口定义清单（Interface Only）

本节定义 **AirPaste 的核心接口边界**，用于约束实现方式。

> 这些接口是**设计红线**：
> - 只定义能力，不定义实现
> - 用于防止大文件误入内存、业务逻辑越界、长期运行退化

---

### 10.1 ClipboardManager（剪贴板核心）

```go
type ClipboardManager interface {
    CreateText(content string, ttl time.Duration) (*ClipboardItem, error)
    CreateFromUpload(uploadID string, ttl time.Duration) (*ClipboardItem, error)

    List() ([]*ClipboardItem, error)
    Get(id string) (*ClipboardItem, error)
    Delete(id string) error
}
```

**职责**
- 管理 ClipboardItem 生命周期
- 决定对象存储位置（Memory / Disk）

**禁止事项**
- 禁止返回文件内容或 `[]byte`
- 禁止在接口中暴露 `io.Reader / io.Writer`

---

### 10.2 UploadManager（大文件唯一入口）

```go
type UploadManager interface {
    InitUpload(filename string, size int64, mime string) (*UploadSession, error)

    UploadChunk(uploadID string, index int, r io.Reader) error

    CompleteUpload(uploadID string) error
    AbortUpload(uploadID string) error

    GetSession(uploadID string) (*UploadSession, error)
}
```

**职责**
- 分片上传管理
- 支持断点续传
- 控制上传会话 TTL

**禁止事项**
- 禁止在 UploadSession 中保存文件内容
- 禁止一次性读入完整分片

---

### 10.3 Storage（统一存储抽象）

```go
type Storage interface {
    SaveStream(id string, r io.Reader) error
    OpenStream(id string) (io.ReadCloser, error)
    Delete(id string) error

    Exists(id string) bool
    Size(id string) (int64, error)
}
```

**设计约束**
- 只允许流式 IO
- 禁止 LoadAll / ReadAll
- 禁止返回 `[]byte`

### 10.3.1 流式传输实现方式

**磁盘文件下载**
- 使用 `os.Open(filePath)` 直接获取 `*os.File`
- 将 `*os.File` 作为 `io.Reader` 传递给 HTTP Response
- 使用 `io.Copy(responseWriter, file)` 实现真正的流式传输
- 边读边发，**不缓存到内存**

**并发与锁**
- 不限制同时下载同一文件
- 不需要文件锁，Go 的 `*os.File` 支持多线程并发读取

---

### 10.4 QuotaManager（资源配额控制）

```go
type QuotaManager interface {
    CanAllocateMemory(size int64) bool
    CanAllocateDisk(size int64) bool

    ReserveMemory(size int64)
    ReleaseMemory(size int64)

    ReserveDisk(size int64)
    ReleaseDisk(size int64)

    MemoryUsage() int64
    DiskUsage() int64
}
```

**职责**
- 内存 / 磁盘用量记账
- 防止隐式资源占用

---

### 10.5 CleanupScheduler（TTL 与一致性清理）

```go
type CleanupScheduler interface {
    Start(ctx context.Context) error
    Stop() error

    RunOnce() error
}
```

**职责**
- TTL 到期清理
- 启动时磁盘一致性扫描

---

### 10.6 ConfigProvider（配置边界）

```go
type ConfigProvider interface {
    MaxMemoryBytes() int64
    MaxDiskBytes() int64
    LargeFileThreshold() int64

    DefaultTTL() time.Duration
    CleanupInterval() time.Duration
}
```

---

## 十一、API 设计（最小必要集）

```
GET    /api/items              # 获取剪贴板列表（支持简单分页）
POST   /api/items              # 创建文本/小对象
DELETE /api/items/:id          # 删除指定对象

POST   /api/upload/init        # 初始化大文件上传
POST   /api/upload/chunk       # 上传分片
POST   /api/upload/complete    # 完成上传

GET    /api/files/:id/download # 下载文件（流式传输）
```

### 11.1 API 详细规则

**分页规则**
- `GET /api/items` 支持简单分页
- 参数：`page`（页码，从 1 开始）、`page_size`（每页数量，默认 20）
- 示例：`GET /api/items?page=2&page_size=20`

**Content-Type 规则**
- `POST /api/items` 用于创建文本/图片/小文件
- 请求体支持 JSON 或 FormData
- JSON 格式示例：`{ "type": "text|image|file", "content": "..." }`
- 文件上传统一走 `/api/upload/*` 接口，不走 `POST /api/items`

**文件下载**
- `GET /api/files/:id/download` 返回流式文件内容
- 不支持 Range 请求（断点下载）

---

## 十一、项目目录结构（实现定稿）

以下目录结构用于约束代码组织方式，防止业务逻辑、存储逻辑和协议层混杂，**是设计的一部分，而非实现细节**。

```
airpaste/
├── cmd/
│   └── airpaste/
│       └── main.go            # 程序唯一入口
│
├── internal/
│   ├── config/                # 配置加载与校验
│   │   └── config.go
│   │
│   ├── server/                # HTTP / WebSocket 层（薄）
│   │   ├── http.go
│   │   ├── routes.go
│   │   └── middleware.go
│   │
│   ├── clipboard/             # 剪贴板核心业务逻辑
│   │   ├── item.go
│   │   ├── manager.go
│   │   └── ttl.go
│   │
│   ├── upload/                # 大文件上传（唯一入口）
│   │   ├── session.go
│   │   ├── manager.go
│   │   └── cleanup.go
│   │
│   ├── storage/               # 存储抽象与配额控制
│   │   ├── interface.go
│   │   ├── memory.go
│   │   ├── disk.go
│   │   └── quota.go
│   │
│   ├── cleanup/               # TTL / 磁盘一致性清理
│   │   └── scheduler.go
│   │
│   └── model/                 # 纯数据结构（无逻辑）
│       ├── clipboard_item.go
│       └── upload_session.go
│
├── pkg/
│   └── utils/                 # 通用但无业务含义的工具函数
│       ├── id.go
│       ├── time.go
│       └── fs.go
│
├── web/                        # 前端静态页面
│   ├── index.html
│   ├── app.js
│   └── style.css
│
├── data/                       # 运行期数据目录（不入库）
│   ├── uploads/               # 上传中分片（短 TTL）
│   └── objects/               # 已完成对象（受 TTL 管理）
│
├── go.mod
├── go.sum
└── README.md
```

### 目录设计约束（必须遵守）

1. `cmd/` 只负责启动与装配，不包含业务逻辑
2. 所有核心规则必须位于 `internal/`
3. `model/` 中禁止出现 IO、缓存或业务逻辑
4. 大文件只允许通过 `upload` → `storage` 路径进入系统
5. HTTP 层不得直接操作磁盘或内存缓存

---

## 十二、技术栈说明（与当前设计目标一致，定稿）

本节技术栈**严格服务于当前 README 所定义的目标**：

> **个人使用 / 局域网（LAN）/ 稳健性优先 / 无公网依赖**

所有与该目标存在结构性冲突的技术选型，已被明确移除。

---

### 12.1 前端技术栈（精简定稿）

**采用**
- React 18 + TypeScript + Vite
- 原生 CSS 或 TailwindCSS（二选一）

**说明**
- React + TS 用于提高前端代码可维护性
- Vite 构建速度快，配置简单
- UI 以功能性为主，不追求复杂动效

**明确不采用**
- ❌ React Query（不需要复杂远程状态同步）
- ❌ Framer Motion（非功能必需）
- ❌ 重型状态管理框架

---

### 12.2 后端技术栈（定稿）

**采用**
- Go 1.21
- 标准库 `net/http`
- Gorilla WebSocket（可选，用于状态推送）

**说明**
- Go 非常适合长时间运行的 IO 密集型服务
- 标准库已满足 LAN 工具需求，依赖更少、更稳健

**明确不采用**
- ❌ Gin / Echo 等 Web 框架（非必要抽象）
- ❌ JWT / OAuth 等认证体系

---

### 12.3 数据存储（定稿，已修订）

**采用**
- 内存（仅用于元数据、索引、状态）
- 本地文件系统（仅用于大文件缓存）

**目录结构约定**
- 所有缓存文件统一存放于一个独立目录（如 `/data/cache`）
- 该目录通过 Docker volume 映射

**启动时行为（强约束）**
- 程序启动时：
  1. 若缓存目录存在 → 递归删除全部内容
  2. 重新创建空缓存目录
- 该行为用于：
  - 避免磁盘碎片长期累积
  - 确保服务重启后状态绝对干净

**说明**
- 缓存目录内的文件均视为临时数据
- 服务允许数据丢失，不保证重启后恢复

**明确不采用**
- ❌ 文件持久化恢复机制
- ❌ 后台垃圾回收线程（以启动即清空代替）

---

### 12.4 部署方式（定稿）

**采用**
- Docker 作为唯一推荐部署方式
- 单容器运行（不强制反向代理）

**说明**
- AirPaste 主要运行于 LAN / 私有网络环境
- HTTPS 并非强制要求，可在以下两种模式中选择：
  - HTTP + 局域网隔离（默认）
  - HTTPS + 自签名证书（可选）
- 不强制要求 Nginx / Traefik 等反向代理，避免引入额外配置复杂度
- 若未来需要公网暴露或统一 TLS 管理，可在容器外自行加反向代理，但不作为内建依赖

---

### 12.5 关于"不强制反向代理"的设计解释（新增）

本项目不强制反向代理的原因在于：

1. **TLS ≠ 必须依赖反向代理**  
   - Go 标准库可直接加载自签名证书并提供 HTTPS 服务
   - 在 LAN 场景下，自签名证书的信任成本可接受

2. **反向代理对当前目标是"非必要复杂度"**  
   - 会引入额外的端口、证书、配置文件
   - 与"个人 / 即开即用"的目标不一致

3. **设计上不阻止，而是不依赖**  
   - README 不禁止使用反向代理
   - 但核心逻辑不依赖其存在

---

### 12.6 监控与日志（定稿）

**采用**
- 标准日志输出（stdout / stderr）
- 本地日志轮转（可选）

**说明**
- 个人工具优先可控性与隐私

**监控端点**
- `GET /health`：健康检查端点，实时返回服务状态
- `GET /metrics`（可选）：资源监控端点，返回当前资源使用情况

**资源监控实现**
- 内存使用量：通过 Go `runtime.ReadMemStats` 实时读取堆大小
- 磁盘使用量：按需扫描缓存目录计算，不做后台定时采集
- 不采集历史数据，不做告警，仅在请求时返回当前值

**明确不采用**
- ❌ Sentry
- ❌ PostHog
- ❌ 任意第三方遥测 / 埋点服务
- ❌ 后台定时监控采集

---

### 12.7 技术栈定稿总结

> **AirPaste 当前版本明确定位为：**
>
> - 单机 / 局域网工具
> - 无用户体系
> - 无外部依赖
> - 稳定性优先于功能丰富度
>
> 若未来转向公网、多用户产品，应重新设计：
> - 生命周期模型
> - 存储与一致性策略
> - 认证与安全模型

----|----|----|
| 语言 | Go | 强并发能力、可控内存模型、单文件部署 |
| HTTP | net/http | 足够稳定，避免额外依赖 |
| 并发模型 | goroutine + channel | 明确、可控 |
| 存储 | 本地文件系统 | 明确为缓存用途 |
| 配置 | 本地配置文件 / 环境变量 | 简单可控 |

### 12.2 前端技术栈（定稿）

**采用**
- React 18 + TypeScript + Vite
- 原生 CSS 或 TailwindCSS（二选一）

**说明**
- React + TS 用于提高前端代码可维护性
- Vite 构建速度快，配置简单
- UI 以功能性为主，不追求复杂动效

**明确不采用**
- ❌ React Query（不需要复杂远程状态同步）
- ❌ Framer Motion（非功能必需）
- ❌ 重型状态管理框架

---

## 十三、部署方式

- 单机部署
- 单 Go 服务进程
- 可选 Docker
- 不强制反向代理

---

## 十四、实现铁律（禁止违反）

1. 任何 >100MB 数据不得整体进入内存
2. 结构体中禁止出现长期存在的 `[]byte` 大字段
3. 所有磁盘数据必须能被内存索引引用
4. TTL 到期必须可完全回收
5. 宁可牺牲速度，也不允许服务失稳

---

**本 README.md 为 AirPaste 的最终设计说明文档，后续实现应严格遵循。**

