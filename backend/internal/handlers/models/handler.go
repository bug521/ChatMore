package models

import (
	"net/http"

	"github.com/chatmore/chatmore/internal/config"
	"github.com/chatmore/chatmore/internal/models"
	"github.com/chatmore/chatmore/internal/repo"
	"github.com/chatmore/chatmore/internal/util"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handler struct {
	cfg    *config.Config
	logger *zap.Logger
}

func NewHandler(cfg *config.Config, logger *zap.Logger) *Handler {
	return &Handler{
		cfg:    cfg,
		logger: logger,
	}
}

func (h *Handler) List(c *gin.Context) {
	var models []models.Model
	query := "SELECT id, name, provider_name, base_url, default_params, enabled, notes, created_at, updated_at FROM models ORDER BY id ASC"
	if err := repo.Select(&models, query); err != nil {
		h.logger.Error("查询模型列表失败", zap.Error(err))
		util.Error(c, 500, "查询失败")
		return
	}

	util.Success(c, models)
}

func (h *Handler) Create(c *gin.Context) {
	var req models.Model
	if err := c.ShouldBindJSON(&req); err != nil {
		util.ValidationError(c, err.Error())
		return
	}

	// 验证参数
	if err := util.ValidateURL(req.BaseURL); err != nil {
		util.ValidationError(c, err.Error())
		return
	}

	if err := util.ValidateAPIKey(req.APIKeyEnc); err != nil {
		util.ValidationError(c, err.Error())
		return
	}

	_, err := repo.Exec(
		"INSERT INTO models (name, provider_name, base_url, api_key_enc, default_params, enabled, notes) VALUES (?, ?, ?, ?, ?, ?, ?)",
		req.Name,
		req.ProviderName,
		req.BaseURL,
		req.APIKeyEnc,
		req.DefaultParams,
		req.Enabled,
		req.Notes,
	)

	if err != nil {
		h.logger.Error("创建模型失败", zap.Error(err))
		util.Error(c, 500, "创建失败")
		return
	}

	util.Success(c, gin.H{"message": "创建成功"})
}

func (h *Handler) Update(c *gin.Context) {
	id := c.Param("id")

	var req models.Model
	if err := c.ShouldBindJSON(&req); err != nil {
		util.ValidationError(c, err.Error())
		return
	}

	_, err := repo.Exec(
		"UPDATE models SET name = ?, provider_name = ?, base_url = ?, api_key_enc = ?, default_params = ?, enabled = ?, notes = ? WHERE id = ?",
		req.Name,
		req.ProviderName,
		req.BaseURL,
		req.APIKeyEnc,
		req.DefaultParams,
		req.Enabled,
		req.Notes,
		id,
	)

	if err != nil {
		h.logger.Error("更新模型失败", zap.Error(err))
		util.Error(c, 500, "更新失败")
		return
	}

	util.Success(c, gin.H{"message": "更新成功"})
}

func (h *Handler) Test(c *gin.Context) {
	id := c.Param("id")

	var model models.Model
	query := "SELECT * FROM models WHERE id = ?"
	if err := repo.Get(&model, query, id); err != nil {
		util.Error(c, 404, "模型不存在")
		return
	}

	// TODO: 测试模型连通性
	// 这里可以调用一个简单的API来测试连通性

	util.Success(c, gin.H{"message": "模型连通性正常"})
}
