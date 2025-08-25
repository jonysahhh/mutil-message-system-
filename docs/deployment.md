# 部署指南

## 系统要求

### 硬件要求

- **CPU**: 2核心以上
- **内存**: 4GB以上
- **存储**: 20GB以上可用空间
- **网络**: 稳定的网络连接

### 软件要求

- **操作系统**: Linux (Ubuntu 20.04+, CentOS 7+) 或 macOS
- **Go**: 1.19+
- **PostgreSQL**: 12+
- **Redis**: 6+
- **Docker**: 20.10+ (可选)
- **Docker Compose**: 1.29+ (可选)

## 环境准备

### 1. 安装Go

```bash
# 下载并安装Go
wget https://golang.org/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz

# 设置环境变量
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
echo 'export GOPATH=$HOME/go' >> ~/.bashrc
source ~/.bashrc

# 验证安装
go version
```

### 2. 安装PostgreSQL

```bash
# Ubuntu/Debian
sudo apt update
sudo apt install postgresql postgresql-contrib

# CentOS/RHEL
sudo yum install postgresql-server postgresql-contrib
sudo postgresql-setup initdb

# 启动服务
sudo systemctl start postgresql
sudo systemctl enable postgresql

# 创建数据库和用户
sudo -u postgres psql
CREATE DATABASE multi_message_system;
CREATE USER mms_user WITH PASSWORD 'your_password';
GRANT ALL PRIVILEGES ON DATABASE multi_message_system TO mms_user;
\q
```

### 3. 安装Redis

```bash
# Ubuntu/Debian
sudo apt install redis-server

# CentOS/RHEL
sudo yum install redis

# 启动服务
sudo systemctl start redis
sudo systemctl enable redis

# 验证安装
redis-cli ping
```

## 编译部署

### 1. 克隆代码

```bash
git clone https://github.com/your-org/multi-message-system.git
cd multi-message-system/backend
```

### 2. 安装依赖

```bash
go mod download
go mod tidy
```

### 3. 配置文件

创建配置文件 `configs/config.yaml`:

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  mode: "release"
  read_timeout: "30s"
  write_timeout: "30s"
  idle_timeout: "60s"

database:
  host: "localhost"
  port: 5432
  user: "mms_user"
  password: "your_password"
  dbname: "multi_message_system"
  sslmode: "disable"
  max_open_conns: 100
  max_idle_conns: 10
  conn_max_lifetime: "1h"

redis:
  host: "localhost"
  port: 6379
  password: ""
  db: 0
  pool_size: 10
  min_idle_conns: 5

jwt:
  secret_key: "your-super-secret-jwt-key-change-in-production"
  expire_time: "24h"
  issuer: "multi-message-system"

logger:
  level: "info"
  format: "json"
  output: "stdout"

queue:
  worker_count: 10
  max_retry: 3
  retry_delay: "30s"

monitoring:
  enabled: true
  metrics_interval: "1m"
  alert_enabled: true

channels:
  email:
    timeout: "30s"
    max_retries: 3
  sms:
    timeout: "10s"
    max_retries: 2
  webhook:
    timeout: "15s"
    max_retries: 3
```

### 4. 数据库迁移

```bash
# 运行数据库迁移
go run cmd/migrate/main.go up

# 或者使用make命令（如果有Makefile）
make migrate-up
```

### 5. 编译应用

```bash
# 编译
go build -o bin/server cmd/server/main.go

# 或者使用make命令
make build
```

### 6. 运行应用

```bash
# 直接运行
./bin/server

# 或者使用go run
go run cmd/server/main.go
```

## Docker部署

### 1. 使用Docker Compose（推荐）

创建 `docker-compose.yml`:

```yaml
version: '3.8'

services:
  app:
    build:
      context: .
      dockerfile: Dockerfile
    ports:
      - "8080:8080"
    environment:
      - DATABASE_HOST=postgres
      - REDIS_HOST=redis
    depends_on:
      - postgres
      - redis
    volumes:
      - ./configs:/app/configs
      - ./logs:/app/logs
    restart: unless-stopped

  postgres:
    image: postgres:14
    environment:
      POSTGRES_DB: multi_message_system
      POSTGRES_USER: mms_user
      POSTGRES_PASSWORD: your_password
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./scripts/init.sql:/docker-entrypoint-initdb.d/init.sql
    ports:
      - "5432:5432"
    restart: unless-stopped

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    restart: unless-stopped

  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx/nginx.conf:/etc/nginx/nginx.conf
      - ./nginx/ssl:/etc/nginx/ssl
    depends_on:
      - app
    restart: unless-stopped

volumes:
  postgres_data:
  redis_data:
```

创建 `Dockerfile`:

```dockerfile
# 构建阶段
FROM golang:1.21-alpine AS builder

WORKDIR /app

# 安装依赖
COPY go.mod go.sum ./
RUN go mod download

# 复制源码
COPY . .

# 编译应用
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server cmd/server/main.go

# 运行阶段
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app

# 复制编译好的应用
COPY --from=builder /app/server .
COPY --from=builder /app/configs ./configs

# 创建非root用户
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

USER appuser

EXPOSE 8080

CMD ["./server"]
```

### 2. 启动服务

```bash
# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f app

