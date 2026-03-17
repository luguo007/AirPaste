# AirPaste Docker 部署指南

---

## 快速开始

```bash
# 构建镜像
docker build -t airpaste:latest .

# 运行容器
docker run -d \
  --name airpaste \
  -p 443:443 \
  -p 80:80 \
  -v airpaste_data:/data/cache \
  -v airpaste_certs:/data/certs \
  airpaste:latest

# 访问
# 浏览器打开 https://localhost （首次访问需接受自签名证书警告）
```

---

## 架构说明

```
┌──────────────────────────────────────────────────────┐
│                    Docker 容器                        │
│  ┌────────────────────────────────────────────────┐  │
│  │ Nginx (TLS 终结)                                │  │
│  │ 端口: 443 (HTTPS) / 80 (HTTP→HTTPS重定向)       │  │
│  │ 自签名证书: /data/certs/                        │  │
│  └────────────────────────────────────────────────┘  │
│                    ↓                ↓                 │
│  ┌─────────────────────┐  ┌─────────────────────┐    │
│  │ 后端 (Go)           │  │ 前端 (Vite Preview) │    │
│  │ 端口: 8080          │  │ 端口: 5173          │    │
│  │ 路径: /api          │  │ 路径: /             │    │
│  └─────────────────────┘  └─────────────────────┘    │
└──────────────────────────────────────────────────────┘
```

---

## Docker Compose

### 基础配置

```yaml
services:
  airpaste:
    build: .
    container_name: airpaste
    restart: unless-stopped
    ports:
      - "443:443"
      - "80:80"
    volumes:
      - airpaste_data:/data/cache
      - airpaste_certs:/data/certs

volumes:
  airpaste_data:
  airpaste_certs:
```

### 带环境变量配置

```yaml
services:
  airpaste:
    build: .
    container_name: airpaste
    restart: unless-stopped
    ports:
      - "443:443"
      - "80:80"
    volumes:
      - airpaste_data:/data/cache
      - airpaste_certs:/data/certs
    environment:
      - AIRPASTE_MAX_MEMORY=1073741824    # 1GB 内存上限
      - AIRPASTE_MAX_DISK=21474836480     # 20GB 磁盘上限
      - AIRPASTE_DEFAULT_TTL=24h          # 24小时过期
      - AIRPASTE_CLEANUP_INTERVAL=10m     # 10分钟清理间隔

volumes:
  airpaste_data:
  airpaste_certs:
```

启动命令：
```bash
docker compose up -d
```

---

## 自签名证书

容器首次启动时会自动生成自签名证书：
- 证书路径: `/data/certs/server.crt`
- 密钥路径: `/data/certs/server.key`
- 有效期: 365 天

**使用自定义证书**：将您的证书挂载到 `/data/certs/` 目录：
```bash
docker run -d \
  --name airpaste \
  -p 443:443 \
  -v /path/to/your/certs:/data/certs:ro \
  -v airpaste_data:/data/cache \
  airpaste:latest
```

---

## 环境变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `AIRPASTE_CACHE_DIR` | `/data/cache` | 缓存目录 |
| `AIRPASTE_MAX_MEMORY` | `524288000` | 内存上限 (500MB) |
| `AIRPASTE_MAX_DISK` | `10737418240` | 磁盘上限 (10GB) |
| `AIRPASTE_DEFAULT_TTL` | `48h` | 默认对象过期时间 |
| `AIRPASTE_CLEANUP_INTERVAL` | `5m` | 后台强制清理扫描间隔 |
| `AIRPASTE_MAX_UPLOADS` | `1` | 默认最大并发上传数（保障设备稳定性） |

---

## 查看日志

```bash
docker logs -f airpaste
```
