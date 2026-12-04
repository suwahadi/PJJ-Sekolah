package schedule

import (
	"net/http"

	"pjj/internal/platform/httpx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	items, err := h.service.List(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	out := make([]scheduleResponse, len(items))
	for i, item := range items {
		out[i] = toSchedule(item)
	}
	return httpx.OK(w, out)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req scheduleRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	created, err := h.service.Create(r.Context(), httpx.Actor(r), id, req.input())
	if err != nil {
		return err
	}
	return httpx.Created(w, toSchedule(created))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req scheduleRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	updated, err := h.service.Update(r.Context(), httpx.Actor(r), id, req.input())
	if err != nil {
		return err
	}
	return httpx.OK(w, toSchedule(updated))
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

func (h *Handler) today(w http.ResponseWriter, r *http.Request) error {
	items, err := h.service.Today(r.Context(), httpx.Actor(r))
	if err != nil {
		return err
	}
	out := make([]todayResponse, len(items))
	for i, item := range items {
		out[i] = toToday(item)
	}
	return httpx.OK(w, out)
}
