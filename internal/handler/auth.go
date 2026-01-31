package handler

import (
	"ginstarter/internal/middleware"
	"ginstarter/pkg/jwt"
	"ginstarter/pkg/logger"
	"ginstarter/pkg/response"

	"github.com/gin-gonic/gin"
)

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required" example:"admin"`
	Password string `json:"password" binding:"required" example:"123456"`
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20" example:"testuser"`
	Password string `json:"password" binding:"required,min=6" example:"123456"`
	Nickname string `json:"nickname" example:"Test User"`
}

// TokenResponse Token 响应
type TokenResponse struct {
	AccessToken  string `json:"access_token" example:"eyJhbGciOiJIUzI1NiIs..."`
	RefreshToken string `json:"refresh_token" example:"eyJhbGciOiJIUzI1NiIs..."`
	ExpiresIn    int    `json:"expires_in" example:"86400"`
	TokenType    string `json:"token_type" example:"Bearer"`
}

// UserInfo 用户信息
type UserInfo struct {
	ID       uint   `json:"id" example:"1"`
	Username string `json:"username" example:"admin"`
	Nickname string `json:"nickname" example:"Admin User"`
	Role     string `json:"role" example:"admin"`
}

// LoginHandler 用户登录
//
// @Summary      用户登录
// @Description  用户登录接口，成功后返回 JWT Token
// @Tags         认证
// @Accept       json
// @Produce      json
// @Param        request  body      LoginRequest  true  "登录信息"
// @Success      200      {object}  response.Response{data=TokenResponse}  "登录成功"
// @Failure      400      {object}  response.Response  "参数错误"
// @Failure      401      {object}  response.Response  "用户名或密码错误"
// @Router       /auth/login [post]
func LoginHandler(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// TODO: 这里应该从数据库验证用户
	// 临时演示：admin/123456 为管理员，其他为普通用户
	if req.Username != "admin" && req.Username != "user" {
		response.Unauthorized(c, "用户名或密码错误")
		return
	}
	if req.Password != "123456" {
		response.Unauthorized(c, "用户名或密码错误")
		return
	}

	// 确定用户角色
	role := "user"
	if req.Username == "admin" {
		role = "admin"
	}

	// 生成 Token（实际应从数据库获取 userID）
	var userID uint = 1
	if req.Username == "user" {
		userID = 2
	}

	accessToken, err := jwt.GenerateToken(userID, req.Username, role)
	if err != nil {
		logger.Errorf("Generate token failed: %v", err)
		response.ServerError(c, "Token 生成失败")
		return
	}

	refreshToken, err := jwt.GenerateRefreshToken(userID)
	if err != nil {
		logger.Errorf("Generate refresh token failed: %v", err)
		response.ServerError(c, "Token 生成失败")
		return
	}

	logger.Infof("User %s logged in", req.Username)

	response.Success(c, TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    jwt.GetConfig().ExpireHours * 3600,
		TokenType:    "Bearer",
	})
}

// RegisterHandler 用户注册
//
// @Summary      用户注册
// @Description  用户注册接口
// @Tags         认证
// @Accept       json
// @Produce      json
// @Param        request  body      RegisterRequest  true  "注册信息"
// @Success      200      {object}  response.Response{data=TokenResponse}  "注册成功"
// @Failure      400      {object}  response.Response  "参数错误"
// @Failure      409      {object}  response.Response  "用户名已存在"
// @Router       /auth/register [post]
func RegisterHandler(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// TODO: 这里应该检查用户名是否已存在，并保存到数据库
	logger.Infof("New user registered: %s", req.Username)

	// 生成 Token（实际应从数据库获取新用户的 userID）
	var userID uint = 999
	accessToken, err := jwt.GenerateToken(userID, req.Username, "user")
	if err != nil {
		logger.Errorf("Generate token failed: %v", err)
		response.ServerError(c, "Token 生成失败")
		return
	}

	refreshToken, err := jwt.GenerateRefreshToken(userID)
	if err != nil {
		logger.Errorf("Generate refresh token failed: %v", err)
		response.ServerError(c, "Token 生成失败")
		return
	}

	response.Success(c, TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    jwt.GetConfig().ExpireHours * 3600,
		TokenType:    "Bearer",
	})
}

// RefreshTokenHandler 刷新 Token
//
// @Summary      刷新 Token
// @Description  使用刷新令牌获取新的 Access Token
// @Tags         认证
// @Accept       json
// @Produce      json
// @Param        refresh_token  query     string  true  "刷新令牌"  example("eyJhbGciOiJIUzI1NiIs...")
// @Success      200            {object}  response.Response{data=TokenResponse}  "刷新成功"
// @Failure      401            {object}  response.Response  "刷新令牌无效"
// @Router       /auth/refresh [post]
func RefreshTokenHandler(c *gin.Context) {
	refreshToken := c.Query("refresh_token")
	if refreshToken == "" {
		response.BadRequest(c, "refresh_token is required")
		return
	}

	newToken, newRefreshToken, err := jwt.RefreshToken(refreshToken)
	if err != nil {
		logger.Warnf("Refresh token failed: %v", err)
		response.Unauthorized(c, "Invalid refresh token")
		return
	}

	response.Success(c, TokenResponse{
		AccessToken:  newToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    jwt.GetConfig().ExpireHours * 3600,
		TokenType:    "Bearer",
	})
}

// GetProfileHandler 获取当前用户信息
//
// @Summary      获取用户信息
// @Description  获取当前登录用户的信息
// @Tags         用户
// @Accept       json
// @Produce      json
// @Security     Bearer
// @Success      200  {object}  response.Response{data=UserInfo}  "获取成功"
// @Failure      401  {object}  response.Response  "未授权"
// @Router       /user/profile [get]
func GetProfileHandler(c *gin.Context) {
	userID := middleware.GetUserID(c)
	username := middleware.GetUsername(c)
	role := middleware.GetRole(c)

	// TODO: 从数据库获取完整用户信息
	response.Success(c, UserInfo{
		ID:       userID,
		Username: username,
		Nickname: username, // 临时使用 username 作为 nickname
		Role:     role,
	})
}

// AdminOnlyHandler 管理员专属接口示例
//
// @Summary      管理员接口
// @Description  只有管理员角色才能访问的接口
// @Tags         管理
// @Accept       json
// @Produce      json
// @Security     Bearer
// @Success      200  {object}  response.Response  "访问成功"
// @Failure      401  {object}  response.Response  "未授权"
// @Failure      403  {object}  response.Response  "权限不足"
// @Router       /admin/dashboard [get]
func AdminOnlyHandler(c *gin.Context) {
	username := middleware.GetUsername(c)
	role := middleware.GetRole(c)

	response.Success(c, gin.H{
		"message":  "Welcome to admin dashboard",
		"username": username,
		"role":     role,
		"data":     "Sensitive admin data here",
	})
}
