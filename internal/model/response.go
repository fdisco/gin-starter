// Package model 定义 Swagger 文档使用的模型
package model

// Response 通用响应结构
type Response struct {
	Code    int         `json:"code" example:"0"`      // 业务状态码
	Message string      `json:"message" example:"success"` // 提示信息
	Data    interface{} `json:"data"`                  // 数据
}

// PingResponse 健康检查响应
type PingResponse struct {
	Status    string `json:"status" example:"ok"`                   // 状态
	Timestamp string `json:"timestamp" example:"2026-01-31 21:28:34"` // 时间戳
	Version   string `json:"version" example:"v1.0.1"`              // 版本
}

// HelloResponse 欢迎信息响应
type HelloResponse struct {
	Message string `json:"message" example:"Hello, Gopher!"` // 欢迎消息
	Env     string `json:"env" example:"dev"`                // 环境
}

// PageData 分页数据结构
type PageData struct {
	List       interface{} `json:"list"`                        // 数据列表
	Total      int64       `json:"total" example:"100"`         // 总记录数
	Page       int         `json:"page" example:"1"`            // 当前页码
	PageSize   int         `json:"page_size" example:"10"`      // 每页数量
	TotalPages int         `json:"total_pages" example:"10"`    // 总页数
}

// PageResponse 分页响应
type PageResponse struct {
	Code    int      `json:"code" example:"0"`
	Message string   `json:"message" example:"success"`
	Data    PageData `json:"data"`
}

// User 用户模型
type User struct {
	ID   int    `json:"id" example:"1"`     // 用户ID
	Name string `json:"name" example:"张三"` // 用户名
	Age  int    `json:"age" example:"20"`   // 年龄
}

// UserList 用户列表
type UserList struct {
	List       []User `json:"list"`                       // 用户列表
	Total      int64  `json:"total" example:"100"`        // 总数
	Page       int    `json:"page" example:"1"`           // 页码
	PageSize   int    `json:"page_size" example:"10"`     // 每页大小
	TotalPages int    `json:"total_pages" example:"10"`   // 总页数
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Code    int         `json:"code" example:"500"`           // 错误码
	Message string      `json:"message" example:"服务器内部错误"` // 错误信息
	Data    interface{} `json:"data"`                         // 数据（通常为null）
}
