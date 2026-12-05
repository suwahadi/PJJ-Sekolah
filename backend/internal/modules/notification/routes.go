package notification

import "pjj/internal/platform/httpx"

func (h *Handler) Routes(r *httpx.Router) {
	r.Handle("GET /notifications", h.list)
	r.Handle("GET /notifications/unread-count", h.unread)
	r.Handle("GET /notifications/{id}", h.get)
	r.Handle("POST /notifications/read", h.markRead)
	r.Handle("GET /notification-preferences", h.preferences)
	r.Handle("PUT /notification-preferences", h.setPreferences)
	r.Handle("POST /push-subscriptions", h.subscribe)
	r.Handle("DELETE /push-subscriptions/{id}", h.unsubscribe)
	r.Handle("GET /stream", h.stream)
}
