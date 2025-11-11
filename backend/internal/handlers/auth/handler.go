package auth

import (
	"net/http"
	"time"

	"github.com/chatmore/chatmore/internal/config"
	"github.com/chatmore/chatmore/internal/service/auth"
	"github.com/chatmore/chatmore/internal/util"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handler struct {
	authSvc *auth.Service
	cfg     *config.Config
	logger  *zap.Logger
}

func NewHandler(authSvc *auth.Service, cfg *config.Config, logger *zap.Logger) *Handler {
	return &Handler{
		authSvc: authSvc,
		cfg:     cfg,
		logger:  logger,
	}
}

func (h *Handler) Login(c *gin.Context) {
	var req auth.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("登录参数验证失败", zap.Error(err))
		util.ValidationError(c, err.Error())
		return
	}

	resp, err := h.authSvc.Login(&req, c.Request)
	if err != nil {
		h.logger.Warn("登录失败", zap.String("email", req.Email), zap.Error(err))
		if err.Error() == "AUTH_INVALID_CREDENTIALS" {
			util.Error(c, 401, "邮箱或密码错误")
		} else if err.Error() == "AUTH_ACCOUNT_LOCKED" {
			util.Error(c, 423, "账号已被锁定")
		} else {
			util.Error(c, 500, "登录失败")
		}
		return
	}

	// 设置Refresh Token Cookie
	c.SetCookie("refresh_token", resp.RefreshToken, int(h.authSvc.GetRefreshTTL().Seconds()), "/", "", h.cfg.Cookie.Secure, true)

	util.Success(c, resp)
}

func (h *Handler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		util.Error(c, 401, "缺少refresh token")
		return
	}

	resp, err := h.authSvc.Refresh(refreshToken, c.Request)
	if err != nil {
		h.logger.Warn("刷新token失败", zap.Error(err))
		util.Error(c, 401, "token刷新失败")
		return
	}

	// 设置新的Refresh Token Cookie
	c.SetCookie("refresh_token", resp.RefreshToken, int(h.authSvc.GetRefreshTTL().Seconds()), "/", "", h.cfg.Cookie.Secure, true)

	util.Success(c, resp)
}

func (h *Handler) Logout(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err == nil {
		_ = h.authSvc.Logout(refreshToken)
	}

	c.SetCookie("refresh_token", "", -1, "/", "", h.cfg.Cookie.Secure, true)
	util.Success(c, gin.H{"message": "登出成功"})
}

func (h *Handler) Me(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		util.Error(c, 401, "未登录")
		return
	}

	user, err := h.authSvc.GetCurrentUser(userID.(int64))
	if err != nil {
		util.Error(c, 401, "获取用户信息失败")
		return
	}

	util.Success(c, user)
}

func (h *Handler) ChangePassword(c *gin.Context) {
	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		util.ValidationError(c, err.Error())
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		util.Error(c, 401, "未登录")
		return
	}

	if err := h.authSvc.ChangePassword(userID.(int64), req.OldPassword, req.NewPassword); err != nil {
		if err.Error() == "AUTH_INVALID_CREDENTIALS" {
			util.Error(c, 400, "旧密码错误")
		} else {
			util.Error(c, 500, "修改密码失败")
		}
		return
	}

	util.Success(c, gin.H{"message": "密码修改成功"})
}
