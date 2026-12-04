package material

import (
	"net/http"

	"pjj/internal/platform/access"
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

func isManager(actor access.Actor) bool {
	return actor.Role != access.RoleStudent
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	actor := httpx.Actor(r)
	meetings, err := h.service.List(r.Context(), actor, id)
	if err != nil {
		return err
	}
	now := h.clock.Now()
	out := make([]meetingResponse, len(meetings))
	for i, meeting := range meetings {
		out[i] = toMeeting(meeting, now, isManager(actor), false)
	}
	return httpx.OK(w, out)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req meetingRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	meeting, err := h.service.Create(r.Context(), httpx.Actor(r), id, req.input())
	if err != nil {
		return err
	}
	return httpx.Created(w, toMeeting(meeting, h.clock.Now(), true, true))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	actor := httpx.Actor(r)
	meeting, err := h.service.Get(r.Context(), actor, id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toMeeting(meeting, h.clock.Now(), isManager(actor), true))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req meetingRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	meeting, err := h.service.Update(r.Context(), httpx.Actor(r), id, req.input())
	if err != nil {
		return err
	}
	return httpx.OK(w, toMeeting(meeting, h.clock.Now(), true, true))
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

func (h *Handler) views(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	views, err := h.service.Views(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	out := make([]viewResponse, len(views))
	for i, view := range views {
		out[i] = viewResponse(view)
	}
	return httpx.OK(w, out)
}
