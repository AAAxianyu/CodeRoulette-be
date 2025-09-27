package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/AAAxianyu/CodeRoulette-be/internal/config"
	"github.com/AAAxianyu/CodeRoulette-be/internal/database"
	"github.com/AAAxianyu/CodeRoulette-be/internal/services/battle"
	"github.com/AAAxianyu/CodeRoulette-be/internal/services/gateway"
	"github.com/AAAxianyu/CodeRoulette-be/internal/services/match"
	"github.com/AAAxianyu/CodeRoulette-be/internal/services/problem"
	"github.com/AAAxianyu/CodeRoulette-be/internal/services/report"
	"github.com/AAAxianyu/CodeRoulette-be/internal/services/spectator"
	"github.com/AAAxianyu/CodeRoulette-be/internal/services/user"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/auth"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/logger"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// 获取命令行参数
	var serviceName string
	if len(os.Args) > 1 {
		serviceName = os.Args[1]
	}

	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("加载配置失败:", err)
	}

	// 初始化日志
	if err := logger.Init(cfg.Log.Level, cfg.Log.Format, cfg.Log.Output); err != nil {
		log.Fatal("初始化日志失败:", err)
	}
	defer logger.Sync()

	logger.GetLogger().Info("CodeRoulette Backend 启动中...")

	// 初始化数据库
	if err := database.Init(&cfg.Database); err != nil {
		log.Fatal("初始化数据库失败:", err)
	}
	defer database.Close()

	// 执行数据库迁移
	if err := database.Migrate(); err != nil {
		log.Fatal("数据库迁移失败:", err)
	}

	// 初始化JWT管理器
	jwtManager := auth.NewJWTManager(cfg.JWT.Secret, cfg.JWT.Expiration)

	// 根据服务名称启动对应服务
	if serviceName != "" {
		startSingleService(serviceName, cfg, jwtManager)
	} else {
		// 启动所有服务
		startAllServices(cfg, jwtManager)
	}
}

// ServiceInfo 服务信息
type ServiceInfo struct {
	Name    string
	Port    int
	Handler func() error
	Stop    func()
}

// startSingleService 启动单个服务
func startSingleService(serviceName string, cfg *config.Config, jwtManager *auth.JWTManager) {
	logger.GetLogger().Info("启动单个服务", zap.String("service", serviceName))

	switch serviceName {
	case "user":
		startUserService(cfg, jwtManager)
	case "match":
		startMatchService(cfg, jwtManager)
	case "battle":
		startBattleService(cfg, jwtManager)
	case "problem":
		startProblemService(cfg, jwtManager)
	case "report":
		startReportService(cfg, jwtManager)
	case "spectator":
		startSpectatorService(cfg, jwtManager)
	case "gateway":
		startGatewayService(cfg, jwtManager)
	default:
		log.Fatalf("未知的服务名称: %s", serviceName)
	}
}

// startAllServices 启动所有服务
func startAllServices(cfg *config.Config, jwtManager *auth.JWTManager) {
	logger.GetLogger().Info("启动所有服务")

	// 创建各个服务的Gin引擎和处理器
	services := []ServiceInfo{
		{Name: "Gateway", Port: cfg.Services.Gateway.Port, Handler: func() error { return startGatewayService(cfg, jwtManager) }, Stop: func() {}},
		{Name: "User", Port: cfg.Services.User.Port, Handler: func() error { return startUserService(cfg, jwtManager) }, Stop: func() {}},
		{Name: "Match", Port: cfg.Services.Match.Port, Handler: func() error { return startMatchService(cfg, jwtManager) }, Stop: func() {}},
		{Name: "Battle", Port: cfg.Services.Battle.Port, Handler: func() error { return startBattleService(cfg, jwtManager) }, Stop: func() {}},
		{Name: "Problem", Port: cfg.Services.Problem.Port, Handler: func() error { return startProblemService(cfg, jwtManager) }, Stop: func() {}},
		{Name: "Report", Port: cfg.Services.Report.Port, Handler: func() error { return startReportService(cfg, jwtManager) }, Stop: func() {}},
		{Name: "Spectator", Port: cfg.Services.Spectator.Port, Handler: func() error { return startSpectatorService(cfg, jwtManager) }, Stop: func() {}},
	}

	// 启动所有服务
	for _, service := range services {
		go func(svc ServiceInfo) {
			logger.GetLogger().Info(fmt.Sprintf("%s 服务启动", svc.Name), zap.Int("port", svc.Port))
			if err := svc.Handler(); err != nil && err != http.ErrServerClosed {
				logger.GetLogger().Error(fmt.Sprintf("%s 服务启动失败", svc.Name), zap.Error(err))
			}
		}(service)
		// 添加延迟以避免端口冲突
		time.Sleep(100 * time.Millisecond)
	}

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.GetLogger().Info("收到关闭信号，开始优雅关闭服务...")
}

