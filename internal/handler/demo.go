package handler

import (
	"ginstarter/pkg/response"

	"github.com/gin-gonic/gin"
)

// User 用户模型
type User struct {
	ID   int    `json:"id" example:"1"`
	Name string `json:"name" example:"张三"`
	Age  int    `json:"age" example:"20"`
}

// ErrorDemoHandler 错误响应示例
//
// @Summary      错误响应示例
// @Description  演示各种类型的错误响应，包括 400/401/403/404/500
// @Tags         示例
// @Accept       json
// @Produce      json
// @Param        type  query     string  false  "错误类型"  Enums(param, auth, forbidden, notfound, server)  default(param)
// @Success      200   {object}  response.Response  "操作失败（通用错误）"
// @Failure      400   {object}  response.Response  "参数错误"
// @Failure      401   {object}  response.Response  "未授权"
// @Failure      403   {object}  response.Response  "禁止访问"
// @Failure      404   {object}  response.Response  "资源不存在"
// @Failure      500   {object}  response.Response  "服务器内部错误"
// @Router       /demo/error [get]
func ErrorDemoHandler(c *gin.Context) {
	errType := c.Query("type")

	switch errType {
	case "param":
		response.BadRequest(c, "参数错误：缺少必要字段")
	case "auth":
		response.Unauthorized(c, "请先登录")
	case "forbidden":
		response.Forbidden(c, "权限不足")
	case "notfound":
		response.NotFound(c, "用户不存在")
	case "server":
		response.ServerError(c, "内部服务器错误")
	default:
		response.Error(c, "操作失败")
	}
}

// PageDemoHandler 分页响应示例
//
// @Summary      分页响应示例
// @Description  演示分页数据返回格式，包含列表、总数、页码等信息
// @Tags         示例
// @Accept       json
// @Produce      json
// @Success      200  {object}  response.Response{data=response.PageData}  "分页数据"
// @Failure      500  {object}  response.Response                          "服务器内部错误"
// @Router       /demo/page [get]
func PageDemoHandler(c *gin.Context) {
	users := []User{
		{ID: 1, Name: "张三", Age: 20},
		{ID: 2, Name: "李四", Age: 25},
		{ID: 3, Name: "王五", Age: 30},
	}

	response.Page(c, users, 100, 1, 10)
}

// RawDemoHandler 原始响应示例
//
// @Summary      原始响应示例
// @Description  直接返回数据，不使用统一响应格式包装（仅用于特殊场景）
// @Tags         示例
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]string  "原始数据"
// @Router       /demo/raw [get]
func RawDemoHandler(c *gin.Context) {
	response.Raw(c, gin.H{
		"raw_data": "直接返回，不包装",
	})
}

// QueryRequest 查询请求参数
type QueryRequest struct {
	ID   int    `form:"id" binding:"required,min=1" example:"1"`
	Name string `form:"name" binding:"required" example:"张三"`
}

// BindErrorDemoHandler 参数绑定错误示例
//
// @Summary      参数绑定示例
// @Description  演示参数校验和绑定，ID 必须大于等于 1，Name 不能为空
// @Tags         示例
// @Accept       json
// @Produce      json
// @Param        id    query     int     true   "用户ID"   minimum(1)  example(1)
// @Param        name  query     string  true   "用户名"   example(张三)
// @Success      200   {object}  response.Response{data=QueryRequest}  "绑定成功"
// @Failure      400   {object}  response.Response  "参数校验失败"
// @Failure      500   {object}  response.Response  "服务器内部错误"
// @Router       /test/bind [get]
func BindErrorDemoHandler(c *gin.Context) {
	var q QueryRequest
	if err := c.ShouldBindQuery(&q); err != nil {
		c.Error(err)
		return
	}

	response.Success(c, q)
}
