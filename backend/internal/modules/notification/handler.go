package notification

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/httpx"
)

type SessionChecker interface {
	SessionActive(ctx context.Context, sessionID uuid.UUID) (bool, error)
}

type Handler struct {
	service  *Service
	hub      *Hub
	clock    clock.Clock
	sessions SessionChecker
}

func NewHandler(service *Service, hub *Hub, clk clock.Clock, sessions SessionChecker) *Handler {
	return &Handler{service: service, hub: hub, clock: clk, sessions: sessions}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.PageParams(r)
	if err != nil {
		return err
	}
	items, err := h.service.List(r.Context(), httpx.Actor(r), httpx.QueryBool(r, "unread"), page)
	if err != nil {
		return err
	}
	out := make([]notificationResponse, len(items))
	for i, item := range items {
		out[i] = toResponse(item)
	}
	return httpx.Paginate(w, out, page, func(item notificationResponse) uuid.UUID { return item.ID })
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	item, err := h.service.Get(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toResponse(item))
}

func (h *Handler) unread(w http.ResponseWriter, r *http.Request) error {
	count, err := h.service.UnreadCount(r.Context(), httpx.Actor(r))
	if err != nil {
		return err
	}
	return httpx.OK(w, unreadResponse{UnreadCount: count})
}

func (h *Handler) markRead(w http.ResponseWriter, r *http.Request) error {
	var req readRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	count, err := h.service.MarkRead(r.Context(), httpx.Actor(r), req.IDs, req.All)
	if err != nil {
		return err
	}
	return httpx.OK(w, unreadResponse{UnreadCount: count})
}

func (h *Handler) preferences(w http.ResponseWriter, r *http.Request) error {
	prefs, err := h.service.Preferences(r.Context(), httpx.Actor(r))
	if err != nil {
		return err
	}
	return httpx.OK(w, toPreferences(prefs))
}

func (h *Handler) setPreferences(w http.ResponseWriter, r *http.Request) error {
	var req preferencesRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	prefs, err := h.service.SetPreferences(r.Context(), httpx.Actor(r), req.Muted)
	if err != nil {
		return err
	}
	return httpx.OK(w, toPreferences(prefs))
}

func (h *Handler) subscribe(w http.ResponseWriter, r *http.Request) error {
	var req subscriptionRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	sub, err := h.service.Subscribe(r.Context(), httpx.Actor(r), req.subscription())
	if err != nil {
		return err
	}
	return httpx.Created(w, subscriptionResponse{ID: sub.ID, UserAgent: sub.UserAgent, CreatedAt: sub.CreatedAt})
}

func (h *Handler) unsubscribe(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	if err := h.service.Unsubscribe(r.Context(), httpx.Actor(r), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) stillValid(ctx context.Context, sessionID uuid.UUID, checkedAt *time.Time) bool {
	now := h.clock.Now()
	if now.Sub(*checkedAt) < config.StreamSessionCheckInterval {
		return true
	}
	*checkedAt = now
	active, err := h.sessions.SessionActive(ctx, sessionID)
	return err != nil || active
}

func (h *Handler) stream(w http.ResponseWriter, r *http.Request) error {
	actor := httpx.Actor(r)
	signals, cancel := h.hub.Subscribe(actor.UserID)
	defer cancel()
	stream, err := httpx.OpenStream(w, h.clock)
	if err != nil {
		return err
	}
	ticker := httpx.HeartbeatTicker()
	defer ticker.Stop()
	checkedAt := h.clock.Now()
	for {
		select {
		case <-r.Context().Done():
			return nil
		case <-ticker.C:
			if !h.stillValid(r.Context(), actor.SessionID, &checkedAt) {
				return nil
			}
			if err := stream.Heartbeat(); err != nil {
				return nil
			}
		case signal := <-signals:
			if err := stream.Send("notification", signal); err != nil {
				return nil
			}
		}
	}
}
