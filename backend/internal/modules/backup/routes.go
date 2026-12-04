package backup

import (
	"pjj/internal/platform/access"
	"pjj/internal/platform/httpx"
)

func (h *Handler) Routes(r *httpx.Router) {
	admin := httpx.Roles(access.RoleAdmin)
	r.Handle("GET /admin/backups", h.list, admin)
	r.Handle("POST /admin/backups", h.create, admin)
	r.Handle("GET /admin/backups/{id}", h.get, admin)
	r.Handle("GET /admin/backups/{id}/download", h.download, admin)
	r.Handle("POST /admin/backups/{id}/restore", h.restore, admin)
	r.Handle("GET /admin/system/status", h.status, admin)
}
