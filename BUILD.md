# 构建与打包指南

本文档介绍如何构建和打包 ginstarter 项目。

## 目录

- [环境要求](#环境要求)
- [快速开始](#快速开始)
  - [方式一：Docker（推荐）](#方式一docker推荐)
  - [方式二：本地构建](#方式二本地构建)
- [Makefile 构建（推荐）](#makefile-构建推荐)
- [手动构建](#手动构建)
- [交叉编译](#交叉编译)
- [打包分发](#打包分发)
- [Docker 构建](#docker-构建)
  - [环境配置](#环境配置)
  - [开发环境](#开发环境)
  - [生产环境](#生产环境)
  - [数据库备份与恢复](#数据库备份与恢复)

---

## 环境要求

- Go 1.21+
- Make（可选，用于 Makefile 构建）
- Docker（可选，用于容器化构建）

---

## 快速开始

### 方式一：Docker（推荐）

```bash
# 克隆项目
git clone <your-repo-url>
cd ginstarter

# 1. 复制环境变量配置
cp .env.example .env

# 2. 启动开发依赖服务（MySQL、Redis、RabbitMQ）
make docker-dev-up

# 3. 安装 air（首次）
go install github.com/air-verse/air@latest

# 4. 运行应用（热重载）
air
```

### 方式二：本地构建

```bash
# 克隆项目
git clone <your-repo-url>
cd ginstarter

# 安装依赖
go mod download

# 本地构建
go build -o ginstarter main.go

# 运行
./ginstarter -env=dev
```

---

## Makefile 构建（推荐）

项目提供了完整的 Makefile，简化构建流程。

### 查看所有可用命令

```bash
make help
```

### 常用构建命令

| 命令 | 说明 | 输出文件 |
|------|------|----------|
| `make build` | 当前平台构建 | `./ginstarter` |
| `make build-linux` | Linux AMD64 | `./dist/ginstarter-linux-amd64` |
| `make build-mac` | macOS AMD64 | `./dist/ginstarter-darwin-amd64` |
| `make build-mac-arm` | macOS ARM64 | `./dist/ginstarter-darwin-arm64` |
| `make build-windows` | Windows AMD64 | `./dist/ginstarter-windows-amd64.exe` |
| `make build-all` | 全平台构建 | `./dist/` 目录下所有平台 |

### 打包命令

```bash
# 构建并打包（含配置文件）
make package

# 输出：dist/ginstarter-v1.0.0-linux-amd64.tar.gz
```

### 开发命令

```bash
# 开发环境运行
make run

# 生产环境运行
make run-prod

# 生成 Swagger 文档
make swagger

# 运行测试
make test

# 格式化代码
make fmt

# 代码检查
make lint

# 清理构建产物
make clean
```

---

## 手动构建

### 基础构建

```bash
# 最简单的构建
go build -o ginstarter main.go

# 带版本信息的构建
go build -ldflags "-X main.Version=v1.0.0" -o ginstarter main.go
```

### 带详细版本信息的构建

```bash
VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "v1.0.0")
BUILD_TIME=$(date +"%Y-%m-%d %H:%M:%S")
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

go build \
  -ldflags "-X main.Version=$VERSION -X main.BuildTime='$BUILD_TIME' -X main.GitCommit=$GIT_COMMIT" \
  -o ginstarter main.go
```

---

## 交叉编译

### 常用平台

```bash
# Linux AMD64
GOOS=linux GOARCH=amd64 go build -o ginstarter-linux main.go

# Linux ARM64（用于云服务器）
GOOS=linux GOARCH=arm64 go build -o ginstarter-linux-arm64 main.go

# macOS AMD64（Intel 芯片）
GOOS=darwin GOARCH=amd64 go build -o ginstarter-mac main.go

# macOS ARM64（M1/M2 芯片）
GOOS=darwin GOARCH=arm64 go build -o ginstarter-mac-arm main.go

# Windows AMD64
GOOS=windows GOARCH=amd64 go build -o ginstarter.exe main.go
```

### 其他平台

```bash
# FreeBSD
GOOS=freebsd GOARCH=amd64 go build -o ginstarter-freebsd main.go

# OpenBSD
GOOS=openbsd GOARCH=amd64 go build -o ginstarter-openbsd main.go

# 32 位 Linux（老旧设备）
GOOS=linux GOARCH=386 go build -o ginstarter-linux-386 main.go
```

### 查看支持的所有平台

```bash
go tool dist list
```

---

## 打包分发

### 手动打包

```bash
# 创建发布目录
VERSION="v1.0.0"
mkdir -p dist/ginstarter-${VERSION}

# 复制文件
cp ginstarter dist/ginstarter-${VERSION}/
cp -r config dist/ginstarter-${VERSION}/
cp README.md BUILD.md SWAGGER_GUIDE.md dist/ginstarter-${VERSION}/ 2>/dev/null || true

# 创建启动脚本
cat > dist/ginstarter-${VERSION}/start.sh << 'EOF'
#!/bin/bash
./ginstarter -env=prod
EOF
chmod +x dist/ginstarter-${VERSION}/start.sh

# 压缩
cd dist
tar -czf ginstarter-${VERSION}-linux-amd64.tar.gz ginstarter-${VERSION}/

# 查看结果
ls -lh ginstarter-${VERSION}-linux-amd64.tar.gz
```

### 目录结构

打包后的目录结构：

```
ginstarter-v1.0.0/
├── ginstarter          # 可执行文件
├── config/              # 配置文件
│   ├── dev.yaml
│   └── prod.yaml
├── README.md            # 项目说明
├── BUILD.md             # 构建说明
├── SWAGGER_GUIDE.md     # Swagger 使用指南
└── start.sh             # 启动脚本
```

---

## Docker 构建

项目提供了完整的 Docker 支持，包括多环境配置和一键部署。

### 环境配置

```bash
# 1. 复制环境变量配置
cp .env.example .env

# 2. 根据需要修改 .env 文件
# 主要配置项：
# - JWT_SECRET: JWT 密钥（生产环境必须修改）
# - MYSQL_ROOT_PASSWORD: MySQL root 密码
# - REDIS_PASSWORD: Redis 密码（可选）
# - RABBITMQ_USER/PASS: RabbitMQ 账号
```

### 开发环境（推荐）

开发环境使用 `docker-compose.dev.yml`，仅启动依赖服务（MySQL、Redis、RabbitMQ），应用使用本地 Air 热重载运行。

```bash
# 启动开发依赖服务
make docker-dev-up

# 或者使用 docker-compose 命令
docker-compose -f docker-compose.dev.yml up -d

# 查看服务状态
make docker-ps

# 查看日志
make docker-dev-logs

# 停止服务
make docker-dev-down
```

开发环境启动后：
- MySQL: `localhost:3306` (root/123456)
- Redis: `localhost:6379` (无密码)
- RabbitMQ: `localhost:5672`，管理界面 http://localhost:15672 (guest/guest)

然后本地运行应用：
```bash
# 安装 air（首次）
go install github.com/air-verse/air@latest

# 运行（支持热重载）
air
```

### 生产环境

生产环境使用 `docker-compose.yml`，启动完整应用栈。

```bash
# 启动生产环境
make docker-prod-up

# 或者
docker-compose up -d

# 查看日志
make docker-prod-logs

# 停止
make docker-prod-down
```

生产环境包含：
- **app**: Go 应用服务
- **mysql**: MySQL 8.0 数据库
- **redis**: Redis 7 缓存
- **rabbitmq**: RabbitMQ 消息队列

### 带 Nginx 的生产环境

```bash
# 启动生产环境 + Nginx 反向代理
make docker-prod-up-with-nginx

# 或者
docker-compose --profile with-nginx up -d
```

访问：
- 应用: http://localhost (通过 Nginx)
- RabbitMQ 管理: http://localhost:15672

### 使用 Makefile 管理 Docker

| 命令 | 说明 |
|------|------|
| `make docker-dev-up` | 启动开发依赖服务 |
| `make docker-dev-down` | 停止开发依赖服务 |
| `make docker-dev-logs` | 查看开发服务日志 |
| `make docker-prod-up` | 启动生产环境 |
| `make docker-prod-down` | 停止生产环境 |
| `make docker-prod-up-with-nginx` | 启动生产环境 + Nginx |
| `make docker-ps` | 查看所有容器状态 |
| `make docker-rebuild` | 重新构建并启动 |
| `make docker-shell` | 进入应用容器 |
| `make docker-app-logs` | 查看应用日志 |
| `make docker-clean` | 清理所有 Docker 资源 |

### 数据库备份与恢复

```bash
# 备份数据库
make docker-db-backup
# 输出: ./storage/backups/backup_YYYYMMDD_HHMMSS.sql

# 恢复数据库
make docker-db-restore FILE=backup_20240101_120000.sql
```

### 手动构建 Docker 镜像

```bash
# 构建生产镜像
docker build -t ginstarter:v1.0.0 -t ginstarter:latest .

# 构建开发镜像
docker build -f Dockerfile.dev -t ginstarter:dev .

# 运行单容器
docker run -d \
  -p 8080:8080 \
  -v $(pwd)/config:/app/config \
  -v $(pwd)/storage/logs:/app/storage/logs \
  -e APP_SERVER_PORT=8080 \
  -e APP_MYSQL_HOST=host.docker.internal \
  --name ginstarter \
  ginstarter:latest

# 查看日志
docker logs -f ginstarter
```

### Dockerfile 说明

#### Dockerfile（生产环境）
- 多阶段构建，优化镜像大小
- 使用非 root 用户运行（安全）
- 包含健康检查
- 仅包含编译后的二进制文件和配置

#### Dockerfile.dev（开发环境）
- 包含开发工具（air、swag）
- 支持热重载
- 源码挂载，修改即时生效

### Docker Compose 配置文件说明

| 文件 | 用途 |
|------|------|
| `docker-compose.dev.yml` | 开发环境，仅依赖服务 |
| `docker-compose.yml` | 生产环境，完整应用栈 |
| `docker-compose.override.yml` | 本地开发覆盖配置 |

---

## CI/CD 示例

### GitHub Actions

```yaml
name: Build and Release

on:
  push:
    tags:
      - 'v*'

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      
      - name: Build
        run: make build-all
      
      - name: Create Release
        uses: softprops/action-gh-release@v1
        with:
          files: dist/*
```

---

## 常见问题

### 1. 构建失败：缺少依赖

```bash
# 重新下载依赖
go mod tidy
go mod download
```

### 2. 交叉编译失败

确保没有使用 CGO 依赖的库：

```bash
# 禁用 CGO
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ginstarter main.go
```

### 3. 减小二进制体积

```bash
# 使用 -ldflags="-s -w" 去除调试信息
go build -ldflags="-s -w" -o ginstarter main.go

# 使用 UPX 压缩（可选）
upx -9 ginstarter
```

### 4. 权限问题

```bash
# Linux/macOS 添加执行权限
chmod +x ginstarter

# 以 root 运行（如果需要）
sudo ./ginstarter -env=prod
```

---

## 版本管理

### 语义化版本

- `v1.0.0` - 主要版本
- `v1.1.0` - 次要版本（新增功能）
- `v1.1.1` - 补丁版本（Bug 修复）

### 构建时注入版本信息

```go
// main.go
var (
    Version   = "dev"
    BuildTime = "unknown"
    GitCommit = "unknown"
)

func main() {
    fmt.Printf("Version: %s, BuildTime: %s, GitCommit: %s\n", 
        Version, BuildTime, GitCommit)
    // ...
}
```

---

## 相关文档

- [README.md](./README.md) - 项目介绍
- [SWAGGER_GUIDE.md](./SWAGGER_GUIDE.md) - API 文档使用指南
