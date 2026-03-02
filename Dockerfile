# ==============================================================================
# 阶段 1: 构建前端
# ==============================================================================
FROM node:20-alpine AS frontend-builder

WORKDIR /frontend

# 复制前端依赖文件
COPY frontend/package.json frontend/package-lock.json ./

# 安装依赖
RUN npm ci --silent

# 复制前端源码
COPY frontend/ .

# 构建前端
RUN npm run build

# ==============================================================================
# 阶段 2: 构建后端
# ==============================================================================
FROM golang:1.22-alpine AS backend-builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o airpaste ./cmd/airpaste

# ==============================================================================
# 阶段 3: 运行时镜像
# ==============================================================================
FROM node:20-alpine

# 安装必要的依赖（添加 nginx 和 openssl）
RUN apk --no-cache add ca-certificates tzdata supervisor nginx openssl

# 创建必要目录
RUN mkdir -p /var/log/supervisor /app /frontend /data/cache /data/certs /var/log/nginx /run/nginx

WORKDIR /app

# 复制后端二进制文件
COPY --from=backend-builder /app/airpaste .

# 复制前端构建产物和配置
COPY --from=frontend-builder /frontend/dist /frontend/dist
COPY --from=frontend-builder /frontend/package.json /frontend/
COPY --from=frontend-builder /frontend/vite.config.ts /frontend/
COPY --from=frontend-builder /frontend/node_modules /frontend/node_modules

# 复制 nginx 配置
COPY nginx.conf /etc/nginx/nginx.conf

# 创建启动脚本（生成自签名证书 + 启动 supervisord）
RUN cat > /app/start.sh << 'EOF'
#!/bin/sh

# 生成自签名证书（如果不存在）
if [ ! -f /data/certs/server.crt ]; then
    echo "Generating self-signed certificate..."
    openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
        -keyout /data/certs/server.key \
        -out /data/certs/server.crt \
        -subj "/C=CN/ST=Local/L=Local/O=AirPaste/CN=localhost" \
        -addext "subjectAltName=DNS:localhost,IP:127.0.0.1"
    echo "Certificate generated successfully."
fi

# 启动 supervisord
exec /usr/bin/supervisord -c /etc/supervisord.conf
EOF
RUN chmod +x /app/start.sh

# Supervisord 配置（添加 nginx）
RUN cat > /etc/supervisord.conf << 'EOF'
[supervisord]
nodaemon=true
logfile=/var/log/supervisor/supervisord.log
pidfile=/var/run/supervisord.pid

[program:backend]
command=/app/airpaste
directory=/app
autostart=true
autorestart=true
stdout_logfile=/dev/stdout
stdout_logfile_maxbytes=0
stderr_logfile=/dev/stderr
stderr_logfile_maxbytes=0
environment=AIRPASTE_CACHE_DIR="/data/cache"

[program:frontend]
command=npm run preview -- --host 0.0.0.0 --port 5173
directory=/frontend
autostart=true
autorestart=true
stdout_logfile=/dev/stdout
stdout_logfile_maxbytes=0
stderr_logfile=/dev/stderr
stderr_logfile_maxbytes=0

[program:nginx]
command=/usr/sbin/nginx -g "daemon off;"
autostart=true
autorestart=true
stdout_logfile=/dev/stdout
stdout_logfile_maxbytes=0
stderr_logfile=/dev/stderr
stderr_logfile_maxbytes=0
EOF

# 设置数据卷
VOLUME ["/data/cache", "/data/certs"]

# 暴露端口：443 (HTTPS) 和 80 (HTTP 重定向)
EXPOSE 443 80

# 健康检查
HEALTHCHECK --interval=30s --timeout=10s --start-period=15s --retries=3 \
    CMD wget --no-check-certificate --spider -q https://localhost/ || exit 1

CMD ["/app/start.sh"]
