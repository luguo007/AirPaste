# AirPaste 手动测试指南

> 本文档面向初学者，详细介绍如何手动测试 AirPaste 后端 API。

---

## 目录

1. [环境准备](#1-环境准备)
2. [项目启动](#2-项目启动)
3. [测试工具介绍](#3-测试工具介绍)
4. [基础 API 测试](#4-基础-api-测试)
5. [文件上传测试](#5-文件上传测试)
6. [文件下载测试](#6-文件下载测试)
7. [高级测试](#7-高级测试)
8. [常见问题](#8-常见问题)

---

## 1. 环境准备

### 1.1 系统要求

- 操作系统：Linux / macOS / Windows (WSL2)
- Go 版本：1.22 或更高
- 终端工具：bash / zsh

### 1.2 检查 Go 环境

```bash
# 检查 Go 是否安装
go version
# 期望输出类似：go version go1.22.2 linux/amd64
```

### 1.3 项目目录结构

```
AirPaste_v1.0/
├── cmd/airpaste/main.go    # 程序入口
├── internal/               # 核心代码
├── test/                   # 测试目录（我们创建的）
│   ├── bin/airpaste       # 编译后的二进制
│   ├── data/              # 测试数据文件
│   ├── cache/             # 运行时缓存
│   ├── logs/              # 日志
│   └── scripts/           # 测试脚本
├── go.mod
└── README.md
```

---

## 2. 项目启动

### 2.1 编译项目

```bash
# 进入项目根目录
cd /home/lvguo/trae/AirPaste_v1.0

# 编译项目到 test/bin 目录
go build -o ./test/bin/airpaste ./cmd/airpaste

# 验证编译成功
ls -la ./test/bin/airpaste
# 应该看到一个约 8MB 的可执行文件
```

### 2.2 准备缓存目录

```bash
# 创建缓存目录
mkdir -p ./test/cache

# AirPaste 启动时会清空这个目录，这是设计行为
```

### 2.3 启动服务

**方式一：前台运行（推荐初学者）**

```bash
cd ./test

# 设置环境变量并启动
AIRPASTE_CACHE_DIR=./cache \
AIRPASTE_DEFAULT_TTL=10m \
AIRPASTE_CLEANUP_INTERVAL=30s \
./bin/airpaste
```

你会看到类似输出：
```
2026/01/29 10:00:00 Config loaded:
2026/01/29 10:00:00   Max Memory: 524288000 bytes
2026/01/29 10:00:00   Max Disk: 10737418240 bytes
2026/01/29 10:00:00   Large File Threshold: 104857600 bytes
2026/01/29 10:00:00   Default TTL: 10m0s
2026/01/29 10:00:00   Cleanup Interval: 30s
2026/01/29 10:00:00   Chunk Size: 16777216 bytes
2026/01/29 10:00:00   Upload Session TTL: 10m0s
2026/01/29 10:00:00   Max Uploads: 1
2026/01/29 10:00:00 Cache directory initialized: /path/to/cache (cleaned)
2026/01/29 10:00:00 Server starting on :8080
```

**方式二：后台运行**

```bash
AIRPASTE_CACHE_DIR=./cache ./bin/airpaste > ./logs/server.log 2>&1 &

# 查看是否启动成功
curl http://localhost:8080/
# 应该返回：AirPaste Server
```

### 2.4 环境变量说明

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `AIRPASTE_CACHE_DIR` | `/data/cache` | 缓存目录路径 |
| `AIRPASTE_DEFAULT_TTL` | `48h` | 条目默认生存时间 |
| `AIRPASTE_CLEANUP_INTERVAL` | `5m` | 清理任务间隔 |
| `AIRPASTE_MAX_UPLOADS` | `1` | 最大并发上传数 |
| `AIRPASTE_CHUNK_SIZE` | `16MB` | 分片大小 |
| `AIRPASTE_MAX_MEMORY` | `500MB` | 内存限制 |
| `AIRPASTE_MAX_DISK` | `10GB` | 磁盘限制 |

### 2.5 停止服务

```bash
# 如果前台运行，按 Ctrl+C

# 如果后台运行
pkill -f airpaste
# 或者
kill $(pgrep -f airpaste)
```

---

## 3. 测试工具介绍

### 3.1 curl - 命令行 HTTP 客户端

`curl` 是最常用的 API 测试工具，几乎所有 Linux/macOS 系统都预装。

**基本语法**：
```bash
curl [选项] URL
```

**常用选项**：

| 选项 | 说明 | 示例 |
|------|------|------|
| `-X` | 指定 HTTP 方法 | `-X POST`, `-X DELETE` |
| `-H` | 添加请求头 | `-H "Content-Type: application/json"` |
| `-d` | 发送请求体数据 | `-d '{"key":"value"}'` |
| `-s` | 静默模式（不显示进度） | `-s` |
| `-v` | 详细模式（显示请求/响应头） | `-v` |
| `-o` | 将响应保存到文件 | `-o output.txt` |
| `-w` | 自定义输出格式 | `-w "%{http_code}"` |
| `--data-binary` | 发送二进制数据 | `--data-binary @file.bin` |

### 3.2 jq - JSON 处理工具（可选）

`jq` 可以格式化和解析 JSON 响应。

```bash
# 安装 (Ubuntu/Debian)
sudo apt install jq

# 安装 (macOS)
brew install jq

# 使用示例
curl -s http://localhost:8080/api/items | jq .
```

### 3.3 查看 HTTP 状态码技巧

```bash
# 方法 1：只显示状态码
curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/

# 方法 2：同时显示响应和状态码
curl -s -w "\nHTTP Status: %{http_code}\n" http://localhost:8080/api/items

# 方法 3：详细模式查看完整请求/响应
curl -v http://localhost:8080/
```

---

## 4. 基础 API 测试

### 4.1 健康检查

**请求**：
```bash
curl http://localhost:8080/
```

**预期响应**：
```
AirPaste Server
```

**说明**：如果能看到这个响应，说明服务正常运行。

---

### 4.2 创建文本条目

**请求**：
```bash
curl -X POST \
  -H "Content-Type: application/json" \
  -d '{"content":"Hello, AirPaste!"}' \
  http://localhost:8080/api/items
```

**预期响应** (HTTP 201)：
```json
{
  "id": "item_1234567890",
  "type": "text",
  "title": "Hello, AirPaste!",
  "content": "Hello, AirPaste!",
  "size": 16,
  "mime_type": "text/plain",
  "storage": "memory",
  "created_at": "2026-01-29T10:00:00+08:00",
  "expires_at": "2026-01-31T10:00:00+08:00"
}
```

**解读**：
- `id`：条目的唯一标识符
- `type`：类型为 "text"
- `storage`：存储在内存中
- `expires_at`：过期时间（默认 48 小时后）

---

### 4.3 创建带自定义 TTL 的条目

```bash
curl -X POST \
  -H "Content-Type: application/json" \
  -d '{"content":"短期保存的内容","ttl":"5m"}' \
  http://localhost:8080/api/items
```

**说明**：`ttl` 参数支持的格式：
- `30s` - 30 秒
- `5m` - 5 分钟
- `2h` - 2 小时
- `24h` - 24 小时

---

### 4.4 获取条目列表

**请求**：
```bash
curl http://localhost:8080/api/items
```

**预期响应** (HTTP 200)：
```json
[
  {
    "id": "item_1234567890",
    "type": "text",
    "title": "Hello, AirPaste!",
    "size": 16,
    "mime_type": "text/plain",
    "storage": "memory",
    "created_at": "2026-01-29T10:00:00+08:00",
    "last_access_at": "2026-01-29T10:00:00+08:00",
    "expires_at": "2026-01-31T10:00:00+08:00"
  }
]
```

**使用 jq 格式化输出**：
```bash
curl -s http://localhost:8080/api/items | jq .
```

---

### 4.5 删除条目

```bash
# 先获取条目 ID
curl -s http://localhost:8080/api/items | jq '.[0].id'
# 输出: "item_1234567890"

# 删除该条目
curl -X DELETE http://localhost:8080/api/items/item_1234567890
```

**预期响应**：HTTP 204 No Content（没有响应体）

**验证删除成功**：
```bash
curl http://localhost:8080/api/items
# 应该返回空数组 []
```

---

### 4.6 错误处理测试

**测试空内容**：
```bash
curl -X POST \
  -H "Content-Type: application/json" \
  -d '{"content":""}' \
  http://localhost:8080/api/items
```

**预期响应** (HTTP 400)：
```json
{"error":"content is required"}
```

**测试无效 TTL**：
```bash
curl -X POST \
  -H "Content-Type: application/json" \
  -d '{"content":"test","ttl":"invalid"}' \
  http://localhost:8080/api/items
```

**预期响应** (HTTP 400)：
```json
{"error":"invalid TTL format"}
```

**测试删除不存在的条目**：
```bash
curl -X DELETE http://localhost:8080/api/items/nonexistent_id
```

**预期响应** (HTTP 404)：
```json
{"error":"item not found"}
```

---

## 5. 文件上传测试

文件上传使用分片机制，分为三个步骤：
1. 初始化上传（获取 upload_id）
2. 上传分片
3. 完成上传

### 5.1 准备测试文件

```bash
# 创建一个小测试文件
echo "This is a test file for AirPaste upload testing." > ./test/data/test.txt

# 创建一个 10MB 测试文件
dd if=/dev/urandom of=./test/data/medium.bin bs=1M count=10

# 查看文件大小
ls -la ./test/data/
```

### 5.2 初始化上传

```bash
# 获取文件大小
FILE_SIZE=$(stat -c%s ./test/data/test.txt)
echo "文件大小: $FILE_SIZE 字节"

# 初始化上传
curl -X POST \
  -H "Content-Type: application/json" \
  -d "{\"filename\":\"test.txt\",\"size\":$FILE_SIZE,\"mime_type\":\"text/plain\"}" \
  http://localhost:8080/api/upload/init
```

**预期响应** (HTTP 201)：
```json
{
  "upload_id": "upload_1234567890",
  "chunk_size": 16777216,
  "chunk_count": 1
}
```

**解读**：
- `upload_id`：上传会话标识，后续步骤需要使用
- `chunk_size`：每个分片的大小（16MB）
- `chunk_count`：需要上传的分片数量

### 5.3 上传分片

```bash
# 使用上一步获取的 upload_id
UPLOAD_ID="upload_1234567890"  # 替换为实际的 ID

# 上传分片（对于小文件，只有一个分片，索引为 0）
curl -X POST \
  --data-binary @./test/data/test.txt \
  "http://localhost:8080/api/upload/chunk?upload_id=$UPLOAD_ID&index=0"
```

**预期响应**：HTTP 204 No Content

### 5.4 完成上传

```bash
curl -X POST \
  -H "Content-Type: application/json" \
  -d "{\"upload_id\":\"$UPLOAD_ID\"}" \
  http://localhost:8080/api/upload/complete
```

**预期响应** (HTTP 201)：
```json
{
  "id": "item_9876543210",
  "type": "file",
  "title": "test.txt",
  "size": 50,
  "mime_type": "text/plain",
  "storage": "disk",
  "created_at": "2026-01-29T10:00:00+08:00",
  "expires_at": "2026-01-31T10:00:00+08:00"
}
```

### 5.5 完整上传脚本示例

```bash
#!/bin/bash
# 文件：upload_file.sh
# 用法：./upload_file.sh <文件路径>

FILE=$1
if [ ! -f "$FILE" ]; then
    echo "文件不存在: $FILE"
    exit 1
fi

FILENAME=$(basename "$FILE")
FILE_SIZE=$(stat -c%s "$FILE")
MIME_TYPE="application/octet-stream"

echo "上传文件: $FILENAME ($FILE_SIZE 字节)"

# Step 1: 初始化
echo "Step 1: 初始化上传..."
INIT_RESP=$(curl -s -X POST \
    -H "Content-Type: application/json" \
    -d "{\"filename\":\"$FILENAME\",\"size\":$FILE_SIZE,\"mime_type\":\"$MIME_TYPE\"}" \
    http://localhost:8080/api/upload/init)

echo "响应: $INIT_RESP"

UPLOAD_ID=$(echo "$INIT_RESP" | grep -oP '"upload_id":"[^"]*"' | cut -d'"' -f4)
CHUNK_SIZE=$(echo "$INIT_RESP" | grep -oP '"chunk_size":[0-9]*' | cut -d':' -f2)
CHUNK_COUNT=$(echo "$INIT_RESP" | grep -oP '"chunk_count":[0-9]*' | cut -d':' -f2)

echo "Upload ID: $UPLOAD_ID"
echo "Chunk Size: $CHUNK_SIZE"
echo "Chunk Count: $CHUNK_COUNT"

# Step 2: 上传分片
echo "Step 2: 上传分片..."
for ((i=0; i<CHUNK_COUNT; i++)); do
    echo "  上传分片 $((i+1))/$CHUNK_COUNT..."
    
    # 提取分片
    dd if="$FILE" of="/tmp/chunk_$i" bs=$CHUNK_SIZE skip=$i count=1 2>/dev/null
    
    # 上传分片
    CHUNK_CODE=$(curl -s -o /dev/null -w "%{http_code}" \
        -X POST --data-binary @"/tmp/chunk_$i" \
        "http://localhost:8080/api/upload/chunk?upload_id=$UPLOAD_ID&index=$i")
    
    rm -f "/tmp/chunk_$i"
    
    if [ "$CHUNK_CODE" != "204" ]; then
        echo "  分片上传失败: HTTP $CHUNK_CODE"
        exit 1
    fi
    echo "  分片 $((i+1)) 完成"
done

# Step 3: 完成上传
echo "Step 3: 完成上传..."
COMPLETE_RESP=$(curl -s -X POST \
    -H "Content-Type: application/json" \
    -d "{\"upload_id\":\"$UPLOAD_ID\"}" \
    http://localhost:8080/api/upload/complete)

echo "完成响应: $COMPLETE_RESP"
echo "上传成功！"
```

使用方法：
```bash
chmod +x upload_file.sh
./upload_file.sh ./test/data/medium.bin
```

### 5.6 取消上传

如果上传过程中需要取消：

```bash
curl -X POST \
  -H "Content-Type: application/json" \
  -d "{\"upload_id\":\"$UPLOAD_ID\"}" \
  http://localhost:8080/api/upload/abort
```

**预期响应**：HTTP 204 No Content

---

## 6. 文件下载测试

### 6.1 下载文件

```bash
# 获取文件条目 ID
FILE_ID=$(curl -s http://localhost:8080/api/items | \
    grep -oP '"id":"item_[^"]*"[^}]*"type":"file"' | \
    head -1 | grep -oP '"id":"[^"]*"' | cut -d'"' -f4)

echo "文件 ID: $FILE_ID"

# 下载文件
curl -o downloaded_file.txt \
  "http://localhost:8080/api/files/$FILE_ID/download"

# 验证下载
ls -la downloaded_file.txt
cat downloaded_file.txt
```

### 6.2 查看响应头

```bash
curl -I "http://localhost:8080/api/files/$FILE_ID/download"
```

**预期输出**：
```
HTTP/1.1 200 OK
Content-Type: text/plain
Content-Length: 50
Content-Disposition: attachment; filename="test.txt"
```

### 6.3 错误场景测试

**下载不存在的文件**：
```bash
curl http://localhost:8080/api/files/nonexistent/download
```

**预期响应** (HTTP 404)：
```json
{"error":"file not found"}
```

**下载文本条目（非文件类型）**：
```bash
# 先创建一个文本条目
curl -s -X POST \
  -H "Content-Type: application/json" \
  -d '{"content":"I am text, not file"}' \
  http://localhost:8080/api/items

# 获取文本条目 ID
TEXT_ID=$(curl -s http://localhost:8080/api/items | \
    grep -oP '"id":"item_[^"]*"[^}]*"type":"text"' | \
    head -1 | grep -oP '"id":"[^"]*"' | cut -d'"' -f4)

# 尝试下载
curl "http://localhost:8080/api/files/$TEXT_ID/download"
```

**预期响应** (HTTP 400)：
```json
{"error":"item is not a file"}
```

---

## 7. 高级测试

### 7.1 并发上传限制测试

默认配置下，最多允许 1 个并发上传。

```bash
# 第一个上传（成功）
curl -s -X POST \
  -H "Content-Type: application/json" \
  -d '{"filename":"file1.bin","size":1000000,"mime_type":"application/octet-stream"}' \
  http://localhost:8080/api/upload/init
# 应该返回 201

# 第二个上传（失败 - 超过限制）
curl -s -X POST \
  -H "Content-Type: application/json" \
  -d '{"filename":"file2.bin","size":1000000,"mime_type":"application/octet-stream"}' \
  http://localhost:8080/api/upload/init
# 应该返回 429
```

**修改并发限制**：
```bash
AIRPASTE_MAX_UPLOADS=3 ./bin/airpaste
```

### 7.2 TTL 过期测试

```bash
# 创建一个 30 秒后过期的条目
curl -X POST \
  -H "Content-Type: application/json" \
  -d '{"content":"This will expire soon","ttl":"30s"}' \
  http://localhost:8080/api/items

# 立即查看列表
curl -s http://localhost:8080/api/items | jq length
# 应该返回 1

# 等待 35 秒
sleep 35

# 再次查看列表
curl -s http://localhost:8080/api/items | jq length
# 应该返回 0（条目已过期删除）
```

### 7.3 内存监控

```bash
# 获取服务 PID
PID=$(pgrep -f airpaste)

# 查看内存使用
grep VmRSS /proc/$PID/status
# 输出类似：VmRSS:     12345 kB

# 持续监控
watch -n 1 "grep VmRSS /proc/$PID/status"
```

### 7.4 磁盘使用监控

```bash
# 查看缓存目录使用情况
du -sh ./test/cache/

# 查看缓存目录内容
ls -laR ./test/cache/
```

---

## 8. 常见问题

### Q1: 服务启动失败，提示端口被占用

```
Server failed to start: listen tcp :8080: bind: address already in use
```

**解决方案**：
```bash
# 查找占用端口的进程
lsof -i :8080

# 结束该进程
kill <PID>

# 或者使用其他端口（需要修改代码）
```

### Q2: curl 命令返回空白

**可能原因**：
1. 服务未启动
2. URL 错误

**排查步骤**：
```bash
# 检查服务是否运行
curl -v http://localhost:8080/

# 检查进程
ps aux | grep airpaste
```

### Q3: 上传文件后列表看不到

**可能原因**：
- 只完成了 init 和 chunk，没有调用 complete

**解决方案**：
确保完整执行三步：
1. `POST /api/upload/init`
2. `POST /api/upload/chunk`（所有分片）
3. `POST /api/upload/complete`

### Q4: 文件下载返回 404

**可能原因**：
- 条目 ID 错误
- 条目已过期被删除
- 使用了文本条目的 ID

**排查步骤**：
```bash
# 检查条目列表
curl -s http://localhost:8080/api/items | jq .

# 确认使用正确的文件类型条目 ID
```

### Q5: 如何查看服务日志

**前台运行**：直接在终端查看输出

**后台运行**：
```bash
# 查看日志文件
tail -f ./test/logs/server.log

# 或者实时查看
tail -100f ./test/logs/server.log
```

---

## 附录：测试检查清单

完成以下测试项目以验证后端功能：

- [ ] 服务启动成功，访问 `/` 返回 "AirPaste Server"
- [ ] 创建文本条目成功
- [ ] 获取条目列表成功
- [ ] 删除条目成功
- [ ] 初始化文件上传成功
- [ ] 上传分片成功
- [ ] 完成上传成功
- [ ] 下载文件成功
- [ ] 取消上传成功
- [ ] 并发限制生效（返回 429）
- [ ] TTL 过期后条目自动删除
- [ ] 错误请求返回正确的错误信息

---

**祝测试愉快！** 🎉
