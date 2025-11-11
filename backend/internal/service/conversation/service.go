package conversation

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/chatmore/chatmore/internal/config"
	"github.com/chatmore/chatmore/internal/models"
	"github.com/chatmore/chatmore/internal/repo"
	"github.com/chatmore/chatmore/internal/service/provider"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

type Service struct {
	db        *sqlx.DB
	cfg       *config.Config
	logger    *zap.Logger
	provSvc   *provider.Service
}

func NewService(db *sqlx.DB, cfg *config.Config, logger *zap.Logger) *Service {
	return &Service{
		db:      db,
		cfg:     cfg,
		logger:  logger,
		provSvc: provider.NewService(logger),
	}
}

type CreateConversationRequest struct {
	Title   string            `json:"title"`
	Tags    []string          `json:"tags"`
	Model   int64             `json:"model"`
	Params  map[string]interface{} `json:"params"`
}

type SendMessageRequest struct {
	Message string                 `json:"message" binding:"required"`
	Params  map[string]interface{} `json:"params"`
}

type SendMessageResponse struct {
	TurnID int64 `json:"turn_id"`
}

type MessageView struct {
	ID              int64           `json:"id"`
	Seq             int             `json:"seq"`
	UserMessage     string          `json:"user_message"`
	Results         []ResultView    `json:"results"`
	CreatedAt       time.Time       `json:"created_at"`
}

type ResultView struct {
	ModelID          int64  `json:"model_id"`
	ModelName        string `json:"model_name"`
	Content          string `json:"content"`
	Status           string `json:"status"`
	PromptTokens     int    `json:"prompt_tokens"`
	CompletionTokens int    `json:"completion_tokens"`
	TotalTokens      int    `json:"total_tokens"`
	LatencyMs        int    `json:"latency_ms"`
	Error            string `json:"error"`
	CreatedAt        time.Time `json:"created_at"`
}

func (s *Service) CreateConversation(userID int64, req *CreateConversationRequest) (*models.Conversation, error) {
	tagsJSON, _ := json.Marshal(req.Tags)
	metadataJSON, _ := json.Marshal(req.Params)

	result, err := s.db.Exec(
		"INSERT INTO conversations (title, user_id, tags, metadata) VALUES (?, ?, ?, ?)",
		req.Title,
		userID,
		string(tagsJSON),
		string(metadataJSON),
	)
	if err != nil {
		return nil, fmt.Errorf("创建会话失败: %w", err)
	}

	id, _ := result.LastInsertId()

	conv := &models.Conversation{
		ID:          id,
		Title:       req.Title,
		UserID:      userID,
		Tags:        string(tagsJSON),
		Metadata:    string(metadataJSON),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return conv, nil
}

func (s *Service) ListConversations(userID int64, limit, offset int) ([]*models.Conversation, error) {
	var convs []*models.Conversation
	query := "SELECT * FROM conversations WHERE user_id = ? AND archived_at IS NULL ORDER BY last_message_at DESC, created_at DESC LIMIT ? OFFSET ?"
	if err := s.db.Select(&convs, query, userID, limit, offset); err != nil {
		return nil, fmt.Errorf("查询会话列表失败: %w", err)
	}

	return convs, nil
}

func (s *Service) GetConversation(userID, convID int64) (*models.Conversation, error) {
	var conv models.Conversation
	query := "SELECT * FROM conversations WHERE id = ? AND user_id = ?"
	if err := s.db.Get(&conv, query, convID, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("CONVERSATION_NOT_FOUND")
		}
		return nil, fmt.Errorf("查询会话失败: %w", err)
	}

	return &conv, nil
}

func (s *Service) GetMessages(convID int64) ([]MessageView, error) {
	var messages []MessageView

	turns, err := s.getTurns(convID)
	if err != nil {
		return nil, err
	}

	for _, turn := range turns {
		results, err := s.getTurnResults(turn.ID)
		if err != nil {
			return nil, err
		}

		var resultViews []ResultView
		for _, result := range results {
			model, _ := s.getModel(result.ModelID)
			resultViews = append(resultViews, ResultView{
				ModelID:          result.ModelID,
				ModelName:        model.Name,
				Content:          result.Content,
				Status:           result.Status,
				PromptTokens:     result.PromptTokens,
				CompletionTokens: result.CompletionTokens,
				TotalTokens:      result.TotalTokens,
				LatencyMs:        result.LatencyMs,
				Error:            result.Error,
				CreatedAt:        result.CreatedAt,
			})
		}

		messages = append(messages, MessageView{
			ID:          turn.ID,
			Seq:         turn.Seq,
			UserMessage: turn.UserMessage,
			Results:     resultViews,
			CreatedAt:   turn.CreatedAt,
		})
	}

	return messages, nil
}

