package announcement

import (
	"pjj/internal/platform/access"
	"pjj/internal/platform/httpx"
)

func (h *Handler) Routes(r *httpx.Router) {
	staff := httpx.Roles(access.RoleAdmin, access.RoleTeacher)
	r.Handle("GET /announcements", h.list)
	r.Handle("POST /announcements", h.create, staff)
	r.Handle("GET /announcements/{id}", h.get)
	r.Handle("PUT /announcements/{id}", h.update, staff)
	r.Handle("DELETE /announcements/{id}", h.remove, staff)
}
