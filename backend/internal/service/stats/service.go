package stats

import (
	"fmt"
	"time"

	"github.com/chatmore/chatmore/internal/models"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

type Service struct {
	db     *sqlx.DB
	logger *zap.Logger
}

func NewService(db *sqlx.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

type UsageRequest struct {
	From time.Time
	To   time.Time
}

type UsageResponse struct {
	TotalRequests   int64                        `json:"total_requests"`
	SuccessRequests int64                        `json:"success_requests"`
	FailedRequests  int64                        `json:"failed_requests"`
	TotalTokens     int64                        `json:"total_tokens"`
	ByModel         []models.StatUsage          `json:"by_model"`
}

func (s *Service) GetUsage(req *UsageRequest) (*UsageResponse, error) {
	var resp UsageResponse

	// 总体统计
	s.db.Get(&resp.TotalRequests, "SELECT COUNT(*) FROM turn_results WHERE created_at BETWEEN ? AND ?", req.From, req.To)
	s.db.Get(&resp.SuccessRequests, "SELECT COUNT(*) FROM turn_results WHERE status = 'completed' AND created_at BETWEEN ? AND ?", req.From, req.To)
	s.db.Get(&resp.FailedRequests, "SELECT COUNT(*) FROM turn_results WHERE status = 'error' AND created_at BETWEEN ? AND ?", req.From, req.To)
	s.db.Get(&resp.TotalTokens, "SELECT COALESCE(SUM(total_tokens), 0) FROM turn_results WHERE status = 'completed' AND created_at BETWEEN ? AND ?", req.From, req.To)

	// 按模型统计
	var byModel []models.StatUsage
	query := `
		SELECT
			m.id as model_id,
			m.name as model_name,
			COUNT(*) as total_requests,
			SUM(CASE WHEN tr.status = 'completed' THEN 1 ELSE 0 END) as success_requests,
			SUM(CASE WHEN tr.status = 'error' THEN 1 ELSE 0 END) as failed_requests,
			AVG(tr.latency_ms) as avg_latency_ms,
			COALESCE(SUM(CASE WHEN tr.status = 'completed' THEN tr.total_tokens ELSE 0 END), 0) as total_tokens
		FROM models m
		LEFT JOIN turn_results tr ON m.id = tr.model_id AND tr.created_at BETWEEN ? AND ?
		GROUP BY m.id, m.name
	`
	if err := s.db.Select(&byModel, query, req.From, req.To); err != nil {
		return nil, fmt.Errorf("查询模型统计失败: %w", err)
	}

	resp.ByModel = byModel

	return &resp, nil
}
