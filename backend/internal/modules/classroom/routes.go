package classroom

import (
	"pjj/internal/platform/access"
	"pjj/internal/platform/httpx"
)

func (h *Handler) Routes(r *httpx.Router) {
	admin := httpx.Roles(access.RoleAdmin)
	r.Handle("GET /admin/teaching-assignments", h.list, admin)
	r.Handle("POST /admin/teaching-assignments", h.create, admin)
	r.Handle("PUT /admin/teaching-assignments/{id}", h.changeTeacher, admin)
	r.Handle("DELETE /admin/teaching-assignments/{id}", h.remove, admin)
	r.Handle("POST /admin/semesters/{id}/copy-assignments", h.copyAssignments, admin)
	r.Handle("GET /classrooms", h.mine)
	r.Handle("GET /classrooms/{id}", h.detail)
	r.Handle("GET /classrooms/{id}/members", h.members)
}
