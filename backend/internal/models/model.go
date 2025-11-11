package models

import (
	"time"
)

type Model struct {
	ID              int64      `json:"id" db:"id"`
	Name            string     `json:"name" db:"name"`
	ProviderName    string     `json:"provider_name" db:"provider_name"`
	BaseURL         string     `json:"base_url" db:"base_url"`
	APIKeyEnc       string     `json:"-" db:"api_key_enc"`
	DefaultParams   string     `json:"default_params" db:"default_params"`
	Enabled         bool       `json:"enabled" db:"enabled"`
	Notes           string     `json:"notes" db:"notes"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
}

type StatUsage struct {
	ModelID         int64   `json:"model_id" db:"model_id"`
	ModelName       string  `json:"model_name" db:"model_name"`
	TotalRequests   int     `json:"total_requests" db:"total_requests"`
	SuccessRequests int     `json:"success_requests" db:"success_requests"`
	FailedRequests  int     `json:"failed_requests" db:"failed_requests"`
	AvgLatencyMs    float64 `json:"avg_latency_ms" db:"avg_latency_ms"`
	P95LatencyMs    int     `json:"p95_latency_ms" db:"p95_latency_ms"`
	TotalTokens     int     `json:"total_tokens" db:"total_tokens"`
	PromptTokens    int     `json:"prompt_tokens" db:"prompt_tokens"`
	CompletionTokens int    `json:"completion_tokens" db:"completion_tokens"`
}