# 停止服务
docker-compose down
```

## 生产环境配置

### 1. Nginx反向代理

创建 `nginx/nginx.conf`:

```nginx
events {
    worker_connections 1024;
}

http {
    upstream app {
        server app:8080;
    }

    server {
        listen 80;
        server_name your-domain.com;
        return 301 https://$server_name$request_uri;
    }

    server {
        listen 443 ssl http2;
        server_name your-domain.com;

        ssl_certificate /etc/nginx/ssl/cert.pem;
        ssl_certificate_key /etc/nginx/ssl/key.pem;

        location / {
            proxy_pass http://app;
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
            proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
            proxy_set_header X-Forwarded-Proto $scheme;
        }

        location /api/v1/ws/ {
            proxy_pass http://app;
            proxy_http_version 1.1;
            proxy_set_header Upgrade $http_upgrade;
            proxy_set_header Connection "upgrade";
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
            proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
            proxy_set_header X-Forwarded-Proto $scheme;
        }
    }
}
```

### 2. 系统服务配置

创建 `systemd` 服务文件 `/etc/systemd/system/multi-message-system.service`:

```ini
[Unit]
Description=Multi-Channel Message System
After=network.target postgresql.service redis.service

[Service]
Type=simple
User=mms
Group=mms
WorkingDirectory=/opt/multi-message-system
ExecStart=/opt/multi-message-system/bin/server
Restart=always
RestartSec=5
Environment=GIN_MODE=release

[Install]
WantedBy=multi-user.target
```

启动服务：

```bash
sudo systemctl daemon-reload
sudo systemctl enable multi-message-system
sudo systemctl start multi-message-system
sudo systemctl status multi-message-system
```

### 3. 日志管理

配置日志轮转 `/etc/logrotate.d/multi-message-system`:

```
/opt/multi-message-system/logs/*.log {
    daily
    missingok
    rotate 30
    compress
    delaycompress
    notifempty
    create 644 mms mms
    postrotate
        systemctl reload multi-message-system
    endscript
}
```

### 4. 监控配置

使用Prometheus监控：

```yaml
# prometheus.yml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'multi-message-system'
    static_configs:
      - targets: ['localhost:8080']
    metrics_path: '/metrics'
```

## 性能优化

### 1. 数据库优化

```sql
-- 创建索引
CREATE INDEX idx_messages_status ON messages(status);
CREATE INDEX idx_messages_created_at ON messages(created_at);
CREATE INDEX idx_messages_recipient ON messages(recipient);
CREATE INDEX idx_send_records_message_id ON send_records(message_id);

-- 配置PostgreSQL
-- postgresql.conf
shared_buffers = 256MB
effective_cache_size = 1GB
work_mem = 4MB
maintenance_work_mem = 64MB
max_connections = 200
```

### 2. Redis优化

```conf
# redis.conf
maxmemory 512mb
maxmemory-policy allkeys-lru
save 900 1
save 300 10
save 60 10000
```

### 3. 应用优化

```yaml
# config.yaml
database:
  max_open_conns: 100
  max_idle_conns: 20
  conn_max_lifetime: "1h"

redis:
  pool_size: 20
  min_idle_conns: 10

queue:
  worker_count: 20
  batch_size: 100
```

## 安全配置

### 1. 防火墙设置

```bash
# 只开放必要端口
sudo ufw allow 22/tcp
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw enable
```

### 2. SSL证书

```bash
# 使用Let's Encrypt
sudo apt install certbot
sudo certbot certonly --standalone -d your-domain.com
```

### 3. 环境变量

```bash
# 敏感信息使用环境变量
export JWT_SECRET_KEY="your-super-secret-key"
export DB_PASSWORD="your-db-password"
export REDIS_PASSWORD="your-redis-password"
```

## 备份策略

### 1. 数据库备份

```bash
#!/bin/bash
# backup.sh
DATE=$(date +%Y%m%d_%H%M%S)
pg_dump -h localhost -U mms_user multi_message_system > backup_${DATE}.sql
gzip backup_${DATE}.sql

# 保留30天的备份
find /backup -name "backup_*.sql.gz" -mtime +30 -delete
```

### 2. 配置文件备份

```bash
# 备份配置文件
tar -czf config_backup_$(date +%Y%m%d).tar.gz configs/
```

## 故障排除

### 1. 常见问题

**数据库连接失败**:
```bash
# 检查数据库状态
sudo systemctl status postgresql
# 检查连接
psql -h localhost -U mms_user -d multi_message_system
```

**Redis连接失败**:
```bash
# 检查Redis状态
sudo systemctl status redis
# 测试连接
redis-cli ping
```

**应用启动失败**:
```bash
# 查看日志
journalctl -u multi-message-system -f
# 检查配置文件
./bin/server --config-check
```

### 2. 性能问题

```bash
# 查看系统资源
top
htop
iostat -x 1

# 查看数据库性能
SELECT * FROM pg_stat_activity;
SELECT * FROM pg_stat_user_tables;
```

### 3. 日志分析

```bash
# 查看错误日志
grep "ERROR" /opt/multi-message-system/logs/app.log
# 查看慢查询
grep "slow" /opt/multi-message-system/logs/app.log
```
