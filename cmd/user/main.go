package main

import (
	"log"
	"strconv"

	"github.com/AAAxianyu/CodeRoulette-be/internal/config"
	"github.com/AAAxianyu/CodeRoulette-be/internal/database"
	"github.com/AAAxianyu/CodeRoulette-be/internal/services/user"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/auth"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/logger"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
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

	// 创建用户服务
	userService := user.NewService(database.DB)

	// 创建用户处理器
	userHandler := user.NewHandler(userService)

	// 设置Gin模式
	if cfg.Log.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建路由
	r := gin.New()

	// 添加中间件
	r.Use(middleware.LoggerMiddleware())
	r.Use(middleware.CORSMiddleware())
	r.Use(gin.Recovery())

	// 设置JWT管理器到上下文
	r.Use(func(c *gin.Context) {
		c.Set("jwt_manager", jwtManager)
		c.Next()
	})

	// 注册路由
	userHandler.RegisterRoutes(r, jwtManager)

	// 启动服务器
	addr := ":" + strconv.Itoa(cfg.Services.User.Port)
	logger.GetLogger().Info("用户服务启动", zap.Int("port", cfg.Services.User.Port))
	if err := r.Run(addr); err != nil {
		log.Fatal("启动服务器失败:", err)
	}
}
