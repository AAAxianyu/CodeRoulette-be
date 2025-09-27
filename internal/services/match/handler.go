package match

import (
	"github.com/AAAxianyu/CodeRoulette-be/pkg/auth"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/middleware"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/utils"
	"github.com/gin-gonic/gin"
)

// Handler 匹配处理器
type Handler struct {
	service *Service
}

// NewHandler 创建匹配处理器
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.Engine, jwtManager *auth.JWTManager) {
	// 健康检查
	r.GET("/health", h.HealthCheck)

	api := r.Group("/match")
	api.Use(middleware.AuthMiddleware(jwtManager))
	{
		api.POST("/join", h.JoinMatch)
		api.DELETE("/cancel", h.CancelMatch)
		api.POST("/room/create", h.CreateRoom)
		api.POST("/room/join/:id", h.JoinRoom)
	}
}

// JoinMatch 加入匹配池
func (h *Handler) JoinMatch(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req struct {
		Difficulty int `json:"difficulty" binding:"required,min=1,max=5"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	response, err := h.service.JoinMatch(userID, req.Difficulty)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, response)
}

// CancelMatch 取消匹配
func (h *Handler) CancelMatch(c *gin.Context) {
	userID := c.GetUint("user_id")

	if err := h.service.CancelMatch(userID); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, gin.H{"message": "已取消匹配"})
}

// CreateRoom 创建自定义房间
func (h *Handler) CreateRoom(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req CreateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	response, err := h.service.CreateRoom(userID, &req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, response)
}

// JoinRoom 加入房间
func (h *Handler) JoinRoom(c *gin.Context) {
	userID := c.GetUint("user_id")
	roomID := c.Param("id")

	response, err := h.service.JoinRoom(userID, roomID)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, response)
}

// HealthCheck 健康检查
func (h *Handler) HealthCheck(c *gin.Context) {
	utils.Success(c, gin.H{"status": "ok", "service": "match"})
}
