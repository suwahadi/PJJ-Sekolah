package schedule

import (
	"pjj/internal/platform/access"
	"pjj/internal/platform/httpx"
)

func (h *Handler) Routes(r *httpx.Router) {
	staff := httpx.Roles(access.RoleAdmin, access.RoleTeacher)
	r.Handle("GET /classrooms/{id}/schedules", h.list)
	r.Handle("POST /classrooms/{id}/schedules", h.create, staff)
	r.Handle("PUT /schedules/{id}", h.update, staff)
	r.Handle("DELETE /schedules/{id}", h.remove, staff)
	r.Handle("GET /schedules/today", h.today)
}
