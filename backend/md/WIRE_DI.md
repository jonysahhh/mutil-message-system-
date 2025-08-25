# Wire 依赖注入使用指南

本项目使用 Google Wire 进行依赖注入，自动生成依赖关系，避免手动创建大量的结构体。

## 什么是 Wire？

Wire 是 Google 开发的 Go 语言依赖注入工具，它在编译时生成依赖注入代码，而不是在运行时进行反射。这带来了以下优势：

- **编译时验证**：依赖关系在编译时验证，避免运行时错误
- **性能优异**：没有运行时反射开销
- **代码可读**：生成的代码清晰易懂
- **类型安全**：完全类型安全的依赖注入

## 项目结构

```
internal/
├── wire/
│   ├── wire.go          # Wire 配置文件
│   └── wire_gen.go      # Wire 生成的代码（自动生成）
├── repository/          # 数据访问层
├── service/            # 业务逻辑层
└── handler/            # HTTP 处理层
```

## Wire 配置说明

### 1. Provider Sets

在 `internal/wire/wire.go` 中定义了不同层的 Provider 集合：

```go
// AuthSet Auth层的Provider集合
var AuthSet = wire.NewSet(
    ProvideJWTManager,
    auth.NewPermissionManager,
)

// RepositorySet Repository层的Provider集合
var RepositorySet = wire.NewSet(
    repository.NewUserRepository,
    repository.NewMessageRepository,
    repository.NewChannelRepository,
    // ... 其他 repositories
)

// ServiceSet Service层的Provider集合
var ServiceSet = wire.NewSet(
    service.NewUserService,
    service.NewMessageService,
    service.NewChannelService,
    // ... 其他 services
)

// HandlerSet Handler层的Provider集合
var HandlerSet = wire.NewSet(
    handler.NewUserHandler,
    handler.NewMessageHandler,
    handler.NewChannelHandler,
    // ... 其他 handlers
)
```

### 2. 自定义 Providers

对于需要特殊配置的依赖，可以创建自定义 Provider：

```go
// ProvideJWTManager 提供JWT管理器
func ProvideJWTManager() *auth.JWTManager {
    return auth.NewJWTManager(
        "your-super-secret-jwt-key-change-in-production",
        24*time.Hour,
        "multi-message-system",
    )
}
```

### 3. 依赖注入函数

Wire 会根据配置生成依赖注入函数：

```go
// InitializeHandlers 初始化所有Handler
func InitializeHandlers(db *gorm.DB, rdb *redis.Client) (*Handlers, error) {
    wire.Build(
        ProviderSet,
        wire.Struct(new(Handlers), "*"),
    )
    return &Handlers{}, nil
}
```

## 使用方法

### 1. 安装 Wire

```bash
go get github.com/google/wire/cmd/wire
go install github.com/google/wire/cmd/wire
```

### 2. 生成依赖注入代码

```bash
# 方法1：使用 Makefile
make wire

# 方法2：直接使用 wire 命令
cd internal/wire && wire
```

### 3. 在应用中使用

```go
func main() {
    // 初始化数据库和Redis
    db, err := database.Init(config.ConfigInstance.Database)
    rdb := redis.NewClient(&redis.Options{...})
    
    // 使用Wire初始化所有Handler
    handlers, err := wire.InitializeHandlers(db, rdb)
    if err != nil {
        log.Fatal("Failed to initialize handlers:", err)
    }
    
    // 使用注入的handlers创建路由
    app, err := NewApplication(db, rdb, handlers)
}
```

## 添加新的依赖

### 1. 添加新的 Repository

1. 创建 Repository 结构体和构造函数
2. 在 `wire.go` 的 `RepositorySet` 中添加构造函数
3. 重新生成 Wire 代码

```go
// 在 RepositorySet 中添加
var RepositorySet = wire.NewSet(
    repository.NewUserRepository,
    repository.NewNewRepository,  // 新增
    // ... 其他 repositories
)
```

### 2. 添加新的 Service

```go
// 在 ServiceSet 中添加
var ServiceSet = wire.NewSet(
    service.NewUserService,
    service.NewNewService,  // 新增
    // ... 其他 services
)
```

### 3. 添加新的 Handler

```go
// 在 HandlerSet 中添加
var HandlerSet = wire.NewSet(
    handler.NewUserHandler,
    handler.NewNewHandler,  // 新增
    // ... 其他 handlers
)

// 在 Handlers 结构体中添加字段
type Handlers struct {
    UserHandler *handler.UserHandler
    NewHandler  *handler.NewHandler  // 新增
    // ... 其他 handlers
}
```

## 最佳实践

### 1. 构造函数设计

- 构造函数应该只接收必要的依赖
- 使用接口而不是具体类型作为参数
- 构造函数应该返回接口类型

```go
// 好的设计
func NewUserService(repo UserRepository, db *gorm.DB) UserService {
    return &userService{repo: repo, db: db}
}

// 避免的设计
func NewUserService(db *gorm.DB, redis *redis.Client, logger *log.Logger, config *Config) *UserService {
    // 太多依赖
}
```

### 2. Provider 组织

- 按层次组织 Provider Sets
- 相关的 Provider 放在同一个 Set 中
- 使用描述性的 Set 名称

### 3. 错误处理

- Wire 生成的函数会返回错误
- 在应用启动时检查依赖注入错误
- 使用有意义的错误消息

## 调试技巧

### 1. 查看生成的代码

Wire 生成的 `wire_gen.go` 文件显示了完整的依赖关系图，可以帮助理解依赖是如何解析的。

### 2. 编译时错误

Wire 会在编译时检查依赖关系，如果有循环依赖或缺失依赖，会给出明确的错误信息。

### 3. 依赖图可视化

可以使用 `wire show` 命令查看依赖图：

```bash
cd internal/wire && wire show
```

## 常见问题

### Q: 如何处理循环依赖？

A: 重新设计接口，使用依赖倒置原则，或者将共同依赖提取到更高层。

### Q: 如何模拟依赖进行测试？

A: 使用接口定义依赖，在测试中提供 mock 实现。

### Q: Wire 生成的代码可以修改吗？

A: 不建议修改生成的代码，应该修改 `wire.go` 配置文件。

## 总结

Wire 依赖注入为项目带来了：

1. **自动化依赖管理**：不需要手动创建和连接依赖
2. **编译时安全**：依赖关系在编译时验证
3. **清晰的架构**：强制分层架构和依赖方向
4. **易于测试**：通过接口注入，便于单元测试
5. **性能优异**：无运行时反射开销

通过 Wire，我们实现了一个清晰、可维护、可测试的依赖注入系统。
