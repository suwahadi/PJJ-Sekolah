package notification

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"

	"github.com/google/uuid"

	"pjj/internal/platform/cache"
	"pjj/internal/platform/config"
)

type delivered struct {
	UserID uuid.UUID `json:"user_id"`
	ID     uuid.UUID `json:"id"`
}

type envelope struct {
	Type  string      `json:"type"`
	Items []delivered `json:"items"`
}

type Hub struct {
	cache  *cache.Cache
	logger *slog.Logger
	mu     sync.Mutex
	subs   map[uuid.UUID]map[chan Signal]struct{}
}

func NewHub(c *cache.Cache, logger *slog.Logger) *Hub {
	return &Hub{cache: c, logger: logger, subs: map[uuid.UUID]map[chan Signal]struct{}{}}
}

func (h *Hub) Subscribe(userID uuid.UUID) (<-chan Signal, func()) {
	ch := make(chan Signal, config.NotificationBufferSize)
	h.mu.Lock()
	if h.subs[userID] == nil {
		h.subs[userID] = map[chan Signal]struct{}{}
	}
	h.subs[userID][ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		delete(h.subs[userID], ch)
		if len(h.subs[userID]) == 0 {
			delete(h.subs, userID)
		}
		h.mu.Unlock()
	}
}

func (h *Hub) dispatch(msg envelope) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, item := range msg.Items {
		for ch := range h.subs[item.UserID] {
			select {
			case ch <- Signal{ID: item.ID, Type: msg.Type}:
			default:
			}
		}
	}
}

func (h *Hub) Listen(ctx context.Context) {
	pubsub := h.cache.Subscribe(ctx, config.NotificationChannel)
	defer func() { _ = pubsub.Close() }()
	messages := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case raw, ok := <-messages:
			if !ok {
				return
			}
			var msg envelope
			if err := json.Unmarshal([]byte(raw.Payload), &msg); err != nil {
				h.logger.WarnContext(ctx, "notification signal ignored", "error", err)
				continue
			}
			h.dispatch(msg)
		}
	}
}
