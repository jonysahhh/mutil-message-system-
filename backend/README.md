# 多渠道消息转发系统 - 后端

企业级多渠道消息转发系统的Go后端实现，支持邮件、短信、推送、Webhook等多种发送渠道。

## 功能特性

- 🚀 **高性能**: 基于Go和Gin框架，支持高并发处理
- 🔄 **多渠道**: 支持邮件、短信、推送、Webhook等多种发送渠道
- 🎯 **智能路由**: 基于规则的智能消息路由分发
- 📝 **模板引擎**: 支持动态模板渲染和格式转换
- 🔒 **安全认证**: JWT认证 + RBAC权限控制
- 📊 **监控告警**: 完整的监控指标和告警机制
- 🐳 **容器化**: 支持Docker部署
- 📚 **API文档**: 自动生成的Swagger API文档

## 技术栈

- **Web框架**: Gin
- **数据库**: PostgreSQL + Redis
- **ORM**: GORM
- **消息队列**: Redis Streams
- **配置管理**: Viper
- **日志**: Logrus
- **监控**: Prometheus + Grafana
- **文档**: Swagger
- **容器化**: Docker + Docker Compose

## 快速开始

### 环境要求

- Go 1.21+
- PostgreSQL 12+
- Redis 6+
- Docker & Docker Compose (可选)

### 本地开发

1. **克隆项目**
```bash
git clone <repository-url>
cd multi-message-system/backend
```

2. **安装依赖**
```bash
make deps
```

3. **启动数据库服务**
```bash
docker-compose up -d postgres redis
```

4. **运行数据库迁移**
```bash
make migrate-up
```

5. **生成API文档**
```bash
make swag
```

6. **启动应用**
```bash
make run
```

应用将在 `http://localhost:8080` 启动

### Docker部署

1. **使用Docker Compose启动完整环境**
```bash
docker-compose up -d
```

这将启动以下服务：
- 应用服务: http://localhost:8080
- PostgreSQL: localhost:5432
- Redis: localhost:6379
- Prometheus: http://localhost:9090
- Grafana: http://localhost:3000 (admin/admin)

## 项目结构

```
backend/
├── cmd/                    # 应用入口
│   └── server/
│       └── main.go
├── internal/               # 内部包
│   ├── config/            # 配置管理
│   ├── database/          # 数据库连接
│   ├── handler/           # HTTP处理器
│   ├── middleware/        # 中间件
│   ├── model/             # 数据模型
│   ├── repository/        # 数据访问层
│   ├── router/            # 路由配置
│   ├── service/           # 业务逻辑层
│   └── logger/            # 日志管理
├── pkg/                   # 公共包
│   ├── channels/          # 渠道适配器
│   ├── queue/             # 消息队列
│   ├── template/          # 模板引擎
│   └── utils/             # 工具函数
├── configs/               # 配置文件
├── migrations/            # 数据库迁移
├── docs/                  # API文档
├── scripts/               # 脚本文件
├── monitoring/            # 监控配置
├── docker-compose.yml     # Docker编排
├── Dockerfile            # Docker镜像
├── Makefile              # 构建脚本
└── README.md             # 项目说明
```

## API文档

启动应用后，访问以下地址查看API文档：
- Swagger UI: http://localhost:8080/swagger/index.html
- API JSON: http://localhost:8080/swagger/doc.json

## 配置说明

主要配置文件位于 `configs/config.yaml`，支持环境变量覆盖：

```yaml
server:
  port: 8080
  mode: debug

database:
  host: localhost
  port: 5432
  user: postgres
  password: password
  dbname: multi_message_system

redis:
  host: localhost
  port: 6379
  
# ... 更多配置
```

环境变量格式：`MMS_<SECTION>_<KEY>`，例如：
- `MMS_SERVER_PORT=8080`
- `MMS_DATABASE_HOST=localhost`

## 开发指南

### 添加新的发送渠道

1. 在 `pkg/channels/` 下创建新的适配器
2. 实现 `Channel` 接口
3. 在服务中注册新渠道

### 数据库迁移

```bash
# 创建新迁移
make migrate-create name=add_new_table

# 执行迁移
make migrate-up

# 回滚迁移
make migrate-down
```

### 运行测试

```bash
# 运行所有测试
make test

# 运行测试并生成覆盖率报告
make test-coverage
```

## 监控和运维

### 健康检查

- 应用健康检查: `GET /health`
- 数据库连接检查: `GET /health/db`
- Redis连接检查: `GET /health/redis`

### 监控指标

系统提供以下Prometheus指标：
- HTTP请求数量和延迟
- 消息处理数量和状态
- 数据库连接池状态
- 队列长度和处理速度

### 日志

应用使用结构化JSON日志，包含以下字段：
- `timestamp`: 时间戳
- `level`: 日志级别
- `message`: 日志消息
- `request_id`: 请求ID（用于链路追踪）

## 部署说明

### 生产环境部署

1. **构建生产镜像**
```bash
make docker-build
```

2. **配置环境变量**
```bash
export MMS_SERVER_MODE=release
export MMS_DATABASE_HOST=your-db-host
export MMS_REDIS_HOST=your-redis-host
```

3. **运行容器**
```bash
docker run -d -p 8080:8080 multi-message-system:1.0.0
```

### 性能调优

- 调整数据库连接池大小
- 配置Redis连接池
- 设置合适的队列工作者数量
- 启用HTTP/2和gzip压缩

## 贡献指南

1. Fork项目
2. 创建功能分支
3. 提交更改
4. 推送到分支
5. 创建Pull Request

## 许可证

MIT License
