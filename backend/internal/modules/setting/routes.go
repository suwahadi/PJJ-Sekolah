package setting

import (
	"pjj/internal/platform/access"
	"pjj/internal/platform/httpx"
)

func (h *Handler) Routes(r *httpx.Router) {
	r.Handle("GET /settings/public", h.public, httpx.Public())
	r.Handle("GET /admin/settings", h.list, httpx.Roles(access.RoleAdmin))
	r.Handle("PATCH /admin/settings/{group}", h.update, httpx.Roles(access.RoleAdmin))
}
