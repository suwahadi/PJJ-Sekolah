package assignment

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
	items, err := h.service.List(r.Context(), actor, id)
	if err != nil {
		return err
	}
	now := h.clock.Now()
	out := make([]assignmentResponse, len(items))
	for i, item := range items {
		out[i] = toAssignment(item, now, isManager(actor), false)
	}
	return httpx.OK(w, out)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req assignmentRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	actor := httpx.Actor(r)
	created, err := h.service.Create(r.Context(), actor, id, req.input())
	if err != nil {
		return err
	}
	return httpx.Created(w, toAssignment(created, h.clock.Now(), true, true))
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
	return httpx.OK(w, toAssignment(item, h.clock.Now(), isManager(actor), true))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req assignmentRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	updated, err := h.service.Update(r.Context(), httpx.Actor(r), id, req.input())
	if err != nil {
		return err
	}
	return httpx.OK(w, toAssignment(updated, h.clock.Now(), true, true))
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

func (h *Handler) submit(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	key, err := httpx.IdempotencyKey(r)
	if err != nil {
		return err
	}
	var req submitRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	created, err := h.service.Submit(r.Context(), httpx.Actor(r), id, SubmitInput{IdempotencyKey: key, Text: req.Text, FileIDs: req.FileIDs})
	if err != nil {
		return err
	}
	return httpx.Created(w, toSubmission(created))
}

func (h *Handler) history(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	studentID, err := httpx.QueryID(r, "student_id")
	if err != nil {
		return err
	}
	items, err := h.service.History(r.Context(), httpx.Actor(r), id, studentID)
	if err != nil {
		return err
	}
	out := make([]submissionResponse, len(items))
	for i, item := range items {
		out[i] = toSubmission(item)
	}
	return httpx.OK(w, out)
}

func (h *Handler) roster(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	entries, err := h.service.Roster(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toRoster(entries))
}

func (h *Handler) duplicates(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	items, err := h.service.Duplicates(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toDuplicates(items))
}

func (h *Handler) submission(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	item, err := h.service.Submission(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toSubmission(item))
}

func (h *Handler) grade(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req gradeRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	result, err := h.service.Grade(r.Context(), httpx.Actor(r), id, GradeInput(req))
	if err != nil {
		return err
	}
	return httpx.OK(w, gradeResponse{Submission: toSubmission(result.Submission), NextSubmissionID: result.NextSubmissionID})
}
