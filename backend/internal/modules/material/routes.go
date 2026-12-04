package material

import (
	"pjj/internal/platform/access"
	"pjj/internal/platform/httpx"
)

func (h *Handler) Routes(r *httpx.Router) {
	staff := httpx.Roles(access.RoleAdmin, access.RoleTeacher)
	r.Handle("GET /classrooms/{id}/meetings", h.list)
	r.Handle("POST /classrooms/{id}/meetings", h.create, staff)
	r.Handle("GET /meetings/{id}", h.get)
	r.Handle("PUT /meetings/{id}", h.update, staff)
	r.Handle("DELETE /meetings/{id}", h.remove, staff)
	r.Handle("GET /meetings/{id}/views", h.views, staff)
}