// startGatewayService 启动网关服务
func startGatewayService(cfg *config.Config, jwtManager *auth.JWTManager) error {
	gatewayService := gateway.NewService(cfg)
	gatewayHandler := gateway.NewHandler(gatewayService)
	gatewayRouter := gin.New()
	gatewayRouter.Use(middleware.LoggerMiddleware(), middleware.CORSMiddleware(), gin.Recovery())
	gatewayHandler.RegisterRoutes(gatewayRouter, jwtManager)

	addr := ":" + strconv.Itoa(cfg.Services.Gateway.Port)
	logger.GetLogger().Info("网关服务启动", zap.String("addr", addr))
	return gatewayRouter.Run(addr)
}

// startUserService 启动用户服务
func startUserService(cfg *config.Config, jwtManager *auth.JWTManager) error {
	userService := user.NewService(database.DB)
	userHandler := user.NewHandler(userService)
	userRouter := gin.New()
	userRouter.Use(middleware.LoggerMiddleware(), middleware.CORSMiddleware(), gin.Recovery())
	userRouter.Use(func(c *gin.Context) { c.Set("jwt_manager", jwtManager); c.Next() })
	userHandler.RegisterRoutes(userRouter, jwtManager)

	addr := ":" + strconv.Itoa(cfg.Services.User.Port)
	logger.GetLogger().Info("用户服务启动", zap.String("addr", addr))
	return userRouter.Run(addr)
}

// startMatchService 启动匹配服务
func startMatchService(cfg *config.Config, jwtManager *auth.JWTManager) error {
	matchService := match.NewService(database.DB)
	matchHandler := match.NewHandler(matchService)
	matchRouter := gin.New()
	matchRouter.Use(middleware.LoggerMiddleware(), middleware.CORSMiddleware(), gin.Recovery())
	matchHandler.RegisterRoutes(matchRouter, jwtManager)

	// 启动匹配引擎
	go matchService.StartMatching()

	addr := ":" + strconv.Itoa(cfg.Services.Match.Port)
	logger.GetLogger().Info("匹配服务启动", zap.String("addr", addr))
	return matchRouter.Run(addr)
}

// startBattleService 启动对战服务
func startBattleService(cfg *config.Config, jwtManager *auth.JWTManager) error {
	battleService := battle.NewService(database.DB)
	battleHandler := battle.NewHandler(battleService)
	battleRouter := gin.New()
	battleRouter.Use(middleware.LoggerMiddleware(), middleware.CORSMiddleware(), gin.Recovery())
	battleHandler.RegisterRoutes(battleRouter, jwtManager)

	addr := ":" + strconv.Itoa(cfg.Services.Battle.Port)
	logger.GetLogger().Info("对战服务启动", zap.String("addr", addr))
	return battleRouter.Run(addr)
}

// startProblemService 启动题目服务
func startProblemService(cfg *config.Config, jwtManager *auth.JWTManager) error {
	problemService := problem.NewService(database.DB)
	problemHandler := problem.NewHandler(problemService)
	problemRouter := gin.New()
	problemRouter.Use(middleware.LoggerMiddleware(), middleware.CORSMiddleware(), gin.Recovery())
	problemHandler.RegisterRoutes(problemRouter, jwtManager)

	addr := ":" + strconv.Itoa(cfg.Services.Problem.Port)
	logger.GetLogger().Info("题目服务启动", zap.String("addr", addr))
	return problemRouter.Run(addr)
}

// startReportService 启动战报服务
func startReportService(cfg *config.Config, jwtManager *auth.JWTManager) error {
	reportService := report.NewService(database.DB)
	reportHandler := report.NewHandler(reportService)
	reportRouter := gin.New()
	reportRouter.Use(middleware.LoggerMiddleware(), middleware.CORSMiddleware(), gin.Recovery())
	reportHandler.RegisterRoutes(reportRouter, jwtManager)

	addr := ":" + strconv.Itoa(cfg.Services.Report.Port)
	logger.GetLogger().Info("战报服务启动", zap.String("addr", addr))
	return reportRouter.Run(addr)
}

// startSpectatorService 启动观战服务
func startSpectatorService(cfg *config.Config, jwtManager *auth.JWTManager) error {
	spectatorService := spectator.NewService(database.DB)
	spectatorHandler := spectator.NewHandler(spectatorService)
	spectatorRouter := gin.New()
	spectatorRouter.Use(middleware.LoggerMiddleware(), middleware.CORSMiddleware(), gin.Recovery())
	spectatorHandler.RegisterRoutes(spectatorRouter, jwtManager)

	addr := ":" + strconv.Itoa(cfg.Services.Spectator.Port)
	logger.GetLogger().Info("观战服务启动", zap.String("addr", addr))
	return spectatorRouter.Run(addr)
}
