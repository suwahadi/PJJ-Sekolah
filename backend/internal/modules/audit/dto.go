package audit

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type logResponse struct {
	ID        uuid.UUID       `json:"id"`
	CreatedAt time.Time       `json:"created_at"`
	ActorID   *uuid.UUID      `json:"actor_id"`
	ActorName *string         `json:"actor_name"`
	ActorRole string          `json:"actor_role"`
	Action    string          `json:"action"`
	Entity    string          `json:"entity"`
	EntityID  string          `json:"entity_id"`
	Before    json.RawMessage `json:"before"`
	After     json.RawMessage `json:"after"`
	Reason    *string         `json:"reason"`
	IP        string          `json:"ip"`
	UserAgent string          `json:"user_agent"`
}

func toResponse(log Log) logResponse {
	return logResponse(log)
}
