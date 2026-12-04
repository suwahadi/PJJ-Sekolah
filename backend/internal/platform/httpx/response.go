package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"pjj/internal/platform/fault"
	"pjj/internal/platform/i18n"
)

type envelope struct {
	Data any `json:"data"`
	Meta any `json:"meta,omitempty"`
}

type PageMeta struct {
	NextCursor *string `json:"next_cursor"`
	Limit      int     `json:"limit"`
}

type errorBody struct {
	Error errorPayload `json:"error"`
}

type errorPayload struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func JSON(w http.ResponseWriter, status int, data any) error {
	writeJSON(w, status, envelope{Data: data})
	return nil
}

func OK(w http.ResponseWriter, data any) error {
	return JSON(w, http.StatusOK, data)
}

func Created(w http.ResponseWriter, data any) error {
	return JSON(w, http.StatusCreated, data)
}

func Accepted(w http.ResponseWriter, data any) error {
	return JSON(w, http.StatusAccepted, data)
}

func WithMeta(w http.ResponseWriter, data any, meta any) error {
	writeJSON(w, http.StatusOK, envelope{Data: data, Meta: meta})
	return nil
}

func NoContent(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func statusFor(kind fault.Kind) int {
	switch kind {
	case fault.Invalid:
		return http.StatusUnprocessableEntity
	case fault.Unauthenticated:
		return http.StatusUnauthorized
	case fault.Forbidden:
		return http.StatusForbidden
	case fault.NotFound:
		return http.StatusNotFound
	case fault.Conflict:
		return http.StatusConflict
	case fault.Locked:
		return http.StatusLocked
	case fault.TooMany:
		return http.StatusTooManyRequests
	case fault.Gone:
		return http.StatusGone
	case fault.Unavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

func WriteError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	if errors.Is(err, context.Canceled) && r.Context().Err() != nil {
		return
	}
	appErr, ok := fault.As(err)
	if !ok || appErr.Kind == fault.Internal {
		logger.ErrorContext(r.Context(), "request failed", "error", err, "request_id", RequestID(r.Context()))
		appErr = fault.ErrInternal
	}
	payload := errorPayload{Code: appErr.Code, Message: i18n.T(appErr.Code, appErr.Params)}
	if len(appErr.Fields) > 0 {
		payload.Fields = make(map[string]string, len(appErr.Fields))
		for field, code := range appErr.Fields {
			payload.Fields[field] = i18n.T(code, appErr.ParamsFor(field))
		}
	}
	if seconds, ok := appErr.Params["retry_after_seconds"]; ok {
		if value, isInt := seconds.(int); isInt {
			w.Header().Set("Retry-After", strconv.Itoa(value))
		}
	}
	writeJSON(w, statusFor(appErr.Kind), errorBody{Error: payload})
}
