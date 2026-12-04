package httpx

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

var (
	errInvalidJSON        = fault.New(fault.Invalid, "request.invalid_json")
	errBodyTooLarge       = fault.New(fault.Invalid, "request.body_too_large")
	errInvalidID          = fault.New(fault.NotFound, "common.not_found")
	errMissingIdempotency = fault.New(fault.Invalid, "request.idempotency_key_required")
	errInvalidQuery       = fault.New(fault.Invalid, "request.invalid_query")
)

func Decode(r *http.Request, out any) error {
	return DecodeLimited(r, out, config.MaxJSONBodyBytes)
}

func DecodeLimited(r *http.Request, out any, limit int64) error {
	body := http.MaxBytesReader(nil, r.Body, limit)
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return errBodyTooLarge
		}
		if errors.Is(err, io.EOF) {
			return errInvalidJSON
		}
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) && typeErr.Field != "" {
			return fault.New(fault.Invalid, fault.CodeValidation).WithField(typeErr.Field, fault.CodeInvalidValue)
		}
		return errInvalidJSON
	}
	if decoder.More() {
		return errInvalidJSON
	}
	return nil
}

func PathID(r *http.Request, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue(name))
	if err != nil {
		return uuid.Nil, errInvalidID
	}
	return id, nil
}

func QueryID(r *http.Request, name string) (*uuid.UUID, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, errInvalidQuery
	}
	return &id, nil
}

func QueryString(r *http.Request, name string) *string {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return nil
	}
	return &raw
}

func QueryTime(r *http.Request, name string) (*time.Time, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, errInvalidQuery
	}
	utc := parsed.UTC()
	return &utc, nil
}

func QueryDate(r *http.Request, name string) (*time.Time, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.DateOnly, raw)
	if err != nil {
		return nil, errInvalidQuery
	}
	return &parsed, nil
}

func QueryInt(r *http.Request, name string) (*int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return nil, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return nil, errInvalidQuery
	}
	return &value, nil
}

func QueryBool(r *http.Request, name string) bool {
	value, _ := strconv.ParseBool(r.URL.Query().Get(name))
	return value
}

func QueryOptionalBool(r *http.Request, name string) (*bool, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return nil, nil
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, errInvalidQuery
	}
	return &value, nil
}

func PageParams(r *http.Request) (database.Page, error) {
	page := database.Page{Limit: config.DefaultPageLimit}
	if raw := r.URL.Query().Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 {
			return page, errInvalidQuery
		}
		page.Limit = min(limit, config.MaxPageLimit)
	}
	if raw := r.URL.Query().Get("cursor"); raw != "" {
		decoded, err := base64.RawURLEncoding.DecodeString(raw)
		if err != nil {
			return page, fault.ErrInvalidCursor
		}
		id, err := uuid.FromBytes(decoded)
		if err != nil {
			return page, fault.ErrInvalidCursor
		}
		page.After = &id
	}
	return page, nil
}

func EncodeCursor(id uuid.UUID) string {
	return base64.RawURLEncoding.EncodeToString(id[:])
}

func Paginate[T any](w http.ResponseWriter, items []T, page database.Page, idOf func(T) uuid.UUID) error {
	meta := PageMeta{Limit: page.Limit}
	if len(items) > page.Limit {
		items = items[:page.Limit]
		cursor := EncodeCursor(idOf(items[len(items)-1]))
		meta.NextCursor = &cursor
	}
	return WithMeta(w, items, meta)
}

func IdempotencyKey(r *http.Request) (string, error) {
	key := strings.TrimSpace(r.Header.Get(config.IdempotencyHeaderName))
	if key == "" || len(key) > config.MaxIdempotencyKeyLen {
		return "", errMissingIdempotency
	}
	return key, nil
}

func ClientIP(r *http.Request) string {
	if real := strings.TrimSpace(r.Header.Get("X-Real-IP")); real != "" {
		return real
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func ParseDate(raw string) (time.Time, bool) {
	parsed, err := time.Parse(time.DateOnly, strings.TrimSpace(raw))
	return parsed, err == nil
}

func FormatDate(value time.Time) string {
	return value.Format(time.DateOnly)
}
