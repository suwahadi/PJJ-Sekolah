package attendance

import (
	"pjj/internal/platform/access"
	"pjj/internal/platform/httpx"
)

func (h *Handler) Routes(r *httpx.Router) {
	staff := httpx.Roles(access.RoleAdmin, access.RoleTeacher)
	r.Handle("POST /meetings/{id}/attendance-sessions", h.open, staff)
	r.Handle("GET /meetings/{id}/attendance-session", h.forMeeting)
	r.Handle("GET /attendance-sessions/{id}", h.get)
	r.Handle("POST /attendance-sessions/{id}/check-in", h.checkIn, httpx.Roles(access.RoleStudent))
	r.Handle("POST /attendance-sessions/{id}/close", h.close, staff)
	r.Handle("PUT /attendance-sessions/{id}/students/{student_id}", h.setStudent, staff)
	r.Handle("PATCH /attendance-records/{id}", h.updateRecord, staff)
}
