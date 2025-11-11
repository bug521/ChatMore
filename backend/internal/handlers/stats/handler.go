package stats

import (
	"strconv"
	"time"

	"github.com/chatmore/chatmore/internal/config"
	"github.com/chatmore/chatmore/internal/service/stats"
	"github.com/chatmore/chatmore/internal/util"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handler struct {
	statsSvc *stats.Service
	cfg      *config.Config
	logger   *zap.Logger
}

func NewHandler(statsSvc *stats.Service, cfg *config.Config, logger *zap.Logger) *Handler {
	return &Handler{
		statsSvc: statsSvc,
		cfg:      cfg,
		logger:   logger,
	}
}

func (h *Handler) Usage(c *gin.Context) {
	fromStr := c.Query("from")
	toStr := c.Query("to")

	var from, to time.Time
	var err error

	if fromStr == "" {
		from = time.Now().AddDate(0, 0, -7) // 默认7天
	} else {
		from, err = time.Parse(time.RFC3339, fromStr)
		if err != nil {
			util.ValidationError(c, "无效的from时间格式")
			return
		}
	}

	if toStr == "" {
		to = time.Now()
	} else {
		to, err = time.Parse(time.RFC3339, toStr)
		if err != nil {
			util.ValidationError(c, "无效的to时间格式")
			return
		}
	}

	resp, err := h.statsSvc.GetUsage(&stats.UsageRequest{
		From: from,
		To:   to,
	})

	if err != nil {
		h.logger.Error("获取统计失败", zap.Error(err))
		util.Error(c, 500, "获取统计失败")
		return
	}

	util.Success(c, resp)
}
