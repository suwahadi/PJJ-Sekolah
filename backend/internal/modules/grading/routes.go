package grading

import (
	"pjj/internal/platform/access"
	"pjj/internal/platform/httpx"
)

func (h *Handler) Routes(r *httpx.Router) {
	staff := httpx.Roles(access.RoleAdmin, access.RoleTeacher)
	admin := httpx.Roles(access.RoleAdmin)
	r.Handle("GET /classrooms/{id}/grades", h.recap)
	r.Handle("GET /classrooms/{id}/grades/export", h.exportRecap, staff)
	r.Handle("PUT /classrooms/{id}/grade-weights", h.weights, staff)
	r.Handle("GET /classes/{id}/ledger", h.ledger, staff)
	r.Handle("GET /classes/{id}/ledger/export", h.exportLedger, staff)
	r.Handle("POST /admin/semesters/{id}/grade-lock", h.lock, admin)
	r.Handle("POST /admin/semesters/{id}/grade-unlock", h.unlock, admin)
}
