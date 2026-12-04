package httpx

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"mime"
	"net/http"
	"strings"

	"pjj/internal/platform/access"
	"pjj/internal/platform/config"
	"pjj/internal/platform/fault"
)

type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

type Authenticator interface {
	Authenticate(ctx context.Context, token, ip, userAgent string) (access.Actor, string, error)
}

type Gate func(r *http.Request, actor *access.Actor) error

var (
	errCSRF                   = fault.New(fault.Forbidden, "auth.csrf_invalid")
	errPasswordChangeRequired = fault.New(fault.Forbidden, "auth.password_change_required")
	errUnsupportedContentType = fault.New(fault.Invalid, "request.unsupported_content_type")
	errRoleForbidden          = fault.New(fault.Forbidden, "common.forbidden")
)

type route struct {
	public       bool
	roles        []access.Role
	allowPending bool
	contentTypes []string
}

type Option func(*route)

func Public() Option {
	return func(r *route) { r.public = true }
}

func Roles(roles ...access.Role) Option {
	return func(r *route) { r.roles = roles }
}

func AllowPendingPassword() Option {
	return func(r *route) { r.allowPending = true }
}

func Multipart() Option {
	return func(r *route) { r.contentTypes = []string{"multipart/form-data"} }
}

type Router struct {
	mux      *http.ServeMux
	auth     Authenticator
	logger   *slog.Logger
	gates    []Gate
	patterns []string
}

func NewRouter(auth Authenticator, logger *slog.Logger) *Router {
	return &Router{mux: http.NewServeMux(), auth: auth, logger: logger}
}

func (rt *Router) AddGate(gate Gate) {
	rt.gates = append(rt.gates, gate)
}

func (rt *Router) Mux() *http.ServeMux {
	return rt.mux
}

func (rt *Router) Handle(pattern string, handler HandlerFunc, opts ...Option) {
	cfg := route{contentTypes: []string{"application/json"}}
	for _, opt := range opts {
		opt(&cfg)
	}
	method, path, found := strings.Cut(pattern, " ")
	if !found {
		panic("httpx: route pattern must include a method: " + pattern)
	}
	rt.patterns = append(rt.patterns, method+" "+path)
	rt.mux.Handle(method+" "+config.APIPrefix+path, rt.wrap(cfg, handler))
}

func (rt *Router) Patterns() []string {
	return append([]string(nil), rt.patterns...)
}

func (rt *Router) wrap(cfg route, handler HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := rt.serve(cfg, handler, w, r); err != nil {
			WriteError(w, r, rt.logger, err)
		}
	})
}

func (rt *Router) serve(cfg route, handler HandlerFunc, w http.ResponseWriter, r *http.Request) error {
	if isMutating(r.Method) && r.ContentLength != 0 && !contentTypeAllowed(r, cfg.contentTypes) {
		return errUnsupportedContentType
	}
	if cfg.public {
		if err := rt.runGates(r, nil); err != nil {
			return err
		}
		return handler(w, r)
	}
	cookie, err := r.Cookie(config.SessionCookieName)
	if err != nil || cookie.Value == "" {
		return fault.ErrUnauthorized
	}
	actor, csrfToken, err := rt.auth.Authenticate(r.Context(), cookie.Value, ClientIP(r), r.UserAgent())
	if err != nil {
		return err
	}
	if isMutating(r.Method) && !validCSRF(r, csrfToken) {
		return errCSRF
	}
	if actor.MustChangePassword && !cfg.allowPending {
		return errPasswordChangeRequired
	}
	if !actor.HasRole(cfg.roles...) {
		return errRoleForbidden
	}
	if err := rt.runGates(r, &actor); err != nil {
		return err
	}
	ctx := access.WithActor(r.Context(), actor)
	return handler(w, r.WithContext(ctx))
}

func (rt *Router) runGates(r *http.Request, actor *access.Actor) error {
	for _, gate := range rt.gates {
		if err := gate(r, actor); err != nil {
			return err
		}
	}
	return nil
}

func isMutating(method string) bool {
	return method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions
}

func contentTypeAllowed(r *http.Request, allowed []string) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		return false
	}
	for _, candidate := range allowed {
		if mediaType == candidate {
			return true
		}
	}
	return false
}

func validCSRF(r *http.Request, expected string) bool {
	provided := r.Header.Get(config.CSRFHeaderName)
	return provided != "" && subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) == 1
}

func Actor(r *http.Request) access.Actor {
	actor, ok := access.ActorFrom(r.Context())
	if !ok {
		panic("httpx: actor missing from authenticated request")
	}
	return actor
}
