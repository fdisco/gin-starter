# Swagger 使用指南

> 本文档介绍如何使用 Swagger UI 测试和查看 API 接口

## 1. 启动服务器

```bash
export PATH=$PATH:/usr/local/go/bin
./server -env=dev
```

## 2. 访问 Swagger UI

打开浏览器访问：
```
http://localhost:8080/swagger/index.html
```

## 3. Swagger 界面介绍

### 顶部信息栏
- **标题**：Gin Practice API
- **版本**：1.0.1
- **描述**：Gin 框架模板项目 API 文档
- **服务地址**：localhost:8080

### 接口分组（Tags）
| 分组 | 说明 |
|------|------|
| 基础 | 健康检查、欢迎信息 |
| 示例 | 错误响应、分页、参数绑定示例 |
| 测试 | Panic 测试、Abort 测试 |

## 4. 测试接口

### 4.1 展开接口
点击任意接口（如 `GET /ping`）右侧的按钮展开详情

### 4.2 查看接口信息
展开后可以看到：
- **Parameters**：请求参数
- **Responses**：响应定义
- **Try it out**：测试按钮

### 4.3 测试步骤

#### 示例 1：测试 /ping

1. 找到 `GET /ping` 接口，点击展开
2. 点击右侧的 **"Try it out"** 按钮
3. 点击 **"Execute"** 按钮
4. 查看下方结果：
   - **Curl**：自动生成的 curl 命令
   - **Request URL**：实际请求的 URL
   - **Response body**：响应内容
   - **Response headers**：响应头
   - **Code**：HTTP 状态码

预期响应：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "status": "ok",
    "timestamp": "2026-01-31 21:38:34",
    "version": "v1.0.1"
  }
}
```

#### 示例 2：测试 /hello（带参数）

1. 找到 `GET /hello` 接口，点击展开
2. 点击 **"Try it out"**
3. 在 `name` 参数框中输入 `Gopher`（默认是 World）
4. 点击 **"Execute"**

预期响应：
```json
{
  "code": 0,
  "message": "欢迎访问",
  "data": {
    "message": "Hello, Gopher!",
    "env": "dev"
  }
}
```

#### 示例 3：测试错误响应 /demo/error

1. 找到 `GET /demo/error` 接口
2. 点击 **"Try it out"**
3. 在 `type` 参数中选择不同值测试：
   - `param` → 返回 400 参数错误
   - `auth` → 返回 401 未授权
   - `forbidden` → 返回 403 禁止访问
   - `notfound` → 返回 404 资源不存在
   - `server` → 返回 500 服务器错误

## 5. 查看响应模型

点击接口下方的 **"Responses"** 区域：

- **Schema**：显示响应数据结构
- **Example Value**：显示响应示例

点击 **"Schema"** 和 **"Example Value"** 可以切换视图

## 6. 导出 API 文档

Swagger 提供以下导出方式：

### 方式 1：直接访问 JSON
```
http://localhost:8080/swagger/doc.json
```

### 方式 2：下载文件
- `docs/swagger.json` - JSON 格式
- `docs/swagger.yaml` - YAML 格式

## 7. 更新文档

修改代码后，需要重新生成文档：

```bash
# 安装 swag 工具（如果未安装）
go install github.com/swaggo/swag/cmd/swag@latest

# 生成文档
export PATH=$PATH:$(go env GOPATH)/bin
swag init --parseDependency --parseInternal

# 重启服务器
./server -env=dev
```

## 8. 常用注解说明

在代码中添加 Swagger 注解：

```go
// PingHandler 健康检查
//
// @Summary      健康检查
// @Description  返回服务状态
// @Tags         基础
// @Accept       json
// @Produce      json
// @Success      200  {object}  response.Response  "成功"
// @Failure      500  {object}  response.Response  "失败"
// @Router       /ping [get]
func PingHandler(c *gin.Context) { ... }
```

| 注解 | 说明 |
|------|------|
| `@Summary` | 简短标题 |
| `@Description` | 详细描述 |
| `@Tags` | 分组标签 |
| `@Param` | 参数定义 |
| `@Success` | 成功响应 |
| `@Failure` | 失败响应 |
| `@Router` | 路由定义 |

## 9. 使用 curl 测试（不通过 Swagger UI）

```bash
# 健康检查
curl http://localhost:8080/ping

# 带参数的请求
curl "http://localhost:8080/hello?name=Gopher"

# 查看 Swagger JSON
curl http://localhost:8080/swagger/doc.json | jq
```

## 10. 停止服务器

在运行服务器的终端按 `Ctrl+C` 即可停止
