package auth

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/access"
	"pjj/internal/platform/config"
	"pjj/internal/platform/httpx"
)

type HomeroomLookup interface {
	HomeroomClassID(ctx context.Context, teacherID uuid.UUID) (*uuid.UUID, error)
}

type Handler struct {
	service  *Service
	homeroom HomeroomLookup
}

func NewHandler(service *Service, homeroom HomeroomLookup) *Handler {
	return &Handler{service: service, homeroom: homeroom}
}

func (h *Handler) homeroomFor(ctx context.Context, user User) (*uuid.UUID, error) {
	if h.homeroom == nil || user.Role != access.RoleTeacher {
		return nil, nil
	}
	return h.homeroom.HomeroomClassID(ctx, user.ID)
}

func setSessionCookies(w http.ResponseWriter, issued Issued) {
	http.SetCookie(w, &http.Cookie{
		Name: config.SessionCookieName, Value: issued.Token, Path: "/", Expires: issued.ExpiresAt,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name: config.CSRFCookieName, Value: issued.CSRFToken, Path: "/", Expires: issued.ExpiresAt,
		Secure: true, SameSite: http.SameSiteStrictMode,
	})
}

func clearSessionCookies(w http.ResponseWriter) {
	for _, name := range []string{config.SessionCookieName, config.CSRFCookieName} {
		http.SetCookie(w, &http.Cookie{
			Name: name, Value: "", Path: "/", Expires: time.Unix(0, 0), MaxAge: -1,
			HttpOnly: name == config.SessionCookieName, Secure: true, SameSite: http.SameSiteStrictMode,
		})
	}
}

func (h *Handler) respondIssued(w http.ResponseWriter, r *http.Request, issued Issued) error {
	homeroom, err := h.homeroomFor(r.Context(), issued.User)
	if err != nil {
		return err
	}
	setSessionCookies(w, issued)
	expires := issued.ExpiresAt
	return httpx.OK(w, meResponse{User: toUser(issued.User, homeroom), CSRFToken: issued.CSRFToken, ExpiresAt: &expires})
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) error {
	var req loginRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	issued, err := h.service.Login(r.Context(), LoginInput{
		Identifier: req.Identifier, Password: req.Password, IP: httpx.ClientIP(r), UserAgent: r.UserAgent(),
	})
	if err != nil {
		return err
	}
	return h.respondIssued(w, r, issued)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) error {
	if err := h.service.Logout(r.Context(), httpx.Actor(r)); err != nil {
		return err
	}
	clearSessionCookies(w)
	return httpx.NoContent(w)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) error {
	actor := httpx.Actor(r)
	user, err := h.service.Me(r.Context(), actor)
	if err != nil {
		return err
	}
	csrf, err := h.service.CSRFToken(r.Context(), actor)
	if err != nil {
		return err
	}
	homeroom, err := h.homeroomFor(r.Context(), user)
	if err != nil {
		return err
	}
	return httpx.OK(w, meResponse{User: toUser(user, homeroom), CSRFToken: csrf})
}

func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) error {
	var req changePasswordRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	issued, err := h.service.ChangePassword(r.Context(), httpx.Actor(r), req.CurrentPassword, req.NewPassword)
	if err != nil {
		return err
	}
	return h.respondIssued(w, r, issued)
}

func (h *Handler) sessions(w http.ResponseWriter, r *http.Request) error {
	sessions, err := h.service.Sessions(r.Context(), httpx.Actor(r))
	if err != nil {
		return err
	}
	out := make([]sessionResponse, len(sessions))
	for i, session := range sessions {
		out[i] = toSession(session)
	}
	return httpx.OK(w, out)
}

func (h *Handler) endSession(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	if err := h.service.EndSession(r.Context(), httpx.Actor(r), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) requestReset(w http.ResponseWriter, r *http.Request) error {
	var req resetRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	if err := h.service.RequestReset(r.Context(), req.Identifier, httpx.ClientIP(r)); err != nil {
		return err
	}
	return httpx.Accepted(w, map[string]bool{"accepted": true})
}

func (h *Handler) confirmReset(w http.ResponseWriter, r *http.Request) error {
	var req resetConfirmRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	if err := h.service.ConfirmReset(r.Context(), req.Token, req.Password, httpx.ClientIP(r), r.UserAgent()); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) forceLogout(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	if err := h.service.ForceLogout(r.Context(), httpx.Actor(r), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}
