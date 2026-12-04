package quiz

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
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
	out := make([]quizResponse, len(items))
	for i, item := range items {
		out[i] = toQuiz(item, now, isManager(actor))
	}
	return httpx.OK(w, out)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req quizRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	created, err := h.service.Create(r.Context(), httpx.Actor(r), id, req.input())
	if err != nil {
		return err
	}
	return httpx.Created(w, toQuiz(created, h.clock.Now(), true))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	actor := httpx.Actor(r)
	found, err := h.service.Get(r.Context(), actor, id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toQuiz(found, h.clock.Now(), isManager(actor)))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req quizRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	updated, err := h.service.Update(r.Context(), httpx.Actor(r), id, req.input())
	if err != nil {
		return err
	}
	return httpx.OK(w, toQuiz(updated, h.clock.Now(), true))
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

func (h *Handler) view(r *http.Request, attemptID uuid.UUID) (attemptViewResponse, error) {
	v, err := h.service.View(r.Context(), httpx.Actor(r), attemptID)
	if err != nil {
		return attemptViewResponse{}, err
	}
	return toView(v, h.clock.Now()), nil
}

func (h *Handler) start(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	attempt, err := h.service.Start(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	out, err := h.view(r, attempt.ID)
	if err != nil {
		return err
	}
	return httpx.Created(w, out)
}

func (h *Handler) attempt(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	out, err := h.view(r, id)
	if err != nil {
		return err
	}
	return httpx.OK(w, out)
}

func (h *Handler) answer(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	itemID, err := httpx.PathID(r, "item_id")
	if err != nil {
		return err
	}
	key, err := httpx.IdempotencyKey(r)
	if err != nil {
		return err
	}
	var req answerRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	in := AnswerInput{OptionID: req.OptionID, EssayText: req.EssayText, Revision: req.Revision, IdempotencyKey: key}
	saved, item, err := h.service.Answer(r.Context(), httpx.Actor(r), id, itemID, in)
	if err != nil {
		return err
	}
	return httpx.OK(w, toAnswer(saved, item))
}

func (h *Handler) event(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req eventRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	result, err := h.service.Event(r.Context(), httpx.Actor(r), id, EventInput(req))
	if err != nil {
		return err
	}
	return httpx.OK(w, eventResultResponse{
		Counted: result.Counted, Status: result.Attempt.Status, Strikes: result.Attempt.Strikes,
		ViolationLimit: result.Limit, ViolationCount: result.Attempt.ViolationCount,
	})
}

func (h *Handler) submit(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	if _, err := httpx.IdempotencyKey(r); err != nil {
		return err
	}
	if _, err := h.service.Submit(r.Context(), httpx.Actor(r), id); err != nil {
		return err
	}
	out, err := h.view(r, id)
	if err != nil {
		return err
	}
	return httpx.OK(w, out)
}

func (h *Handler) attempts(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	items, err := h.service.Attempts(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toAttempts(items))
}

func (h *Handler) monitor(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	actor := httpx.Actor(r)
	if _, err := h.service.Attempts(r.Context(), actor, id); err != nil {
		return err
	}
	stream, err := httpx.OpenStream(w, h.clock)
	if err != nil {
		return err
	}
	ticker := time.NewTicker(config.MonitorInterval)
	defer ticker.Stop()
	for {
		items, err := h.service.Attempts(r.Context(), actor, id)
		if err != nil {
			return nil
		}
		if err := stream.Send("attempts", toAttempts(items)); err != nil {
			return nil
		}
		select {
		case <-r.Context().Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (h *Handler) analysis(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	stats, err := h.service.Analysis(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toStats(stats))
}

func (h *Handler) essays(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	items, err := h.service.Essays(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toEssays(items))
}

func (h *Handler) grade(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req scoreRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	attempt, err := h.service.GradeEssay(r.Context(), httpx.Actor(r), id, req.Score)
	if err != nil {
		return err
	}
	return httpx.OK(w, toAttempt(attempt, true))
}

func (h *Handler) events(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	items, err := h.service.Events(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toEvents(items))
}

func (h *Handler) timeline(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	attempt, entries, err := h.service.Timeline(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toTimeline(attempt, entries))
}

func (h *Handler) control(action func(r *http.Request, id uuid.UUID, req reasonRequest) (Attempt, error)) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		id, err := httpx.PathID(r, "id")
		if err != nil {
			return err
		}
		var req reasonRequest
		if err := httpx.Decode(r, &req); err != nil {
			return err
		}
		attempt, err := action(r, id, req)
		if err != nil {
			return err
		}
		return httpx.OK(w, toAttempt(attempt, true))
	}
}

func (h *Handler) unlock(r *http.Request, id uuid.UUID, req reasonRequest) (Attempt, error) {
	return h.service.Unlock(r.Context(), httpx.Actor(r), id, req.Reason, req.Minutes)
}

func (h *Handler) extend(r *http.Request, id uuid.UUID, req reasonRequest) (Attempt, error) {
	return h.service.Extend(r.Context(), httpx.Actor(r), id, req.Reason, req.Minutes)
}

func (h *Handler) reset(r *http.Request, id uuid.UUID, req reasonRequest) (Attempt, error) {
	return h.service.Reset(r.Context(), httpx.Actor(r), id, req.Reason)
}
