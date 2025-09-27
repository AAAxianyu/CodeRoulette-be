package battle

import (
	"strconv"

	"github.com/AAAxianyu/CodeRoulette-be/pkg/auth"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/middleware"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/utils"
	"github.com/gin-gonic/gin"
)

// Handler 对战处理器
type Handler struct {
	service *Service
}

// NewHandler 创建对战处理器
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.Engine, jwtManager *auth.JWTManager) {
	// 健康检查
	r.GET("/health", h.HealthCheck)

	api := r.Group("/battle")
	api.Use(middleware.AuthMiddleware(jwtManager))
	{
		api.GET("/status/:id", h.GetBattleStatus)
		api.POST("/submit/:id", h.SubmitCode)
		api.POST("/skill/:id/use", h.UseSkillCard)
	}
}

// GetBattleStatus 获取对战状态
func (h *Handler) GetBattleStatus(c *gin.Context) {
	battleIDStr := c.Param("id")
	battleID, err := strconv.ParseUint(battleIDStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的对战ID")
		return
	}

	status, err := h.service.GetBattleStatus(uint(battleID))
	if err != nil {
		utils.NotFound(c, err.Error())
		return
	}

	utils.Success(c, status)
}

// SubmitCode 提交代码
func (h *Handler) SubmitCode(c *gin.Context) {
	battleIDStr := c.Param("id")
	battleID, err := strconv.ParseUint(battleIDStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的对战ID")
		return
	}

	userID := c.GetUint("user_id")

	var req SubmitCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	if err := h.service.SubmitCode(uint(battleID), userID, &req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, gin.H{"message": "代码提交成功"})
}

// UseSkillCard 使用技能卡
func (h *Handler) UseSkillCard(c *gin.Context) {
	battleIDStr := c.Param("id")
	battleID, err := strconv.ParseUint(battleIDStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的对战ID")
		return
	}

	userID := c.GetUint("user_id")

	var req UseSkillCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	if err := h.service.UseSkillCard(uint(battleID), userID, &req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, gin.H{"message": "技能卡使用成功"})
}

// HealthCheck 健康检查
func (h *Handler) HealthCheck(c *gin.Context) {
	utils.Success(c, gin.H{"status": "ok", "service": "battle"})
}
