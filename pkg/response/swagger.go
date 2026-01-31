// Package response 提供 Swagger 文档所需的响应模型
package response

// Response 统一响应结构
// swagger:model Response
type SwaggerResponse struct {
	Code    int         `json:"code" example:"0"`           // 业务状态码
	Message string      `json:"message" example:"success"`  // 提示信息
	Data    interface{} `json:"data"`                       // 数据
}

// PageData 分页数据结构
// swagger:model PageData
type SwaggerPageData struct {
	List       interface{} `json:"list"`                        // 数据列表
	Total      int64       `json:"total" example:"100"`         // 总记录数
	Page       int         `json:"page" example:"1"`            // 当前页码
	PageSize   int         `json:"page_size" example:"10"`      // 每页数量
	TotalPages int         `json:"total_pages" example:"10"`    // 总页数
}

// BadRequestError 400 错误响应
// swagger:model BadRequestError
type SwaggerBadRequestError struct {
	Code    int         `json:"code" example:"400"`           // 错误码
	Message string      `json:"message" example:"参数错误：缺少必要字段"` // 错误信息
	Data    interface{} `json:"data"`                         // 数据（通常为null）
}

// UnauthorizedError 401 错误响应
// swagger:model UnauthorizedError
type SwaggerUnauthorizedError struct {
	Code    int         `json:"code" example:"401"`     // 错误码
	Message string      `json:"message" example:"请先登录"` // 错误信息
	Data    interface{} `json:"data"`                     // 数据（通常为null）
}

// ForbiddenError 403 错误响应
// swagger:model ForbiddenError
type SwaggerForbiddenError struct {
	Code    int         `json:"code" example:"403"`           // 错误码
	Message string      `json:"message" example:"您没有权限访问此资源"` // 错误信息
	Data    interface{} `json:"data"`                         // 数据（通常为null）
}

// NotFoundError 404 错误响应
// swagger:model NotFoundError
type SwaggerNotFoundError struct {
	Code    int         `json:"code" example:"404"`       // 错误码
	Message string      `json:"message" example:"资源不存在"` // 错误信息
	Data    interface{} `json:"data"`                     // 数据（通常为null）
}

// InternalError 500 错误响应
// swagger:model InternalError
type SwaggerInternalError struct {
	Code    int         `json:"code" example:"500"`           // 错误码
	Message string      `json:"message" example:"服务器内部错误"` // 错误信息
	Data    interface{} `json:"data"`                         // 数据（通常为null）
}
