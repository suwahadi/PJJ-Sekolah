package attendance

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

func (h *Handler) open(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req openRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	session, err := h.service.Open(r.Context(), httpx.Actor(r), id, OpenInput(req))
	if err != nil {
		return err
	}
	return httpx.Created(w, toSession(session))
}

func (h *Handler) forMeeting(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	view, err := h.service.ForMeeting(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toView(view))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	view, err := h.service.Get(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toView(view))
}

func (h *Handler) checkIn(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	record, err := h.service.CheckIn(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toRecord(record))
}

func (h *Handler) close(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	session, err := h.service.Close(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toSession(session))
}

func (h *Handler) updateRecord(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req changeRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	record, err := h.service.UpdateRecord(r.Context(), httpx.Actor(r), id, Change(req))
	if err != nil {
		return err
	}
	return httpx.OK(w, toRecord(record))
}

func (h *Handler) setStudent(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	studentID, err := httpx.PathID(r, "student_id")
	if err != nil {
		return err
	}
	var req changeRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	record, err := h.service.SetStudent(r.Context(), httpx.Actor(r), id, studentID, Change(req))
	if err != nil {
		return err
	}
	return httpx.OK(w, toRecord(record))
}
