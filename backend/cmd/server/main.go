package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chatmore/chatmore/internal/config"
	"github.com/chatmore/chatmore/internal/handlers"
	"github.com/chatmore/chatmore/internal/middleware"
	"github.com/chatmore/chatmore/internal/repo"
	"github.com/chatmore/chatmore/internal/service/auth"
	"github.com/chatmore/chatmore/internal/service/conversation"
	"github.com/chatmore/chatmore/internal/service/provider"
	"github.com/chatmore/chatmore/internal/service/stats"
	"github.com/chatmore/chatmore/internal/sse"
	"github.com/chatmore/chatmore/internal/util"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("加载配置失败: %v", err))
	}

	// 初始化日志
	logger, err := zap.NewDevelopment()
	if err != nil {
		panic(fmt.Sprintf("初始化日志失败: %v", err))
	}
	zap.ReplaceGlobals(logger)

	// 连接数据库
	db, err := repo.NewMySQL(cfg.MySQL.DSN)
	if err != nil {
		logger.Fatal("连接数据库失败", zap.Error(err))
	}
	defer db.Close()

	// 初始化服务
	authSvc := auth.NewService(db, cfg)
	convSvc := conversation.NewService(db, cfg, logger)
	providerSvc := provider.NewService(logger)
	statsSvc := stats.NewService(db, logger)
	sseManager := sse.NewManager(logger)

	// 初始化处理器
	h := handlers.New(authSvc, convSvc, providerSvc, statsSvc, sseManager, cfg, logger)

	// 设置 Gin 模式
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建路由
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORS(cfg.CORS.AllowedOrigins))
	r.Use(middleware.Logger(logger))

	// 健康检查
	r.GET("/healthz", func(c *gin.Context) {
		util.Success(c, gin.H{"status": "ok"})
	})

	// 静态文件（可选）
	// r.Static("/static", "./static")

	// API 路由
	api := r.Group("/api")
	{
		// 认证相关
		auth := api.Group("/auth")
		{
			auth.POST("/login", h.Auth.Login)
			auth.POST("/refresh", h.Auth.Refresh)
			auth.POST("/logout", h.Auth.Logout)
			auth.GET("/me", middleware.Auth(cfg), h.Auth.Me)
			auth.POST("/change-password", middleware.Auth(cfg), h.Auth.ChangePassword)
		}

		// 模型管理
		models := api.Group("/models")
		models.Use(middleware.Auth(cfg))
		{
			models.GET("", h.Models.List)
			models.POST("", middleware.Admin(), h.Models.Create)
			models.PATCH("/:id", middleware.Admin(), h.Models.Update)
			models.POST("/:id/test", middleware.Admin(), h.Models.Test)
		}

		// 会话管理
		conv := api.Group("/conversations")
		conv.Use(middleware.Auth(cfg))
		{
			conv.POST("", h.Conversations.Create)
			conv.GET("", h.Conversations.List)
			conv.GET("/:id", h.Conversations.Get)
			conv.GET("/:id/messages", h.Conversations.GetMessages)
			conv.POST("/:id/messages", h.Conversations.SendMessage)
		}

		// 统计
		stats := api.Group("/stats")
		stats.Use(middleware.Auth(cfg))
		{
			stats.GET("/usage", h.Stats.Usage)
		}
	}

	// SSE 路由
	sseRoutes := r.Group("/streams")
	{
		sseRoutes.POST("/ticket", middleware.Auth(cfg), h.Streams.Ticket)
		sseRoutes.GET("/turn/:turn_id", h.Streams.Stream)
	}

	// 启动服务器
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: r,
	}

	go func() {
		logger.Info("服务器启动", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("服务器启动失败", zap.Error(err))
		}
	}()

	// 等待中断信号优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("正在关闭服务器...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("服务器强制关闭", zap.Error(err))
	}

	logger.Info("服务器已退出")
}

func NewDB(cfg *config.Config) (*sqlx.DB, error) {
	return repo.NewMySQL(cfg.MySQL.DSN)
}
