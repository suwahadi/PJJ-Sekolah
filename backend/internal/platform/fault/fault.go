package fault

import (
	"errors"
	"fmt"
	"maps"
	"unicode/utf8"
)

type Kind int

const (
	Invalid Kind = iota + 1
	Unauthenticated
	Forbidden
	NotFound
	Conflict
	Locked
	TooMany
	Gone
	Unavailable
	Internal
)

type Error struct {
	Kind        Kind
	Code        string
	Fields      map[string]string
	Params      map[string]any
	FieldParams map[string]map[string]any
	cause       error
}

func New(kind Kind, code string) *Error {
	return &Error{Kind: kind, Code: code}
}

func Wrap(kind Kind, code string, cause error) *Error {
	return &Error{Kind: kind, Code: code, cause: cause}
}

func (e *Error) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %v", e.Code, e.cause)
	}
	return e.Code
}

func (e *Error) Unwrap() error {
	return e.cause
}

func (e *Error) Is(target error) bool {
	other, ok := target.(*Error)
	return ok && other.Code == e.Code
}

func (e *Error) WithField(field, code string) *Error {
	clone := e.clone()
	if clone.Fields == nil {
		clone.Fields = map[string]string{}
	}
	clone.Fields[field] = code
	return clone
}

func (e *Error) WithParam(name string, value any) *Error {
	clone := e.clone()
	if clone.Params == nil {
		clone.Params = map[string]any{}
	}
	clone.Params[name] = value
	return clone
}

func (e *Error) ParamsFor(field string) map[string]any {
	specific := e.FieldParams[field]
	if len(specific) == 0 {
		return e.Params
	}
	merged := maps.Clone(e.Params)
	if merged == nil {
		merged = map[string]any{}
	}
	maps.Copy(merged, specific)
	return merged
}

func (e *Error) clone() *Error {
	return &Error{
		Kind:        e.Kind,
		Code:        e.Code,
		Fields:      maps.Clone(e.Fields),
		Params:      maps.Clone(e.Params),
		FieldParams: maps.Clone(e.FieldParams),
		cause:       e.cause,
	}
}

func As(err error) (*Error, bool) {
	var target *Error
	if errors.As(err, &target) {
		return target, true
	}
	return nil, false
}

func HasCode(err error, code string) bool {
	target, ok := As(err)
	return ok && target.Code == code
}

type Fields struct {
	fields map[string]string
	params map[string]map[string]any
}

func (f *Fields) Add(field, code string) {
	if f.fields == nil {
		f.fields = map[string]string{}
	}
	if _, exists := f.fields[field]; !exists {
		f.fields[field] = code
	}
}

func (f *Fields) AddWith(field, code string, params map[string]any) {
	if _, exists := f.fields[field]; exists {
		return
	}
	f.Add(field, code)
	if f.params == nil {
		f.params = map[string]map[string]any{}
	}
	f.params[field] = params
}

func (f *Fields) Check(condition bool, field, code string) {
	if !condition {
		f.Add(field, code)
	}
}

func (f *Fields) Text(field, value string, required bool, maxLen int) {
	switch {
	case value == "" && required:
		f.Add(field, CodeRequired)
	case utf8.RuneCountInString(value) > maxLen:
		f.AddWith(field, CodeTooLong, map[string]any{"max": maxLen})
	}
}

func (f *Fields) Empty() bool {
	return len(f.fields) == 0
}

func (f *Fields) Err() error {
	if f.Empty() {
		return nil
	}
	return &Error{Kind: Invalid, Code: CodeValidation, Fields: maps.Clone(f.fields), FieldParams: maps.Clone(f.params)}
}

const (
	CodeValidation   = "validation.failed"
	CodeRequired     = "validation.required"
	CodeTooLong      = "validation.too_long"
	CodeTooShort     = "validation.too_short"
	CodeOutOfRange   = "validation.out_of_range"
	CodeInvalidValue = "validation.invalid_value"
	CodeInvalidTime  = "validation.invalid_time"
	CodeDuplicate    = "validation.duplicate"
)

var (
	ErrNotFound      = New(NotFound, "common.not_found")
	ErrForbidden     = New(Forbidden, "common.forbidden")
	ErrUnauthorized  = New(Unauthenticated, "auth.unauthenticated")
	ErrConflict      = New(Conflict, "common.conflict")
	ErrTooMany       = New(TooMany, "common.too_many_requests")
	ErrInternal      = New(Internal, "common.internal")
	ErrInvalidCursor = New(Invalid, "common.invalid_cursor")
)
