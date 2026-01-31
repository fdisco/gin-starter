package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`    // 业务状态码
	Message string      `json:"message"` // 提示信息
	Data    interface{} `json:"data"`    // 数据
}

// PageData 分页数据包装
type PageData struct {
	List       interface{} `json:"list"`        // 数据列表
	Total      int64       `json:"total"`       // 总记录数
	Page       int         `json:"page"`        // 当前页码
	PageSize   int         `json:"page_size"`   // 每页数量
	TotalPages int         `json:"total_pages"` // 总页数
}

// 业务状态码定义
const (
	CodeSuccess = 0     // 成功
	CodeError   = 500   // 通用错误
	CodeParam   = 400   // 参数错误
	CodeAuth    = 401   // 未授权
	CodeForbidden = 403 // 禁止访问
	CodeNotFound  = 404 // 资源不存在
)

// 常用提示信息
const (
	MsgSuccess = "success"
	MsgError   = "error"
	MsgParam   = "invalid parameter"
	MsgAuth    = "unauthorized"
	MsgForbidden = "forbidden"
	MsgNotFound  = "not found"
)

// ==========================================
// 成功响应
// ==========================================

// Success 返回成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeSuccess,
		Message: MsgSuccess,
		Data:    data,
	})
}

// SuccessWithMsg 返回带自定义消息的成功响应
func SuccessWithMsg(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeSuccess,
		Message: message,
		Data:    data,
	})
}

// SuccessEmpty 返回空数据的成功响应
func SuccessEmpty(c *gin.Context) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeSuccess,
		Message: MsgSuccess,
		Data:    nil,
	})
}

// ==========================================
// 分页响应
// ==========================================

// Page 返回分页数据
func Page(c *gin.Context, list interface{}, total int64, page, pageSize int) {
	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
	if totalPages < 1 {
		totalPages = 1
	}

	c.JSON(http.StatusOK, Response{
		Code:    CodeSuccess,
		Message: MsgSuccess,
		Data: PageData{
			List:       list,
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		},
	})
}

// ==========================================
// 错误响应
// ==========================================

// Error 返回通用错误响应
func Error(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeError,
		Message: message,
		Data:    nil,
	})
}

// ErrorWithCode 返回带状态码的错误响应
func ErrorWithCode(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
		Data:    nil,
	})
}

// BadRequest 返回 400 错误
func BadRequest(c *gin.Context, message string) {
	if message == "" {
		message = MsgParam
	}
	c.JSON(http.StatusBadRequest, Response{
		Code:    CodeParam,
		Message: message,
		Data:    nil,
	})
}

// Unauthorized 返回 401 错误
func Unauthorized(c *gin.Context, message string) {
	if message == "" {
		message = MsgAuth
	}
	c.JSON(http.StatusUnauthorized, Response{
		Code:    CodeAuth,
		Message: message,
		Data:    nil,
	})
}

// Forbidden 返回 403 错误
func Forbidden(c *gin.Context, message string) {
	if message == "" {
		message = MsgForbidden
	}
	c.JSON(http.StatusForbidden, Response{
		Code:    CodeForbidden,
		Message: message,
		Data:    nil,
	})
}

// NotFound 返回 404 错误
func NotFound(c *gin.Context, message string) {
	if message == "" {
		message = MsgNotFound
	}
	c.JSON(http.StatusNotFound, Response{
		Code:    CodeNotFound,
		Message: message,
		Data:    nil,
	})
}

// ServerError 返回 500 错误
func ServerError(c *gin.Context, message string) {
	c.JSON(http.StatusInternalServerError, Response{
		Code:    CodeError,
		Message: message,
		Data:    nil,
	})
}

// ==========================================
// 快捷方法（带原始 HTTP 状态码）
// ==========================================

// JSON 返回原始 JSON 响应（自定义 HTTP 状态码）
func JSON(c *gin.Context, httpCode int, code int, message string, data interface{}) {
	c.JSON(httpCode, Response{
		Code:    code,
		Message: message,
		Data:    data,
	})
}

// Raw 返回原始数据（不包装）
func Raw(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, data)
}
