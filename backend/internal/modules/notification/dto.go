package notification

import (
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/push"
)

type notificationResponse struct {
	ID          uuid.UUID  `json:"id"`
	Type        string     `json:"type"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	EntityID    uuid.UUID  `json:"entity_id"`
	ClassroomID *uuid.UUID `json:"classroom_id"`
	ReadAt      *time.Time `json:"read_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

func toResponse(n Notification) notificationResponse {
	return notificationResponse{
		ID: n.ID, Type: n.Type, Title: n.Title(), Body: n.Body(), EntityID: n.EntityID, ClassroomID: n.ClassroomID,
		ReadAt: n.ReadAt, CreatedAt: n.CreatedAt,
	}
}

type readRequest struct {
	IDs []uuid.UUID `json:"ids"`
	All bool        `json:"all"`
}

type unreadResponse struct {
	UnreadCount int `json:"unread_count"`
}

type preferencesRequest struct {
	Muted []string `json:"muted"`
}

type preferencesResponse struct {
	Available      []string `json:"available"`
	Muted          []string `json:"muted"`
	PushEnabled    bool     `json:"push_enabled"`
	VAPIDPublicKey string   `json:"vapid_public_key"`
}

func toPreferences(p Preferences) preferencesResponse {
	return preferencesResponse{Available: p.Available, Muted: p.Muted, PushEnabled: p.PushEnabled, VAPIDPublicKey: p.PublicKey}
}

type subscriptionRequest struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

func (r subscriptionRequest) subscription() push.Subscription {
	return push.Subscription{Endpoint: r.Endpoint, P256dh: r.Keys.P256dh, Auth: r.Keys.Auth}
}

type subscriptionResponse struct {
	ID        uuid.UUID `json:"id"`
	UserAgent string    `json:"user_agent"`
	CreatedAt time.Time `json:"created_at"`
}
