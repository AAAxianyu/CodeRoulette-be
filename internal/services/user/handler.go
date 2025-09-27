package user

import (
	"strconv"

	"github.com/AAAxianyu/CodeRoulette-be/pkg/auth"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/middleware"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/utils"
	"github.com/gin-gonic/gin"
)

// Handler 用户处理器
type Handler struct {
	service *Service
}

// NewHandler 创建用户处理器
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.Engine, jwtManager *auth.JWTManager) {
	// 健康检查
	r.GET("/health", h.HealthCheck)

	api := r.Group("/user")
	{
		api.POST("/register", h.Register)
		api.POST("/login", h.Login)
		api.GET("/profile/:id", h.GetProfile)
		api.PUT("/profile/:id", middleware.AuthMiddleware(jwtManager), h.UpdateProfile)
		api.GET("/rankings", h.GetRankings)
	}
}

// Register 用户注册
func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	user, err := h.service.Register(&req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, user)
}

// Login 用户登录
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	user, err := h.service.Login(&req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	// 从上下文获取JWT管理器
	jwtManager, exists := c.Get("jwt_manager")
	if !exists {
		utils.InternalServerError(c, "JWT管理器未初始化")
		return
	}

	// 生成JWT token
	token, err := jwtManager.(*auth.JWTManager).GenerateToken(user.ID, user.Username)
	if err != nil {
		utils.InternalServerError(c, "生成token失败")
		return
	}

	// 返回用户信息和token
	response := gin.H{
		"user":  user,
		"token": token,
	}

	utils.Success(c, response)
}

// GetProfile 获取用户资料
func (h *Handler) GetProfile(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的用户ID")
		return
	}

	user, err := h.service.GetProfile(uint(userID))
	if err != nil {
		utils.NotFound(c, err.Error())
		return
	}

	utils.Success(c, user)
}

// UpdateProfile 更新用户资料
func (h *Handler) UpdateProfile(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的用户ID")
		return
	}

	// 检查是否是用户本人
	authUserID, exists := c.Get("user_id")
	if !exists || authUserID.(uint) != uint(userID) {
		utils.Forbidden(c, "无权限修改此用户资料")
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	user, err := h.service.UpdateProfile(uint(userID), &req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, user)
}

// GetRankings 获取排行榜
func (h *Handler) GetRankings(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > 100 {
		limit = 10
	}

	rankings, err := h.service.GetRankings(limit)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.Success(c, rankings)
}

// HealthCheck 健康检查
func (h *Handler) HealthCheck(c *gin.Context) {
	utils.Success(c, gin.H{"status": "ok", "service": "user"})
}
