package auth

import (
	"pjj/internal/platform/access"
	"pjj/internal/platform/httpx"
)

func (h *Handler) Routes(r *httpx.Router) {
	r.Handle("POST /auth/login", h.login, httpx.Public())
	r.Handle("POST /auth/password-reset", h.requestReset, httpx.Public())
	r.Handle("POST /auth/password-reset/confirm", h.confirmReset, httpx.Public())
	r.Handle("POST /auth/logout", h.logout, httpx.AllowPendingPassword())
	r.Handle("GET /auth/me", h.me, httpx.AllowPendingPassword())
	r.Handle("PUT /auth/password", h.changePassword, httpx.AllowPendingPassword())
	r.Handle("GET /auth/sessions", h.sessions)
	r.Handle("DELETE /auth/sessions/{id}", h.endSession)
	r.Handle("POST /admin/users/{id}/logout", h.forceLogout, httpx.Roles(access.RoleAdmin))
}
