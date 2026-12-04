package quiz

import (
	"pjj/internal/platform/access"
	"pjj/internal/platform/httpx"
)

func (h *Handler) Routes(r *httpx.Router) {
	staff := httpx.Roles(access.RoleAdmin, access.RoleTeacher)
	student := httpx.Roles(access.RoleStudent)
	r.Handle("GET /classrooms/{id}/quizzes", h.list)
	r.Handle("POST /classrooms/{id}/quizzes", h.create, staff)
	r.Handle("GET /quizzes/{id}", h.get)
	r.Handle("PUT /quizzes/{id}", h.update, staff)
	r.Handle("DELETE /quizzes/{id}", h.remove, staff)
	r.Handle("POST /quizzes/{id}/attempts", h.start, student)
	r.Handle("GET /quizzes/{id}/attempts", h.attempts, staff)
	r.Handle("GET /quizzes/{id}/monitor", h.monitor, staff)
	r.Handle("GET /quizzes/{id}/analysis", h.analysis, staff)
	r.Handle("GET /quizzes/{id}/essays", h.essays, staff)
	r.Handle("PUT /attempt-answers/{id}/score", h.grade, staff)
	r.Handle("GET /attempts/{id}", h.attempt)
	r.Handle("PUT /attempts/{id}/answers/{item_id}", h.answer, student)
	r.Handle("POST /attempts/{id}/events", h.event, student)
	r.Handle("POST /attempts/{id}/submit", h.submit, student)
	r.Handle("GET /attempts/{id}/events", h.events, staff)
	r.Handle("GET /attempts/{id}/timeline", h.timeline, staff)
	r.Handle("POST /attempts/{id}/unlock", h.control(h.unlock), staff)
	r.Handle("POST /attempts/{id}/extend", h.control(h.extend), staff)
	r.Handle("POST /attempts/{id}/reset", h.control(h.reset), staff)
}
