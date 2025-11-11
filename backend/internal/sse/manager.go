package sse

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/chatmore/chatmore/internal/security"
	"go.uber.org/zap"
)

type Manager struct {
	logger       *zap.Logger
	clients      map[string]*Client
	clientsMutex sync.RWMutex
}

type Client struct {
	ID       string
	TurnID   string
	WriteCh  chan []byte
	CloseCh  chan struct{}
	Token    string
}

type Event struct {
	Type      string      `json:"type"`
	TurnID    string      `json:"turn_id"`
	ModelID   string      `json:"model_id,omitempty"`
	Seq       int         `json:"seq,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

func NewManager(logger *zap.Logger) *Manager {
	return &Manager{
		logger:  logger,
		clients: make(map[string]*Client),
	}
}

func (m *Manager) AddClient(turnID, streamToken string) *Client {
	m.clientsMutex.Lock()
	defer m.clientsMutex.Unlock()

	client := &Client{
		ID:       generateClientID(),
		TurnID:   turnID,
		WriteCh:  make(chan []byte, 100),
		CloseCh:  make(chan struct{}),
		Token:    streamToken,
	}

	m.clients[client.ID] = client
	m.logger.Info("添加SSE客户端", zap.String("client_id", client.ID), zap.String("turn_id", turnID))

	return client
}

func (m *Manager) RemoveClient(clientID string) {
	m.clientsMutex.Lock()
	defer m.clientsMutex.Unlock()

	if client, ok := m.clients[clientID]; ok {
		close(client.CloseCh)
		delete(m.clients, clientID)
		m.logger.Info("移除SSE客户端", zap.String("client_id", clientID))
	}
}

func (m *Manager) SendEvent(turnID string, event *Event) {
	m.clientsMutex.RLock()
	defer m.clientsMutex.RUnlock()

	data, err := eventToSSEData(event)
	if err != nil {
		m.logger.Error("序列化SSE事件失败", zap.Error(err))
		return
	}

	for _, client := range m.clients {
		if client.TurnID == turnID {
			select {
			case client.WriteCh <- data:
			default:
				m.logger.Warn("客户端写入通道已满", zap.String("client_id", client.ID))
			}
		}
	}
}

func (m *Manager) ValidateStreamToken(token string, jwtManager *security.JWTManager) error {
	_, err := jwtManager.ValidateStreamToken(token)
	return err
}

func eventToSSEData(event *Event) ([]byte, error) {
	var sb []byte

	if event.Type == "chunk" {
		chunkData := map[string]interface{}{
			"turn_id":  event.TurnID,
			"model_id": event.ModelID,
			"seq":      event.Seq,
			"delta":    event.Data,
			"ts":       event.Timestamp.Format(time.RFC3339),
		}
		data, _ := json.Marshal(chunkData)
		sb = append(sb, []byte("event: chunk\n")...)
		sb = append(sb, []byte("data: ")...)
		sb = append(sb, data...)
		sb = append(sb, []byte("\n\n")...)
	} else if event.Type == "final" {
		finalData := map[string]interface{}{
			"turn_id":  event.TurnID,
			"model_id": event.ModelID,
			"is_final": true,
			"usage":    event.Data,
			"ts":       event.Timestamp.Format(time.RFC3339),
		}
		data, _ := json.Marshal(finalData)
		sb = append(sb, []byte("event: final\n")...)
		sb = append(sb, []byte("data: ")...)
		sb = append(sb, data...)
		sb = append(sb, []byte("\n\n")...)
	} else if event.Type == "error" {
		errorData := map[string]interface{}{
			"turn_id":  event.TurnID,
			"model_id": event.ModelID,
			"is_final": true,
			"error":    event.Data,
			"ts":       event.Timestamp.Format(time.RFC3339),
		}
		data, _ := json.Marshal(errorData)
		sb = append(sb, []byte("event: error\n")...)
		sb = append(sb, []byte("data: ")...)
		sb = append(sb, data...)
		sb = append(sb, []byte("\n\n")...)
	} else if event.Type == "done" {
		doneData := map[string]interface{}{
			"turn_id":          event.TurnID,
			"models_total":     event.Data.(map[string]interface{})["models_total"],
			"models_succeeded": event.Data.(map[string]interface{})["models_succeeded"],
			"models_failed":    event.Data.(map[string]interface{})["models_failed"],
		}
		data, _ := json.Marshal(doneData)
		sb = append(sb, []byte("event: done\n")...)
		sb = append(sb, []byte("data: ")...)
		sb = append(sb, data...)
		sb = append(sb, []byte("\n\n")...)
	}

	return sb, nil
}

func generateClientID() string {
	return "client_" + time.Now().Format("20060102150405") + "_" + time.Now().UnixNano()
}
