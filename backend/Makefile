.PHONY: build run test clean docker-build docker-run migrate-up migrate-down swag

# 应用名称
APP_NAME=multi-message-system
VERSION=1.0.0

# Go相关变量
GOCMD=go
GOBUILD=$(GOCMD) build
GORUN=$(GOCMD) run
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
WIRE=wire

# 构建目录
BUILD_DIR=build
BINARY_NAME=$(APP_NAME)
BINARY_UNIX=$(BINARY_NAME)_unix

# 默认目标
all: wire test build

# 生成Wire依赖注入代码
wire:
	cd internal/wire && $(WIRE)

# 构建应用
build:
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) -v ./cmd/server

# 构建Linux版本
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY_UNIX) -v ./cmd/server

# 运行应用
run:
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) -v ./cmd/server
	./$(BUILD_DIR)/$(BINARY_NAME)

# 运行测试
test:
	$(GOTEST) -v ./...

# 运行测试并生成覆盖率报告
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out

# 清理构建文件
clean:
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)

# 下载依赖
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# 更新依赖
update-deps:
	$(GOGET) -u ./...
	$(GOMOD) tidy

# 生成Swagger文档
swag:
	swag init -g cmd/server/main.go -o docs

# 数据库迁移 - 向上
migrate-up:
	migrate -path migrations -database "postgres://postgres:password@localhost:5432/multi_message_system?sslmode=disable" up

# 数据库迁移 - 向下
migrate-down:
	migrate -path migrations -database "postgres://postgres:password@localhost:5432/multi_message_system?sslmode=disable" down

# 创建新的迁移文件
migrate-create:
	migrate create -ext sql -dir migrations -seq $(name)

# Docker构建
docker-build:
	docker build -t $(APP_NAME):$(VERSION) .

# Docker运行
docker-run:
	docker run -p 8080:8080 $(APP_NAME):$(VERSION)

# 格式化代码
fmt:
	$(GOCMD) fmt ./...

# 代码检查
vet:
	$(GOCMD) vet ./...

# 安装开发工具
install-tools:
	$(GOGET) -u github.com/swaggo/swag/cmd/swag
	$(GOGET) -u github.com/golang-migrate/migrate/v4/cmd/migrate

# 开发环境启动
dev: deps swag run

# 生产环境构建
prod: test build-linux

# 帮助信息
help:
	@echo "Available commands:"
	@echo "  build         - Build the application"
	@echo "  build-linux   - Build for Linux"
	@echo "  run           - Build and run the application"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage"
	@echo "  clean         - Clean build files"
	@echo "  deps          - Download dependencies"
	@echo "  update-deps   - Update dependencies"
	@echo "  swag          - Generate Swagger docs"
	@echo "  migrate-up    - Run database migrations up"
	@echo "  migrate-down  - Run database migrations down"
	@echo "  migrate-create- Create new migration (use: make migrate-create name=migration_name)"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Run Docker container"
	@echo "  fmt           - Format code"
	@echo "  vet           - Run go vet"
	@echo "  install-tools - Install development tools"
	@echo "  dev           - Start development environment"
	@echo "  prod          - Production build"
