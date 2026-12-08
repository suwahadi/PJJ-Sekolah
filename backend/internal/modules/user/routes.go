package user

import (
	"pjj/internal/platform/access"
	"pjj/internal/platform/httpx"
)

func (h *Handler) Routes(r *httpx.Router) {
	admin := httpx.Roles(access.RoleAdmin)
	for _, resource := range []struct {
		path string
		role access.Role
	}{{"/admin/teachers", access.RoleTeacher}, {"/admin/students", access.RoleStudent}} {
		r.Handle("GET "+resource.path, h.list(resource.role), admin)
		r.Handle("POST "+resource.path, h.create(resource.role), admin)
		r.Handle("GET "+resource.path+"/{id}", h.get(resource.role), admin)
		r.Handle("PUT "+resource.path+"/{id}", h.update(resource.role), admin)
		r.Handle("PUT "+resource.path+"/{id}/status", h.setStatus(resource.role), admin)
	}
	r.Handle("PUT /admin/students/{id}/class", h.moveStudent, admin)
	r.Handle("POST /admin/users/{id}/reset-password", h.resetPassword, admin)
	r.Handle("POST /admin/imports/{entity}", h.previewImport, admin, httpx.Multipart())
	r.Handle("GET /admin/imports/{id}", h.getImport, admin)
	r.Handle("POST /admin/imports/{id}/commit", h.commitImport, admin)
	r.Handle("GET /admin/import-templates/{entity}", h.importTemplate, admin)
	r.Handle("GET /admin/exports/{entity}", h.exportAccounts, admin)
	teacher := httpx.Roles(access.RoleTeacher)
	r.Handle("GET /homeroom/students", h.homeroomStudents, teacher)
	r.Handle("POST /homeroom/students/{id}/reset-password", h.homeroomResetPassword, teacher)
}