func (s *Service) SendMessage(userID, convID int64, req *SendMessageRequest) (*SendMessageResponse, error) {
	var seq int
	s.db.Get(&seq, "SELECT COALESCE(MAX(seq), 0) + 1 FROM turns WHERE conversation_id = ?", convID)

	result, err := s.db.Exec(
		"INSERT INTO turns (conversation_id, seq, user_message) VALUES (?, ?, ?)",
		convID,
		seq,
		req.Message,
	)
	if err != nil {
		return nil, fmt.Errorf("创建turn失败: %w", err)
	}

	turnID, _ := result.LastInsertId()

	// 获取启用的模型
	models, err := s.getEnabledModels()
	if err != nil {
		return nil, fmt.Errorf("获取模型列表失败: %w", err)
	}

	if len(models) == 0 {
		return nil, fmt.Errorf("没有启用的模型")
	}

	// 并行调用模型
	g, ctx := errgroup.WithContext(ctx)
	for _, model := range models {
		model := model
		g.Go(func() error {
			return s.callModelAsync(ctx, turnID, &model, req)
		})
	}

	if err := g.Wait(); err != nil {
		s.logger.Error("调用模型失败", zap.Error(err))
	}

	// 更新最后消息时间
	_, _ = s.db.Exec("UPDATE conversations SET last_message_at = NOW() WHERE id = ?", convID)

	return &SendMessageResponse{TurnID: turnID}, nil
}

func (s *Service) callModelAsync(ctx context.Context, turnID int64, model *models.Model, req *SendMessageRequest) error {
	start := time.Now()

	// 创建turn_result记录
	result, err := s.db.Exec(
		"INSERT INTO turn_results (turn_id, model_id, status) VALUES (?, ?, 'pending')",
		turnID,
		model.ID,
	)
	if err != nil {
		return fmt.Errorf("创建turn_result失败: %w", err)
	}

	resultID, _ := result.LastInsertId()

	// 更新状态为streaming
	_, _ = s.db.Exec("UPDATE turn_results SET status = 'streaming' WHERE id = ?", resultID)

	// 构建请求
	chatReq := &provider.ChatRequest{
		Messages: []provider.ChatMessage{
			{Role: "user", Content: req.Message},
		},
		Temperature: 0.7,
		TopP:        1.0,
		MaxTokens:   2048,
	}

	// 应用自定义参数
	if req.Params != nil {
		if temp, ok := req.Params["temperature"].(float64); ok {
			chatReq.Temperature = float32(temp)
		}
		if topp, ok := req.Params["top_p"].(float64); ok {
			chatReq.TopP = float32(topp)
		}
		if maxTokens, ok := req.Params["max_tokens"].(float64); ok {
			chatReq.MaxTokens = int(maxTokens)
		}
	}

	// 调用模型
	resp, err := s.provSvc.CallModel(model.BaseURL, "", model, chatReq)
	latency := int(time.Since(start).Milliseconds())

	if err != nil {
		// 更新错误状态
		_, _ = s.db.Exec(
			"UPDATE turn_results SET status = 'error', error = ?, latency_ms = ? WHERE id = ?",
			err.Error(),
			latency,
			resultID,
		)
		return err
	}

	// 更新成功状态
	content := resp.Choices[0].Message.Content
	_, _ = s.db.Exec(
		"UPDATE turn_results SET status = 'completed', content = ?, prompt_tokens = ?, completion_tokens = ?, total_tokens = ?, latency_ms = ? WHERE id = ?",
		content,
		resp.Usage.PromptTokens,
		resp.Usage.CompletionTokens,
		resp.Usage.TotalTokens,
		latency,
		resultID,
	)

	return nil
}

func (s *Service) getTurns(convID int64) ([]models.Turn, error) {
	var turns []models.Turn
	query := "SELECT * FROM turns WHERE conversation_id = ? ORDER BY seq ASC"
	if err := s.db.Select(&turns, query, convID); err != nil {
		return nil, fmt.Errorf("查询turns失败: %w", err)
	}
	return turns, nil
}

func (s *Service) getTurnResults(turnID int64) ([]models.TurnResult, error) {
	var results []models.TurnResult
	query := "SELECT * FROM turn_results WHERE turn_id = ? ORDER BY model_id ASC"
	if err := s.db.Select(&results, query, turnID); err != nil {
		return nil, fmt.Errorf("查询turn_results失败: %w", err)
	}
	return results, nil
}

func (s *Service) getEnabledModels() ([]models.Model, error) {
	var models []models.Model
	query := "SELECT * FROM models WHERE enabled = TRUE ORDER BY id ASC"
	if err := s.db.Select(&models, query); err != nil {
		return nil, fmt.Errorf("查询模型失败: %w", err)
	}
	return models, nil
}

func (s *Service) getModel(modelID int64) (*models.Model, error) {
	var model models.Model
	query := "SELECT * FROM models WHERE id = ?"
	if err := s.db.Get(&model, query, modelID); err != nil {
		return nil, fmt.Errorf("查询模型失败: %w", err)
	}
	return &model, nil
}
