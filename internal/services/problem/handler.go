package problem

import (
	"strconv"

	"github.com/AAAxianyu/CodeRoulette-be/pkg/auth"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/middleware"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/utils"
	"github.com/gin-gonic/gin"
)

// Handler 题目处理器
type Handler struct {
	service *Service
}

// NewHandler 创建题目处理器
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.Engine, jwtManager *auth.JWTManager) {
	// 健康检查
	r.GET("/health", h.HealthCheck)

	api := r.Group("/problem")
	{
		api.GET("/random", h.GetRandomProblem)
		api.GET("/:id", h.GetProblem)
		api.GET("/", h.GetProblems)
		api.POST("/create", middleware.AuthMiddleware(jwtManager), h.CreateProblem)
		api.PUT("/:id", middleware.AuthMiddleware(jwtManager), h.UpdateProblem)
		api.DELETE("/:id", middleware.AuthMiddleware(jwtManager), h.DeleteProblem)
	}
}

// GetRandomProblem 获取随机题目
func (h *Handler) GetRandomProblem(c *gin.Context) {
	difficultyStr := c.Query("difficulty")
	difficulty := 0

	if difficultyStr != "" {
		var err error
		difficulty, err = strconv.Atoi(difficultyStr)
		if err != nil || difficulty < 1 || difficulty > 5 {
			utils.BadRequest(c, "无效的难度等级")
			return
		}
	}

	problem, err := h.service.GetRandomProblem(difficulty)
	if err != nil {
		utils.NotFound(c, err.Error())
		return
	}

	utils.Success(c, problem)
}

// GetProblem 获取题目详情
func (h *Handler) GetProblem(c *gin.Context) {
	problemIDStr := c.Param("id")
	problemID, err := strconv.ParseUint(problemIDStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的题目ID")
		return
	}

	problem, err := h.service.GetProblem(uint(problemID))
	if err != nil {
		utils.NotFound(c, err.Error())
		return
	}

	utils.Success(c, problem)
}

// GetProblems 获取题目列表
func (h *Handler) GetProblems(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")
	difficultyStr := c.Query("difficulty")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	difficulty := 0
	if difficultyStr != "" {
		difficulty, err = strconv.Atoi(difficultyStr)
		if err != nil || difficulty < 1 || difficulty > 5 {
			utils.BadRequest(c, "无效的难度等级")
			return
		}
	}

	problems, total, err := h.service.GetProblems(page, pageSize, difficulty)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.Success(c, gin.H{
		"problems":  problems,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// CreateProblem 创建题目
func (h *Handler) CreateProblem(c *gin.Context) {
	var req CreateProblemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	problem, err := h.service.CreateProblem(&req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, problem)
}

// UpdateProblem 更新题目
func (h *Handler) UpdateProblem(c *gin.Context) {
	problemIDStr := c.Param("id")
	problemID, err := strconv.ParseUint(problemIDStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的题目ID")
		return
	}

	var req CreateProblemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	problem, err := h.service.UpdateProblem(uint(problemID), &req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, problem)
}

// DeleteProblem 删除题目
func (h *Handler) DeleteProblem(c *gin.Context) {
	problemIDStr := c.Param("id")
	problemID, err := strconv.ParseUint(problemIDStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的题目ID")
		return
	}

	if err := h.service.DeleteProblem(uint(problemID)); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, gin.H{"message": "题目删除成功"})
}

// HealthCheck 健康检查
func (h *Handler) HealthCheck(c *gin.Context) {
	utils.Success(c, gin.H{"status": "ok", "service": "problem"})
}
