package announcement

import (
	"net/http"

	"github.com/google/uuid"

	"pjj/internal/platform/clock"
	"pjj/internal/platform/httpx"
)

type Handler struct {
	service *Service
	clock   clock.Clock
}

func NewHandler(service *Service, clk clock.Clock) *Handler {
	return &Handler{service: service, clock: clk}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.PageParams(r)
	if err != nil {
		return err
	}
	pinned, err := httpx.QueryOptionalBool(r, "pinned")
	if err != nil {
		return err
	}
	filter := Filter{Pinned: pinned}
	if scope := httpx.QueryString(r, "scope"); scope != nil {
		filter.Scope = *scope
	}
	actor := httpx.Actor(r)
	items, err := h.service.List(r.Context(), actor, filter, page)
	if err != nil {
		return err
	}
	now := h.clock.Now()
	out := make([]announcementResponse, len(items))
	for i, item := range items {
		out[i] = toResponse(item, now, item.ManageableBy(actor))
	}
	return httpx.Paginate(w, out, page, func(item announcementResponse) uuid.UUID { return item.ID })
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	var req announcementRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	item, err := h.service.Create(r.Context(), httpx.Actor(r), req.input())
	if err != nil {
		return err
	}
	return httpx.Created(w, toResponse(item, h.clock.Now(), true))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	actor := httpx.Actor(r)
	item, err := h.service.Get(r.Context(), actor, id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toResponse(item, h.clock.Now(), item.ManageableBy(actor)))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req announcementRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	item, err := h.service.Update(r.Context(), httpx.Actor(r), id, req.input())
	if err != nil {
		return err
	}
	return httpx.OK(w, toResponse(item, h.clock.Now(), true))
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	if err := h.service.Delete(r.Context(), httpx.Actor(r), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}
