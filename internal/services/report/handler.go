package report

import (
	"strconv"

	"github.com/AAAxianyu/CodeRoulette-be/pkg/auth"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/middleware"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/utils"
	"github.com/gin-gonic/gin"
)

// Handler 战报处理器
type Handler struct {
	service *Service
}

// NewHandler 创建战报处理器
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.Engine, jwtManager *auth.JWTManager) {
	// 健康检查
	r.GET("/health", h.HealthCheck)

	api := r.Group("/report")
	{
		api.GET("/battle/:id", h.GetBattleReport)
		api.GET("/battle/:id/replay", h.GetBattleReplay)
		api.GET("/battle/:id/analysis", h.GetBattleAnalysis)
		api.POST("/battle/:id", middleware.AuthMiddleware(jwtManager), h.CreateReport)
	}
}

// GetBattleReport 获取战报
func (h *Handler) GetBattleReport(c *gin.Context) {
	battleIDStr := c.Param("id")
	battleID, err := strconv.ParseUint(battleIDStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的对战ID")
		return
	}

	report, err := h.service.GetBattleReport(uint(battleID))
	if err != nil {
		utils.NotFound(c, err.Error())
		return
	}

	// 增加查看次数
	go h.service.IncrementViewCount(uint(battleID))

	utils.Success(c, report)
}

// GetBattleReplay 获取对战回放
func (h *Handler) GetBattleReplay(c *gin.Context) {
	battleIDStr := c.Param("id")
	battleID, err := strconv.ParseUint(battleIDStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的对战ID")
		return
	}

	replay, err := h.service.GetBattleReplay(uint(battleID))
	if err != nil {
		utils.NotFound(c, err.Error())
		return
	}

	utils.Success(c, replay)
}

// GetBattleAnalysis 获取AI分析
func (h *Handler) GetBattleAnalysis(c *gin.Context) {
	battleIDStr := c.Param("id")
	battleID, err := strconv.ParseUint(battleIDStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的对战ID")
		return
	}

	analysis, err := h.service.GetBattleAnalysis(uint(battleID))
	if err != nil {
		utils.NotFound(c, err.Error())
		return
	}

	utils.Success(c, gin.H{"analysis": analysis})
}

// CreateReport 创建战报
func (h *Handler) CreateReport(c *gin.Context) {
	battleIDStr := c.Param("id")
	battleID, err := strconv.ParseUint(battleIDStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的对战ID")
		return
	}

	var req struct {
		Title   string `json:"title" binding:"required,min=1,max=200"`
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	report, err := h.service.CreateReport(uint(battleID), req.Title, req.Content)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, report)
}

// HealthCheck 健康检查
func (h *Handler) HealthCheck(c *gin.Context) {
	utils.Success(c, gin.H{"status": "ok", "service": "report"})
}
