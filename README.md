<div align="center">

# 🚀 Gin Starter

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go)](https://golang.org)
[![Gin](https://img.shields.io/badge/Gin-1.9+-008ECF?style=flat-square)](https://gin-gonic.com/)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat-square&logo=docker)](https://www.docker.com/)
[![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)](LICENSE)

**🎯 一个基于 Go + Gin 的企业级 Web 项目启动模板**

[快速开始](#-快速开始) • [功能特性](#-功能特性) • [项目结构](#-项目结构) • [API 文档](#-api-文档) • [Docker 部署](#-docker-部署)

</div>

---

## ✨ 功能特性

### 🏗️ 核心框架
- **🌐 [Gin](https://github.com/gin-gonic/gin)** - 高性能 HTTP Web 框架
- **🔧 [GORM](https://gorm.io/)** - 功能强大的 ORM 框架
- **📋 [Viper](https://github.com/spf13/viper)** - 完整的配置管理解决方案

### 🛡️ 中间件支持
- **🔐 JWT 认证** - 基于 `golang-jwt/jwt` 的身份验证
- **📝 请求日志** - 结构化请求日志记录（Zap）
- **🛡️ 错误恢复** - 全局错误捕获与优雅降级
- **⚡ 统一响应** - 标准化 API 响应格式

### 📊 数据存储
- **🐬 MySQL** - 主数据库支持（GORM）
- **⚡ Redis** - 缓存与会话存储
- **📨 RabbitMQ** - 消息队列支持

### 🛠️ 开发工具
- **📖 Swagger** - 自动生成 API 文档
- **🔄 Air** - 热重载开发支持
- **🐳 Docker** - 完整的容器化支持（开发/生产环境）
- **🔧 Makefile** - 便捷的构建命令

### 📦 工程化
- **📁 分层架构** - Handler / Service / Repository 清晰分层
- **✅ 参数校验** - 基于 `go-playground/validator` 的请求校验
- **📝 日志系统** - Zap 高性能日志，支持多级别输出
- **🔒 安全配置** - 环境变量管理敏感信息

---

## 📁 项目结构

```
gin-starter/
├── 📂 config/                   # 配置文件
│   ├── config.go                # 配置加载逻辑
│   ├── dev.yaml                 # 🛠️ 开发环境配置
│   └── prod.yaml                # 🚀 生产环境配置
│
├── 📂 internal/                 # 内部代码（不对外暴露）
│   ├── 📂 handler/              # 🎯 HTTP 处理器（Controller）
│   ├── 📂 service/              # ⚙️ 业务逻辑层
│   ├── 📂 repository/           # 🗄️ 数据访问层
│   ├── 📂 model/                # 📊 数据模型
│   ├── 📂 middleware/           # 🛡️ 中间件
│   │   ├── jwt.go               # JWT 认证
│   │   ├── recovery.go          # 错误恢复
│   │   ├── request_log.go       # 请求日志
│   │   └── error_handler.go     # 错误处理
│   ├── 📂 pkg/                  # 📦 内部工具包
│   └── database/                # 💾 数据库连接（MySQL/Redis/RabbitMQ）
│
├── 📂 pkg/                      # 📦 公共工具包
│   ├── 📂 logger/               # 📝 日志工具（Zap）
│   ├── 📂 response/             # 📤 统一响应封装
│   ├── 📂 validator/            # ✅ 参数校验
│   └── 📂 jwt/                  # 🔐 JWT 工具
│
├── 📂 scripts/                  # 📜 脚本文件
│   ├── 📂 mysql-init/           # 🐬 MySQL 初始化脚本
│   └── 📂 nginx/                # 🌐 Nginx 配置
│
├── 📂 storage/                  # 💾 存储文件
│   ├── 📂 logs/                 # 📝 日志文件
│   └── 📂 backups/              # 💾 数据库备份
│
├── 📂 docs/                     # 📚 API 文档（Swagger 自动生成）
│   ├── swagger.json
│   ├── swagger.yaml
│   └── docs.go
│
├── 📂 test/                     # 🧪 测试文件
│
├── 🐳 docker-compose.yml        # 生产环境 Docker 配置
├── 🐳 docker-compose.dev.yml    # 开发环境 Docker 配置
├── 🐳 Dockerfile                # 生产镜像
├── 🐳 Dockerfile.dev            # 开发镜像
├── ⚙️ .air.toml                 # Air 热重载配置
├── 🔑 .env.example              # 环境变量示例
├── 🔨 Makefile                  # 构建脚本
├── 📝 README.md                 # 项目说明
├── 📖 SWAGGER_GUIDE.md          # Swagger 使用指南
└── 🏗️ main.go                   # 应用入口
```

---

## 🚀 快速开始

### 📋 环境要求

| 组件 | 版本 | 说明 |
|------|------|------|
| Go | 1.21+ | 必需 |
| Docker | 20.10+ | 推荐 |
| Docker Compose | 2.0+ | 推荐 |
| Make | - | 可选 |

### 🐳 方式一：Docker 快速启动（推荐 ⭐）

#### 1️⃣ 克隆项目

```bash
# 克隆仓库
git clone <your-repo-url>
cd gin-starter

# 复制环境变量配置
cp .env.example .env
```

#### 2️⃣ 启动开发依赖（MySQL + Redis + RabbitMQ）

```bash
# 🚀 一键启动所有依赖服务
make docker-dev-up

# 或者使用 docker-compose
docker-compose -f docker-compose.dev.yml up -d
```

服务启动后访问：
| 服务 | 地址 | 默认账号 |
|------|------|---------|
| 🐬 MySQL | `localhost:3306` | root / rootpass |
| ⚡ Redis | `localhost:6379` | 无密码 |
| 📨 RabbitMQ | `localhost:5672` | guest / guest |
| 📊 RabbitMQ 管理面板 | http://localhost:15672 | guest / guest |

#### 3️⃣ 运行应用（热重载 🔥）

```bash
# 安装 Air（首次）
go install github.com/air-verse/air@latest

# 🔄 热重载模式运行
air

# 或者普通模式
go run main.go -env=dev
```

#### 4️⃣ 验证启动

```bash
# 🏥 健康检查
curl http://localhost:8080/ping

# 📖 查看 API 文档
open http://localhost:8080/swagger/index.html
```

---

### 💻 方式二：本地开发

```bash
# 1️⃣ 安装依赖
go mod download

# 2️⃣ 确保本地有 MySQL/Redis（或使用 Docker 启动依赖）
make docker-dev-up

# 3️⃣ 运行
go run main.go -env=dev

# 或者使用 Air 热重载
air
```

---

### 🚀 方式三：生产部署

```bash
# 📦 启动完整生产环境（应用 + 所有依赖）
make docker-prod-up

# 🌐 或带 Nginx 反向代理
make docker-prod-up-with-nginx
```

---

## 🐳 Docker 命令速查

### 🛠️ 开发环境

```bash
make docker-dev-up            # 🚀 启动开发依赖（MySQL/Redis/RabbitMQ）
make docker-dev-down          # ⛔ 停止开发依赖
make docker-dev-logs          # 📜 查看开发服务日志
```

### 🚀 生产环境

```bash
make docker-prod-up           # 🚀 启动生产环境
make docker-prod-down         # ⛔ 停止生产环境
make docker-prod-up-with-nginx # 🌐 启动生产环境 + Nginx
make docker-prod-logs         # 📜 查看生产日志
```

### 🛠️ 管理命令

```bash
make docker-ps                # 📊 查看所有容器状态
make docker-rebuild           # 🔄 重新构建并启动
make docker-shell             # 🐚 进入应用容器
make docker-app-logs          # 📋 查看应用日志
make docker-clean             # 🧹 清理所有 Docker 资源（⚠️ 谨慎使用）
```

### 💾 数据库操作

```bash
make docker-db-backup         # 💾 备份数据库
make docker-db-restore FILE=backup_xxx.sql  # 📥 恢复数据库
```

---

## 🔨 常用命令

```bash
# 📖 查看所有可用命令
make help

# 🏃 本地运行
make run                      # 🛠️ 开发模式
go run main.go -env=dev       # 同上
make run-prod                 # 🚀 生产模式

# 🔨 构建
make build                    # 📦 当前平台
make build-linux              # 🐧 Linux AMD64
make build-mac                # 🍎 macOS AMD64
make build-windows            # 🪟 Windows AMD64
make build-all                # 🌍 所有平台

# 📝 代码质量
make test                     # 🧪 运行测试
make swagger                  # 📖 生成 API 文档
make fmt                      # ✨ 格式化代码
make lint                     # 🔍 代码检查

# 🧹 清理
make clean                    # 🗑️ 清理构建产物
```

---

## 📚 API 文档

### 📖 Swagger 文档

启动应用后访问：http://localhost:8080/swagger/index.html

### 🎯 示例接口

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| GET | `/ping` | 🏥 健康检查 | ❌ |
| GET | `/swagger/*any` | 📖 API 文档 | ❌ |
| POST | `/auth/login` | 🔐 用户登录 | ❌ |
| POST | `/auth/register` | 📝 用户注册 | ❌ |
| GET | `/auth/me` | 👤 获取当前用户 | ✅ |
| GET | `/demo/users` | 👥 用户列表演示 | ❌ |
| GET | `/demo/redis` | ⚡ Redis 测试 | ❌ |
| GET | `/demo/rabbitmq` | 📨 RabbitMQ 测试 | ❌ |

### 📤 响应格式

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "pong"
  }
}
```

---

## 📊 技术栈详情

### 🎯 核心依赖

| 技术 | 版本 | 用途 |
|------|------|------|
| [Gin](https://github.com/gin-gonic/gin) | v1.9+ | 🌐 Web 框架 |
| [GORM](https://gorm.io/) | v1.25+ | 🗄️ ORM 框架 |
| [Viper](https://github.com/spf13/viper) | v1.18+ | ⚙️ 配置管理 |
| [Zap](https://github.com/uber-go/zap) | v1.26+ | 📝 日志库 |
| [JWT](https://github.com/golang-jwt/jwt) | v5.2+ | 🔐 身份认证 |
| [Swaggo](https://github.com/swaggo/swag) | v1.16+ | 📖 API 文档 |
| [go-redis](https://github.com/redis/go-redis) | v9.4+ | ⚡ Redis 客户端 |
| [amqp091-go](https://github.com/rabbitmq/amqp091-go) | v1.9+ | 📨 RabbitMQ 客户端 |

### 🐳 基础设施

| 服务 | 版本 | 用途 |
|------|------|------|
| MySQL | 8.0 | 🐬 主数据库 |
| Redis | 7.x | ⚡ 缓存 |
| RabbitMQ | 3.x | 📨 消息队列 |
| Nginx | Alpine | 🌐 反向代理 |

---

## 📋 功能清单

### ✅ 已实现功能

- [x] 🏗️ 项目初始化与分层目录结构
- [x] 🌐 RESTful API 路由设计
- [x] 📝 统一响应封装（JSON/XML）
- [x] ✅ 参数校验与绑定
- [x] 🛡️ 路由分组与中间件链
- [x] 📝 Zap 日志中间件
- [x] 🛡️ 全局错误处理与 Recovery
- [x] 📖 Swagger API 文档自动生成
- [x] 🔐 JWT 认证与授权
- [x] 🗄️ GORM 数据库集成（MySQL）
- [x] ⚡ Redis 缓存支持
- [x] 📨 RabbitMQ 消息队列
- [x] ⚙️ Viper 配置管理（多环境）
- [x] 🐳 Docker 容器化部署
- [x] 🌐 Nginx 反向代理配置
- [x] 🔄 Air 热重载开发

### 🚧 待开发功能

- [ ] 📊 数据库迁移工具
- [ ] 🧪 单元测试与集成测试
- [ ] 🔄 数据库事务封装
- [ ] ⚡ 限流与熔断
- [ ] 📈 Prometheus 监控指标
- [ ] 🔍 Jaeger 链路追踪
- [ ] 🚀 CI/CD 流水线配置

---

## 📖 相关文档

| 文档 | 说明 |
|------|------|
| [BUILD.md](./BUILD.md) | 🔨 构建与打包指南 |
| [SWAGGER_GUIDE.md](./SWAGGER_GUIDE.md) | 📖 Swagger 使用指南 |
| [Dockerfile](./Dockerfile) | 🐳 生产环境 Dockerfile |
| [docker-compose.yml](./docker-compose.yml) | 🐳 Docker Compose 配置 |

---

## 🤝 贡献指南

欢迎提交 Issue 和 Pull Request！

1. 🍴 Fork 本仓库
2. 🌿 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 💾 提交更改 (`git commit -m 'Add amazing feature'`)
4. 📤 推送到分支 (`git push origin feature/amazing-feature`)
5. 🔀 创建 Pull Request

---

## 📄 许可证

[MIT License](./LICENSE) © 2024 Gin Starter

---

<div align="center">

**⭐ 如果这个项目对你有帮助，请给我们一个 Star！**

Made with ❤️ and ☕ by Go Developers

</div>
