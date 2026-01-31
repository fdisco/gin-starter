# Gin Starter Project

一个基于 Go 语言 Gin 框架的 Web 项目启动模板，涵盖了企业级 Web 开发的常见功能场景，可作为新项目的基础架构。

## 🎯 项目目标

本项目提供了一套完整的 Gin 框架基础架构，可用于：

- RESTful API 设计与实现
- 路由管理与中间件使用
- 数据库操作（GORM）
- 配置管理与日志记录
- 用户认证与授权（JWT）
- 参数校验与错误处理
- API 文档自动生成（Swagger）

## 🛠️ 技术栈

| 技术 | 用途 |
|------|------|
| [Gin](https://github.com/gin-gonic/gin) | Web 框架（核心） |
| [GORM](https://gorm.io/) | ORM 框架 |
| [Viper](https://github.com/spf13/viper) | 配置管理 |
| [Zap](https://github.com/uber-go/zap) | 日志库 |
| [JWT](https://github.com/golang-jwt/jwt) | 身份认证 |
| [Swaggo](https://github.com/swaggo/swag) | API 文档 |

## 📁 项目结构

```
.
├── config/                   # 配置文件
│   ├── config.go             # 配置加载逻辑
│   ├── dev.yaml              # 开发环境配置
│   └── prod.yaml             # 生产环境配置
├── internal/                 # 内部代码
│   ├── handler/              # HTTP 处理器（Controller）
│   ├── service/              # 业务逻辑层
│   ├── repository/           # 数据访问层
│   ├── model/                # 数据模型
│   ├── middleware/           # 中间件
│   └── pkg/                  # 内部工具包
├── pkg/                      # 公共工具包
│   ├── logger/               # 日志工具
│   ├── response/             # 统一响应封装
│   └── validator/            # 参数校验
├── scripts/                  # 脚本文件
│   ├── mysql-init/           # MySQL 初始化脚本
│   └── nginx/                # Nginx 配置
├── storage/                  # 存储文件
│   └── logs/                 # 日志文件
├── docs/                     # API 文档（Swagger）
├── test/                     # 测试文件
├── .air.toml                 # Air 热重载配置
├── .env.example              # 环境变量示例
├── docker-compose.yml        # Docker Compose 生产环境
├── docker-compose.dev.yml    # Docker Compose 开发环境
├── docker-compose.override.yml # Docker Compose 本地覆盖配置
├── Dockerfile                # 生产环境 Dockerfile
├── Dockerfile.dev            # 开发环境 Dockerfile
├── main.go                   # 入口文件
├── Makefile                  # 构建脚本
├── go.mod
├── go.sum
├── README.md                 # 项目说明
├── BUILD.md                  # 构建指南
└── SWAGGER_GUIDE.md          # Swagger 使用指南
```

## 🚀 快速开始

### 环境要求

- Go 1.21+（本地开发）
- Docker & Docker Compose（推荐）
- Make（可选，用于快捷命令）

### 方式一：Docker 快速启动（推荐）

#### 1. 克隆项目并准备环境

```bash
# 克隆项目
git clone <your-repo-url>
cd gin-starter

# 复制环境变量配置
cp .env.example .env

# 根据需要修改 .env 文件
```

#### 2. 启动开发环境

```bash
# 使用 Makefile 一键启动依赖服务（MySQL、Redis、RabbitMQ）
make docker-dev-up

# 或者使用 docker-compose 命令
docker-compose -f docker-compose.dev.yml up -d
```

服务启动后：
- MySQL: `localhost:3306`
- Redis: `localhost:6379`
- RabbitMQ: `localhost:5672`，管理界面: http://localhost:15672 (guest/guest)

#### 3. 本地运行应用（热重载）

```bash
# 安装 air（热重载工具）
go install github.com/air-verse/air@latest

# 使用 air 运行（支持热重载）
air

# 或者使用 go run
go run main.go -env=dev
```

#### 4. 启动生产环境（完整 Docker 部署）

```bash
# 启动完整生产环境（包含应用和所有依赖）
make docker-prod-up

# 或者带 Nginx 反向代理
make docker-prod-up-with-nginx
```

### 方式二：本地开发

```bash
# 1. 克隆项目
git clone <your-repo-url>
cd gin-starter

# 2. 安装依赖
go mod download

# 3. 复制并修改配置（如需要）
# cp config/dev.yaml config/local.yaml

# 4. 运行项目
go run main.go -env=dev

# 或使用 air 热重载（推荐开发环境）
air
```

服务启动后，访问 http://localhost:8080/ping 验证服务是否正常运行。

## 📚 学习路线

### Phase 1: 基础功能

- [x] 项目初始化与目录结构
- [x] 基础路由与请求处理
- [x] JSON/XML 响应格式
- [x] 查询参数与表单数据绑定

### Phase 2: 进阶功能

- [x] 路由分组与中间件
- [x] 自定义日志中间件（Zap）
- [x] 全局错误处理与 Recovery
- [x] 统一响应封装
- [x] 参数校验（binding & validation）
- [x] API 文档（Swagger）

### Phase 3: 数据持久化（待开发）

- [ ] 数据库连接配置（GORM）
- [ ] 模型定义与迁移
- [ ] CRUD 操作实现
- [ ] 事务处理

### Phase 4: 工程化实践（待开发）

- [x] 分层架构设计（handler/service/repository）
- [ ] JWT 认证与授权
- [x] 配置文件管理（Viper）
- [x] 日志收集与分级（Zap）

### Phase 5: 高级特性

- [x] API 文档自动生成（Swagger）
- [x] Docker 容器化部署
- [x] Nginx 反向代理
- [ ] 限流与熔断
- [ ] 单元测试与接口测试

## 📝 API 示例

### 基础路由

```go
// GET /ping - 健康检查
// Response: {"message": "pong"}

// GET /users - 获取用户列表
// GET /users/:id - 获取单个用户
// POST /users - 创建用户
// PUT /users/:id - 更新用户
// DELETE /users/:id - 删除用户
```

详细 API 文档请访问：`http://localhost:8080/swagger/index.html`

## 🐳 Docker 命令速查

```bash
# 开发环境（仅依赖服务）
make docker-dev-up            # 启动开发依赖（MySQL/Redis/RabbitMQ）
make docker-dev-down          # 停止开发依赖
make docker-dev-logs          # 查看开发服务日志

# 生产环境（完整应用栈）
make docker-prod-up           # 启动生产环境
make docker-prod-down         # 停止生产环境
make docker-prod-up-with-nginx # 启动生产环境 + Nginx

# 其他常用命令
make docker-ps                # 查看所有容器状态
make docker-rebuild           # 重新构建并启动
make docker-shell             # 进入应用容器
make docker-app-logs          # 查看应用日志
make docker-clean             # 清理所有 Docker 资源（⚠️谨慎使用）

# 数据库操作
make docker-db-backup         # 备份数据库
make docker-db-restore FILE=backup_xxx.sql  # 恢复数据库
```

## 🔧 常用命令

```bash
# 查看所有可用命令
make help

# 本地运行
go run main.go -env=dev       # 开发模式
go run main.go -env=prod      # 生产模式

# 或使用 Makefile
make run                      # 开发模式
make run-prod                 # 生产模式

# 构建
make build                    # 当前平台
make build-linux              # Linux AMD64
make build-all                # 所有平台

# 测试与代码质量
go test ./...
make test
make swagger                  # 生成 API 文档
make fmt                      # 格式化代码
make lint                     # 代码检查

# 构建可执行文件
go build -o server main.go

# 格式化代码
gofmt -w .

# 检查代码规范
golangci-lint run
```

## 📖 参考资料

- [Gin 官方文档](https://gin-gonic.com/docs/)
- [GORM 指南](https://gorm.io/docs/)
- [Go 语言圣经](https://books.studygolang.com/gopl-zh/)
- [Uber Go 风格指南](https://github.com/uber-go/guide)

## 📄 License

MIT License

---

> 💡 提示：这是一个模板项目，可根据实际需求修改和扩展功能。
