package httpx

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"pjj/internal/platform/access"
	"pjj/internal/platform/config"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/testkit"
)

type fakeAuth struct {
	actor access.Actor
}

func (f fakeAuth) Authenticate(_ context.Context, token, _, _ string) (access.Actor, string, error) {
	if token != "good" {
		return access.Actor{}, "", fault.ErrUnauthorized
	}
	return f.actor, "csrf-token", nil
}

func newTestRouter(actor access.Actor) http.Handler {
	router := NewRouter(fakeAuth{actor: actor}, testkit.Logger())
	ok := func(w http.ResponseWriter, _ *http.Request) error { return OK(w, map[string]bool{"ok": true}) }
	router.Handle("GET /public", ok, Public())
	router.Handle("POST /items", ok)
	router.Handle("GET /admin", ok, Roles(access.RoleAdmin))
	router.Handle("GET /me", ok, AllowPendingPassword())
	return router.Mux()
}

func do(t *testing.T, handler http.Handler, method, path string, headers map[string]string, body string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(method, config.APIPrefix+path, strings.NewReader(body))
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var payload struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &payload)
	return rec.Code, payload.Error.Code
}

func TestRouterSecurityRules(t *testing.T) {
	student := access.Actor{UserID: uuid.New(), Role: access.RoleStudent}
	handler := newTestRouter(student)
	session := map[string]string{"Cookie": config.SessionCookieName + "=good"}
	mutating := map[string]string{"Cookie": config.SessionCookieName + "=good", "Content-Type": "application/json", config.CSRFHeaderName: "csrf-token"}

	cases := []struct {
		name    string
		method  string
		path    string
		headers map[string]string
		body    string
		status  int
		code    string
	}{
		{"public route", http.MethodGet, "/public", nil, "", http.StatusOK, ""},
		{"no cookie", http.MethodGet, "/me", nil, "", http.StatusUnauthorized, "auth.unauthenticated"},
		{"role denied", http.MethodGet, "/admin", session, "", http.StatusForbidden, "common.forbidden"},
		{"missing csrf", http.MethodPost, "/items", map[string]string{"Cookie": session["Cookie"], "Content-Type": "application/json"}, "{}", http.StatusForbidden, "auth.csrf_invalid"},
		{"wrong content type", http.MethodPost, "/items", map[string]string{"Cookie": session["Cookie"], "Content-Type": "text/plain", config.CSRFHeaderName: "csrf-token"}, "{}", http.StatusUnprocessableEntity, "request.unsupported_content_type"},
		{"valid mutation", http.MethodPost, "/items", mutating, "{}", http.StatusOK, ""},
	}
	for _, tc := range cases {
		status, code := do(t, handler, tc.method, tc.path, tc.headers, tc.body)
		if status != tc.status || code != tc.code {
			t.Errorf("%s: got %d %q, want %d %q", tc.name, status, code, tc.status, tc.code)
		}
	}
}

func TestPendingPasswordChangeRestrictsRoutes(t *testing.T) {
	actor := access.Actor{UserID: uuid.New(), Role: access.RoleStudent, MustChangePassword: true}
	handler := newTestRouter(actor)
	session := map[string]string{"Cookie": config.SessionCookieName + "=good"}
	if status, _ := do(t, handler, http.MethodGet, "/me", session, ""); status != http.StatusOK {
		t.Fatalf("me should be reachable, got %d", status)
	}
	if status, code := do(t, handler, http.MethodPost, "/items", map[string]string{
		"Cookie": session["Cookie"], "Content-Type": "application/json", config.CSRFHeaderName: "csrf-token",
	}, "{}"); status != http.StatusForbidden || code != "auth.password_change_required" {
		t.Fatalf("got %d %q", status, code)
	}
}
