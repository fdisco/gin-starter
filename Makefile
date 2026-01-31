# Go Template Project Makefile

# 变量定义
APP_NAME=ginstarter
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "v1.0.0")
BUILD_TIME=$(shell date +"%Y-%m-%d %H:%M:%S")
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildTime='$(BUILD_TIME)' -X main.GitCommit=$(GIT_COMMIT)"

# 默认目标
.PHONY: all build build-linux build-mac build-windows clean run test swagger docker docker-dev docker-compose-up docker-compose-down

all: build

# 本地构建（当前平台）
build:
	@echo "Building $(APP_NAME) $(VERSION)..."
	go build $(LDFLAGS) -o $(APP_NAME) main.go
	@echo "Build complete: ./$(APP_NAME)"

# Linux 构建
build-linux:
	@echo "Building for Linux amd64..."
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o dist/$(APP_NAME)-linux-amd64 main.go
	@echo "Build complete: ./dist/$(APP_NAME)-linux-amd64"

# macOS 构建
build-mac:
	@echo "Building for macOS amd64..."
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o dist/$(APP_NAME)-darwin-amd64 main.go
	@echo "Build complete: ./dist/$(APP_NAME)-darwin-amd64"

# macOS ARM (M1/M2) 构建
build-mac-arm:
	@echo "Building for macOS arm64..."
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o dist/$(APP_NAME)-darwin-arm64 main.go
	@echo "Build complete: ./dist/$(APP_NAME)-darwin-arm64"

# Windows 构建
build-windows:
	@echo "Building for Windows amd64..."
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o dist/$(APP_NAME)-windows-amd64.exe main.go
	@echo "Build complete: ./dist/$(APP_NAME)-windows-amd64.exe"

# 构建所有平台
build-all: clean build-linux build-mac build-mac-arm build-windows
	@echo "All builds complete!"
	@ls -lh dist/

# 压缩打包（带配置和文档）
package: build
	@echo "Packaging..."
	@mkdir -p dist/$(APP_NAME)-$(VERSION)
	@cp $(APP_NAME) dist/$(APP_NAME)-$(VERSION)/
	@cp -r config dist/$(APP_NAME)-$(VERSION)/
	@cp README.md SWAGGER_GUIDE.md dist/$(APP_NAME)-$(VERSION)/ 2>/dev/null || true
	@cd dist && tar -czf $(APP_NAME)-$(VERSION)-$(shell go env GOOS)-$(shell go env GOARCH).tar.gz $(APP_NAME)-$(VERSION)
	@rm -rf dist/$(APP_NAME)-$(VERSION)
	@echo "Package complete: ./dist/$(APP_NAME)-$(VERSION)-$(shell go env GOOS)-$(shell go env GOARCH).tar.gz"

# 运行开发环境
run:
	go run main.go -env=dev

# 运行生产环境
run-prod:
	go run main.go -env=prod

# 清理构建产物
clean:
	@echo "Cleaning..."
	@rm -f $(APP_NAME) server
	@rm -rf dist/
	@echo "Clean complete!"

# 运行测试
test:
	go test -v ./...

# 生成 Swagger 文档
swagger:
	@echo "Generating Swagger docs..."
	@which swag > /dev/null || go install github.com/swaggo/swag/cmd/swag@latest
	swag init --parseDependency --parseInternal
	@echo "Swagger docs generated!"

# 格式化代码
fmt:
	go fmt ./...

# 代码检查
lint:
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run

# Docker 构建
docker:
	docker build -t $(APP_NAME):$(VERSION) -t $(APP_NAME):latest .

# Docker 运行
docker-run:
	docker run -p 8080:8080 -v $(PWD)/config:/app/config $(APP_NAME):latest

# ===========================================
# Docker Compose 命令
# ===========================================

# 启动开发环境（仅依赖服务，本地运行应用）
docker-dev-up:
	@echo "Starting development dependencies (MySQL, Redis, RabbitMQ)..."
	docker-compose -f docker-compose.dev.yml up -d
	@echo "Development services started!"
	@echo "MySQL: localhost:3306"
	@echo "Redis: localhost:6379"
	@echo "RabbitMQ: localhost:5672, Management: http://localhost:15672"

# 停止开发环境
docker-dev-down:
	@echo "Stopping development dependencies..."
	docker-compose -f docker-compose.dev.yml down
	@echo "Development services stopped!"

# 查看开发环境日志
docker-dev-logs:
	docker-compose -f docker-compose.dev.yml logs -f

# 启动生产环境（完整应用栈）
docker-prod-up:
	@echo "Starting production environment..."
	docker-compose up -d
	@echo "Production environment started!"
	@echo "App: http://localhost:8080"
	@echo "RabbitMQ Management: http://localhost:15672"

