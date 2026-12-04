package assignment

import (
	"pjj/internal/platform/access"
	"pjj/internal/platform/httpx"
)

func (h *Handler) Routes(r *httpx.Router) {
	staff := httpx.Roles(access.RoleAdmin, access.RoleTeacher)
	r.Handle("GET /classrooms/{id}/assignments", h.list)
	r.Handle("POST /classrooms/{id}/assignments", h.create, staff)
	r.Handle("GET /assignments/{id}", h.get)
	r.Handle("PUT /assignments/{id}", h.update, staff)
	r.Handle("DELETE /assignments/{id}", h.remove, staff)
	r.Handle("POST /assignments/{id}/submissions", h.submit, httpx.Roles(access.RoleStudent))
	r.Handle("GET /assignments/{id}/submissions", h.roster, staff)
	r.Handle("GET /assignments/{id}/history", h.history)
	r.Handle("GET /assignments/{id}/duplicates", h.duplicates, staff)
	r.Handle("GET /submissions/{id}", h.submission)
	r.Handle("PUT /submissions/{id}/grade", h.grade, staff)
}
