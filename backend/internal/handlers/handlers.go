package handlers

import (
	"github.com/chatmore/chatmore/internal/config"
	"github.com/chatmore/chatmore/internal/handlers/auth"
	"github.com/chatmore/chatmore/internal/handlers/models"
	"github.com/chatmore/chatmore/internal/handlers/conversations"
	"github.com/chatmore/chatmore/internal/handlers/streams"
	"github.com/chatmore/chatmore/internal/handlers/stats"
	"github.com/chatmore/chatmore/internal/service/auth"
	"github.com/chatmore/chatmore/internal/service/conversation"
	"github.com/chatmore/chatmore/internal/service/provider"
	"github.com/chatmore/chatmore/internal/service/stats"
	"github.com/chatmore/chatmore/internal/sse"
	"go.uber.org/zap"
)

type Handlers struct {
	Auth          *auth.Handler
	Models        *models.Handler
	Conversations *conversations.Handler
	Streams       *streams.Handler
	Stats         *stats.Handler
}

func New(
	authSvc *auth.Service,
	convSvc *conversation.Service,
	providerSvc *provider.Service,
	statsSvc *stats.Service,
	sseManager *sse.Manager,
	cfg *config.Config,
	logger *zap.Logger,
) *Handlers {
	return &Handlers{
		Auth:          auth.NewHandler(authSvc, cfg, logger),
		Models:        models.NewHandler(cfg, logger),
		Conversations: conversations.NewHandler(convSvc, cfg, logger),
		Streams:       streams.NewHandler(sseManager, authSvc, cfg, logger),
		Stats:         stats.NewHandler(statsSvc, cfg, logger),
	}
}