# 停止生产环境
docker-prod-down:
	@echo "Stopping production environment..."
	docker-compose down
	@echo "Production environment stopped!"

# 查看生产环境日志
docker-prod-logs:
	docker-compose logs -f

# 启动带 Nginx 的生产环境
docker-prod-up-with-nginx:
	@echo "Starting production environment with Nginx..."
	docker-compose --profile with-nginx up -d
	@echo "Production environment with Nginx started!"
	@echo "Nginx: http://localhost"

# 停止带 Nginx 的生产环境
docker-prod-down-with-nginx:
	docker-compose --profile with-nginx down

# 查看所有容器状态
docker-ps:
	@echo "=== Production Containers ==="
	docker-compose ps
	@echo ""
	@echo "=== Development Containers ==="
	docker-compose -f docker-compose.dev.yml ps

# 清理所有 Docker 资源（谨慎使用）
docker-clean:
	@echo "Stopping and removing all containers..."
	docker-compose -f docker-compose.dev.yml down -v 2>/dev/null || true
	docker-compose down -v 2>/dev/null || true
	@echo "Removing unused images..."
	docker images -q $(APP_NAME) | xargs -r docker rmi 2>/dev/null || true
	@echo "Docker cleanup complete!"

# 重新构建并启动生产环境
docker-rebuild:
	docker-compose down
	docker-compose up -d --build

# 进入应用容器
docker-shell:
	docker-compose exec app /bin/sh

# 查看应用日志
docker-app-logs:
	docker-compose logs -f app

# 数据库备份
docker-db-backup:
	@mkdir -p ./storage/backups
	@BACKUP_FILE="backup_$$(date +%Y%m%d_%H%M%S).sql"
	docker-compose exec mysql mysqldump -u root -p${MYSQL_ROOT_PASSWORD:-gin_template123} gin_template > ./storage/backups/$$BACKUP_FILE
	@echo "Database backup created: ./storage/backups/$$BACKUP_FILE"

# 数据库恢复
docker-db-restore:
	@if [ -z "$(FILE)" ]; then \
		echo "Usage: make docker-db-restore FILE=backup_20240101_120000.sql"; \
		exit 1; \
	fi
	docker-compose exec -T mysql mysql -u root -p${MYSQL_ROOT_PASSWORD:-gin_template123} gin_template < ./storage/backups/$(FILE)
	@echo "Database restored from: ./storage/backups/$(FILE)"

# 查看版本信息
version:
	@echo "Version: $(VERSION)"
	@echo "Build Time: $(BUILD_TIME)"
	@echo "Git Commit: $(GIT_COMMIT)"

# 帮助信息
help:
	@echo "Available targets:"
	@echo ""
	@echo "=== Build Commands ==="
	@echo "  make build          - Build for current platform"
	@echo "  make build-linux    - Build for Linux amd64"
	@echo "  make build-mac      - Build for macOS amd64"
	@echo "  make build-mac-arm  - Build for macOS arm64 (M1/M2)"
	@echo "  make build-windows  - Build for Windows amd64"
	@echo "  make build-all      - Build for all platforms"
	@echo "  make package        - Build and package with config"
	@echo ""
	@echo "=== Development Commands ==="
	@echo "  make run            - Run in development mode"
	@echo "  make run-prod       - Run in production mode"
	@echo "  make test           - Run tests"
	@echo "  make swagger        - Generate Swagger docs"
	@echo "  make fmt            - Format code"
	@echo "  make lint           - Run linter"
	@echo ""
	@echo "=== Docker Commands ==="
	@echo "  make docker                   - Build Docker image"
	@echo "  make docker-run               - Run Docker container"
	@echo "  make docker-dev-up            - Start dev dependencies (MySQL/Redis/RabbitMQ)"
	@echo "  make docker-dev-down          - Stop dev dependencies"
	@echo "  make docker-dev-logs          - View dev dependencies logs"
	@echo "  make docker-prod-up           - Start full production stack"
	@echo "  make docker-prod-down         - Stop production stack"
	@echo "  make docker-prod-logs         - View production logs"
	@echo "  make docker-prod-up-with-nginx - Start production with Nginx"
	@echo "  make docker-ps                - Show all container status"
	@echo "  make docker-clean             - Clean all Docker resources"
	@echo "  make docker-rebuild           - Rebuild and restart production"
	@echo "  make docker-shell             - Enter app container shell"
	@echo "  make docker-app-logs          - View app container logs"
	@echo "  make docker-db-backup         - Backup MySQL database"
	@echo "  make docker-db-restore        - Restore MySQL database (FILE=xxx.sql)"
	@echo ""
	@echo "=== Other Commands ==="
	@echo "  make clean          - Clean build artifacts"
	@echo "  make version        - Show version info"
	@echo "  make help           - Show this help message"
