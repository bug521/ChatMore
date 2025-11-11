package streams

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/chatmore/chatmore/internal/config"
	"github.com/chatmore/chatmore/internal/security"
	"github.com/chatmore/chatmore/internal/sse"
	"github.com/chatmore/chatmore/internal/service/auth"
	"github.com/chatmore/chatmore/internal/util"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handler struct {
	sseManager *sse.Manager
	authSvc    *auth.Service
	cfg        *config.Config
	logger     *zap.Logger
}

func NewHandler(sseManager *sse.Manager, authSvc *auth.Service, cfg *config.Config, logger *zap.Logger) *Handler {
	return &Handler{
		sseManager: sseManager,
		authSvc:    authSvc,
		cfg:        cfg,
		logger:     logger,
	}
}

func (h *Handler) Ticket(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		util.Error(c, 401, "未登录")
		return
	}

	jwtManager, err := security.NewJWTManager(h.cfg)
	if err != nil {
		util.Error(c, 500, "JWT管理器初始化失败")
		return
	}

	streamToken, err := jwtManager.GenerateStreamToken(userID.(int64))
	if err != nil {
		h.logger.Error("生成stream token失败", zap.Error(err))
		util.Error(c, 500, "生成token失败")
		return
	}

	util.Success(c, gin.H{
		"stream_token": streamToken,
		"expires_in":   int(jwtManager.GetRefreshTTL().Seconds()),
	})
}

func (h *Handler) Stream(c *gin.Context) {
	turnID := c.Param("turn_id")
	streamToken := c.Query("st")

	if streamToken == "" {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("Access-Control-Allow-Origin", "*")

		c.Writer.Write([]byte("data: {\"error\":\"缺少stream token\"}\n\n"))
		c.Writer.Flush()
		c.Abort()
		return
	}

	jwtManager, err := security.NewJWTManager(h.cfg)
	if err != nil {
		util.Error(c, 500, "JWT管理器初始化失败")
		return
	}

	if err := h.sseManager.ValidateStreamToken(streamToken, jwtManager); err != nil {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("Access-Control-Allow-Origin", "*")

		c.Writer.Write([]byte("data: {\"error\":\"无效的stream token\"}\n\n"))
		c.Writer.Flush()
		c.Abort()
		return
	}

	// 添加客户端
	client := h.sseManager.AddClient(turnID, streamToken)

	// 设置SSE头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	// 保持连接
	c.Writer.Write([]byte(": ok\n\n"))
	c.Writer.Flush()

	// 发送心跳
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.Done():
			h.sseManager.RemoveClient(client.ID)
			return
		case <-ticker.C:
			c.Writer.Write([]byte(": ping\n\n"))
			c.Writer.Flush()
		case data := <-client.WriteCh:
			c.Writer.Write(data)
			c.Writer.Flush()
		}
	}
}
