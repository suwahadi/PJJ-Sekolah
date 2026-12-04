package audit

import (
	"pjj/internal/platform/access"
	"pjj/internal/platform/httpx"
)

func (h *Handler) Routes(r *httpx.Router) {
	r.Handle("GET /admin/audit-logs", h.list, httpx.Roles(access.RoleAdmin))
}
