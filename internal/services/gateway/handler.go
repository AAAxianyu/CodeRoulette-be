package gateway

import (
	"fmt"
	"io"

	"github.com/AAAxianyu/CodeRoulette-be/pkg/auth"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/middleware"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/utils"
	"github.com/gin-gonic/gin"
)

// Handler 网关处理器
type Handler struct {
	service *Service
}

// NewHandler 创建网关处理器
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.Engine, jwtManager *auth.JWTManager) {
	// 健康检查
	r.GET("/health", h.HealthCheck)
	r.GET("/status", h.Status)

	// 用户服务路由 - 直接注册，不使用Group
	r.POST("/user/register", h.ProxyToUser)
	r.POST("/user/login", h.ProxyToUser)
	r.GET("/user/profile/:id", h.ProxyToUser)
	r.PUT("/user/profile/:id", h.ProxyToUser)
	r.GET("/user/rankings", h.ProxyToUser)

	// 匹配服务路由
	r.POST("/match/join", middleware.AuthMiddleware(jwtManager), h.ProxyToMatch)
	r.DELETE("/match/cancel", middleware.AuthMiddleware(jwtManager), h.ProxyToMatch)
	r.POST("/match/room/create", middleware.AuthMiddleware(jwtManager), h.ProxyToMatch)
	r.POST("/match/room/join/:id", middleware.AuthMiddleware(jwtManager), h.ProxyToMatch)

	// 对战服务路由
	r.GET("/battle/status/:id", middleware.AuthMiddleware(jwtManager), h.ProxyToBattle)
	r.POST("/battle/submit/:id", middleware.AuthMiddleware(jwtManager), h.ProxyToBattle)
	r.POST("/battle/skill/:id/use", middleware.AuthMiddleware(jwtManager), h.ProxyToBattle)

	// 题目服务路由
	r.GET("/problem/random", h.ProxyToProblem)
	r.GET("/problem/:id", h.ProxyToProblem)
	r.GET("/problem/", h.ProxyToProblem)
	r.POST("/problem/create", middleware.AuthMiddleware(jwtManager), h.ProxyToProblem)
	r.PUT("/problem/:id", middleware.AuthMiddleware(jwtManager), h.ProxyToProblem)
	r.DELETE("/problem/:id", middleware.AuthMiddleware(jwtManager), h.ProxyToProblem)

	// 战报服务路由
	r.GET("/report/battle/:id", h.ProxyToReport)
	r.GET("/report/battle/:id/replay", h.ProxyToReport)
	r.GET("/report/battle/:id/analysis", h.ProxyToReport)
	r.POST("/report/battle/:id", middleware.AuthMiddleware(jwtManager), h.ProxyToReport)

	// 观战服务路由
	r.GET("/spectator/live/:id", middleware.OptionalAuthMiddleware(jwtManager), h.ProxyToSpectator)
	r.POST("/spectator/comment/:id", middleware.AuthMiddleware(jwtManager), h.ProxyToSpectator)
	r.GET("/spectator/comments/:id", h.ProxyToSpectator)
}

// HealthCheck 健康检查
func (h *Handler) HealthCheck(c *gin.Context) {
	utils.Success(c, gin.H{"status": "ok", "service": "gateway"})
}

// Status 服务状态
func (h *Handler) Status(c *gin.Context) {
	status := h.service.HealthCheck()
	utils.Success(c, status)
}

// ProxyToUser 代理到用户服务
func (h *Handler) ProxyToUser(c *gin.Context) {
	h.proxyRequest("user", c)
}

// ProxyToMatch 代理到匹配服务
func (h *Handler) ProxyToMatch(c *gin.Context) {
	h.proxyRequest("match", c)
}

// ProxyToBattle 代理到对战服务
func (h *Handler) ProxyToBattle(c *gin.Context) {
	h.proxyRequest("battle", c)
}

// ProxyToProblem 代理到题目服务
func (h *Handler) ProxyToProblem(c *gin.Context) {
	h.proxyRequest("problem", c)
}

// ProxyToReport 代理到战报服务
func (h *Handler) ProxyToReport(c *gin.Context) {
	h.proxyRequest("report", c)
}

// ProxyToSpectator 代理到观战服务
func (h *Handler) ProxyToSpectator(c *gin.Context) {
	h.proxyRequest("spectator", c)
}

// proxyRequest 代理请求
func (h *Handler) proxyRequest(service string, c *gin.Context) {
	// 构建路径 - 保持完整的路径，不删除服务前缀
	path := c.Request.URL.Path

	// 调试信息
	fmt.Printf("Gateway proxy: service=%s, path=%s, method=%s\n", service, path, c.Request.Method)

	// 读取请求体
	var body io.Reader
	if c.Request.Body != nil {
		body = c.Request.Body
	}

	// 代理请求
	resp, err := h.service.ProxyRequest(service, path, c.Request.Method, body, c.Request.Header)
	if err != nil {
		fmt.Printf("Gateway proxy error: %v\n", err)
		utils.InternalServerError(c, "代理请求失败: "+err.Error())
		return
	}
	defer resp.Body.Close()

	// 复制响应头
	for key, values := range resp.Header {
		for _, value := range values {
			c.Header(key, value)
		}
	}

	// 设置状态码
	c.Status(resp.StatusCode)

	// 复制响应体
	io.Copy(c.Writer, resp.Body)
}
