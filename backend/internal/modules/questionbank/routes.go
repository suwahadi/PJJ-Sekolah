package questionbank

import (
	"pjj/internal/platform/access"
	"pjj/internal/platform/httpx"
)

func (h *Handler) Routes(r *httpx.Router) {
	staff := httpx.Roles(access.RoleAdmin, access.RoleTeacher)
	r.Handle("GET /subjects/{id}/questions", h.list, staff)
	r.Handle("POST /subjects/{id}/questions", h.create, staff)
	r.Handle("POST /subjects/{id}/questions/import", h.importText, staff)
	r.Handle("POST /subjects/{id}/questions/import-file", h.importFile, staff, httpx.Multipart())
	r.Handle("GET /subjects/{id}/questions/template", h.template, staff)
	r.Handle("GET /subjects/{id}/questions/export", h.export, staff)
	r.Handle("GET /subjects/{id}/question-tags", h.tags, staff)
	r.Handle("GET /questions/{id}", h.get, staff)
	r.Handle("PUT /questions/{id}", h.update, staff)
	r.Handle("DELETE /questions/{id}", h.remove, staff)
}
