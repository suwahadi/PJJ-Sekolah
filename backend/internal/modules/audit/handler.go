package audit

import (
	"net/http"

	"github.com/google/uuid"

	"pjj/internal/platform/httpx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.PageParams(r)
	if err != nil {
		return err
	}
	actorID, err := httpx.QueryID(r, "actor_id")
	if err != nil {
		return err
	}
	from, err := httpx.QueryTime(r, "from")
	if err != nil {
		return err
	}
	to, err := httpx.QueryTime(r, "to")
	if err != nil {
		return err
	}
	filter := Filter{
		ActorID:  actorID,
		Entity:   httpx.QueryString(r, "entity"),
		EntityID: httpx.QueryString(r, "entity_id"),
		Action:   httpx.QueryString(r, "action"),
		From:     from,
		To:       to,
	}
	logs, err := h.service.List(r.Context(), filter, page)
	if err != nil {
		return err
	}
	out := make([]logResponse, len(logs))
	for i, log := range logs {
		out[i] = toResponse(log)
	}
	return httpx.Paginate(w, out, page, func(item logResponse) uuid.UUID { return item.ID })
}
