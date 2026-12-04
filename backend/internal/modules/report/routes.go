package report

import (
	"pjj/internal/platform/access"
	"pjj/internal/platform/httpx"
)

func (h *Handler) Routes(r *httpx.Router) {
	staff := httpx.Roles(access.RoleAdmin, access.RoleTeacher)
	r.Handle("GET /reports/dashboard", h.dashboard, httpx.Roles(access.RoleAdmin))
	r.Handle("GET /reports/attendance-monthly", h.attendance, staff)
	r.Handle("GET /reports/activity", h.activity, staff)
	r.Handle("GET /reports/at-risk", h.atRisk, staff)
	r.Handle("GET /reports/login-cards", h.loginCards, staff)
}
