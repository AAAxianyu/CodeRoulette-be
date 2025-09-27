package spectator

import (
	"net/http"
	"strconv"

	"github.com/AAAxianyu/CodeRoulette-be/pkg/auth"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/middleware"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/utils"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// Handler 观战处理器
type Handler struct {
	service  *Service
	upgrader websocket.Upgrader
}

// NewHandler 创建观战处理器
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // 允许跨域
			},
		},
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.Engine, jwtManager *auth.JWTManager) {
	// 健康检查
	r.GET("/health", h.HealthCheck)

	api := r.Group("/spectator")
	{
		api.GET("/live/:id", middleware.OptionalAuthMiddleware(jwtManager), h.JoinLive)
		api.POST("/comment/:id", middleware.AuthMiddleware(jwtManager), h.SendComment)
		api.GET("/comments/:id", middleware.OptionalAuthMiddleware(jwtManager), h.GetComments)
	}
}

// JoinLive 加入观战频道
func (h *Handler) JoinLive(c *gin.Context) {
	battleIDStr := c.Param("id")
	battleID, err := strconv.ParseUint(battleIDStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的对战ID")
		return
	}

	// 升级为WebSocket连接
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		utils.BadRequest(c, "WebSocket升级失败")
		return
	}
	defer conn.Close()

	// 获取用户ID（如果已登录）
	userID := uint(0)
	if userIDInterface, exists := c.Get("user_id"); exists {
		userID = userIDInterface.(uint)
	}

	// 加入观战
	if err := h.service.JoinSpectator(uint(battleID), userID, conn); err != nil {
		conn.WriteJSON(gin.H{"error": err.Error()})
		return
	}

	// 处理WebSocket消息
	h.handleWebSocket(conn, uint(battleID), userID)
}

// SendComment 发送评论
func (h *Handler) SendComment(c *gin.Context) {
	battleIDStr := c.Param("id")
	battleID, err := strconv.ParseUint(battleIDStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的对战ID")
		return
	}

	userID := c.GetUint("user_id")

	var req CommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	comment, err := h.service.SendComment(uint(battleID), userID, &req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, comment)
}

// GetComments 获取评论列表
func (h *Handler) GetComments(c *gin.Context) {
	battleIDStr := c.Param("id")
	battleID, err := strconv.ParseUint(battleIDStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的对战ID")
		return
	}

	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		limit = 50
	}

	comments, err := h.service.GetComments(uint(battleID), limit)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.Success(c, comments)
}

// handleWebSocket 处理WebSocket连接
func (h *Handler) handleWebSocket(conn *websocket.Conn, battleID, userID uint) {
	defer func() {
		// 离开观战
		h.service.LeaveSpectator(battleID, userID, conn)
	}()

	for {
		var message map[string]interface{}
		if err := conn.ReadJSON(&message); err != nil {
			break
		}

		// 处理不同类型的消息
		switch message["type"] {
		case "ping":
			// 心跳检测
			conn.WriteJSON(gin.H{"type": "pong"})
		case "comment":
			// 处理评论消息
			if userID > 0 {
				content, ok := message["content"].(string)
				if !ok {
					continue
				}
				timestamp, ok := message["timestamp"].(float64)
				if !ok {
					continue
				}

				req := &CommentRequest{
					Content:   content,
					Timestamp: int(timestamp),
				}

				h.service.SendComment(battleID, userID, req)
			}
		}
	}
}

// HealthCheck 健康检查
func (h *Handler) HealthCheck(c *gin.Context) {
	utils.Success(c, gin.H{"status": "ok", "service": "spectator"})
}
