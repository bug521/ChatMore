package conversations

import (
	"strconv"

	"github.com/chatmore/chatmore/internal/config"
	"github.com/chatmore/chatmore/internal/service/conversation"
	"github.com/chatmore/chatmore/internal/util"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handler struct {
	convSvc *conversation.Service
	cfg     *config.Config
	logger  *zap.Logger
}

func NewHandler(convSvc *conversation.Service, cfg *config.Config, logger *zap.Logger) *Handler {
	return &Handler{
		convSvc: convSvc,
		cfg:     cfg,
		logger:  logger,
	}
}

func (h *Handler) Create(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		util.Error(c, 401, "未登录")
		return
	}

	var req conversation.CreateConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.ValidationError(c, err.Error())
		return
	}

	conv, err := h.convSvc.CreateConversation(userID.(int64), &req)
	if err != nil {
		h.logger.Error("创建会话失败", zap.Error(err))
		util.Error(c, 500, "创建失败")
		return
	}

	util.Success(c, conv)
}

func (h *Handler) List(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		util.Error(c, 401, "未登录")
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	convs, err := h.convSvc.ListConversations(userID.(int64), limit, offset)
	if err != nil {
		h.logger.Error("查询会话列表失败", zap.Error(err))
		util.Error(c, 500, "查询失败")
		return
	}

	util.Success(c, convs)
}

func (h *Handler) Get(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		util.Error(c, 401, "未登录")
		return
	}

	convID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		util.ValidationError(c, "无效的会话ID")
		return
	}

	conv, err := h.convSvc.GetConversation(userID.(int64), convID)
	if err != nil {
		if err.Error() == "CONVERSATION_NOT_FOUND" {
			util.Error(c, 404, "会话不存在")
		} else {
			util.Error(c, 500, "查询失败")
		}
		return
	}

	util.Success(c, conv)
}

func (h *Handler) GetMessages(c *gin.Context) {
	convID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		util.ValidationError(c, "无效的会话ID")
		return
	}

	messages, err := h.convSvc.GetMessages(convID)
	if err != nil {
		h.logger.Error("查询消息失败", zap.Error(err))
		util.Error(c, 500, "查询失败")
		return
	}

	util.Success(c, messages)
}

func (h *Handler) SendMessage(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		util.Error(c, 401, "未登录")
		return
	}

	convID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		util.ValidationError(c, "无效的会话ID")
		return
	}

	var req conversation.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.ValidationError(c, err.Error())
		return
	}

	resp, err := h.convSvc.SendMessage(userID.(int64), convID, &req)
	if err != nil {
		h.logger.Error("发送消息失败", zap.Error(err))
		util.Error(c, 500, "发送失败")
		return
	}

	util.Success(c, resp)
}
