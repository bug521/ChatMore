package models

import (
	"time"
)

type Conversation struct {
	ID              int64           `json:"id" db:"id"`
	Title           string          `json:"title" db:"title"`
	UserID          int64           `json:"user_id" db:"user_id"`
	Tags            string          `json:"tags" db:"tags"`
	Metadata        string          `json:"metadata" db:"metadata"`
	ArchivedAt      *time.Time      `json:"archived_at" db:"archived_at"`
	LastMessageAt   *time.Time      `json:"last_message_at" db:"last_message_at"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at" db:"updated_at"`
}

type Turn struct {
	ID              int64           `json:"id" db:"id"`
	ConversationID  int64           `json:"conversation_id" db:"conversation_id"`
	Seq             int             `json:"seq" db:"seq"`
	UserMessage     string          `json:"user_message" db:"user_message"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
}

type TurnResult struct {
	ID              int64           `json:"id" db:"id"`
	TurnID          int64           `json:"turn_id" db:"turn_id"`
	ModelID         int64           `json:"model_id" db:"model_id"`
	Content         string          `json:"content" db:"content"`
	PromptTokens    int             `json:"prompt_tokens" db:"prompt_tokens"`
	CompletionTokens int            `json:"completion_tokens" db:"completion_tokens"`
	TotalTokens     int             `json:"total_tokens" db:"total_tokens"`
	LatencyMs       int             `json:"latency_ms" db:"latency_ms"`
	Status          string          `json:"status" db:"status"`
	Error           string          `json:"error" db:"error"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
}
