package setting

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"

	"pjj/internal/platform/fault"
)

type Kind string

const (
	KindInt     Kind = "int"
	KindBool    Kind = "bool"
	KindString  Kind = "string"
	KindEnum    Kind = "enum"
	KindList    Kind = "list"
	KindWeights Kind = "weights"
	KindSecret  Kind = "secret"
	KindFile    Kind = "file"
)

type Definition struct {
	Key      string
	Group    string
	Kind     Kind
	Default  any
	Min      int
	Max      int
	MaxLen   int
	Options  []string
	Retired  []string
	Pattern  *regexp.Regexp
	Public   bool
	ReadOnly bool
}

type Weights struct {
	Assignment int `json:"assignment"`
	Quiz       int `json:"quiz"`
	Attendance int `json:"attendance"`
}

func (w Weights) Valid() bool {
	return w.Assignment >= 0 && w.Quiz >= 0 && w.Attendance >= 0 && w.Assignment+w.Quiz+w.Attendance == 100
}

type GroupCheck func(ctx context.Context, proposed Reader) error

type Reader interface {
	Int(ctx context.Context, key string) int
	Bool(ctx context.Context, key string) bool
	String(ctx context.Context, key string) string
	Strings(ctx context.Context, key string) []string
	Secret(ctx context.Context, key string) (string, error)
}

type secretValue struct {
	Ciphertext string `json:"ciphertext"`
}

var (
	errUnknownGroup = fault.New(fault.NotFound, "setting.unknown_group")
	errUnknownKey   = fault.New(fault.Invalid, "setting.unknown_key")
	errReadOnly     = fault.New(fault.Invalid, "setting.read_only")
)

func (d Definition) normalize(raw json.RawMessage) (any, error) {
	switch d.Kind {
	case KindInt:
		var value float64
		if err := json.Unmarshal(raw, &value); err != nil || value != math.Trunc(value) {
			return nil, fault.New(fault.Invalid, fault.CodeValidation).WithField(d.Key, fault.CodeInvalidValue)
		}
		number := int(value)
		if number < d.Min || number > d.Max {
			return nil, fault.New(fault.Invalid, fault.CodeValidation).
				WithField(d.Key, fault.CodeOutOfRange).WithParam("min", d.Min).WithParam("max", d.Max)
		}
		return number, nil
	case KindBool:
		var value bool
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, invalidField(d.Key)
		}
		return value, nil
	case KindString, KindSecret:
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, invalidField(d.Key)
		}
		value = strings.TrimSpace(value)
		if d.MaxLen > 0 && len([]rune(value)) > d.MaxLen {
			return nil, fault.New(fault.Invalid, fault.CodeValidation).WithField(d.Key, fault.CodeTooLong).WithParam("max", d.MaxLen)
		}
		if d.Pattern != nil && value != "" && !d.Pattern.MatchString(value) {
			return nil, invalidField(d.Key)
		}
		return value, nil
	case KindFile:
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, invalidField(d.Key)
		}
		if value != "" {
			if _, err := uuid.Parse(value); err != nil {
				return nil, invalidField(d.Key)
			}
		}
		return value, nil
	case KindEnum:
		var value string
		if err := json.Unmarshal(raw, &value); err != nil || !slices.Contains(d.Options, value) {
			return nil, invalidField(d.Key)
		}
		return value, nil
	case KindList:
		var values []string
		if err := json.Unmarshal(raw, &values); err != nil {
			return nil, invalidField(d.Key)
		}
		cleaned := make([]string, 0, len(values))
		for _, value := range values {
			if slices.Contains(d.Retired, value) {
				continue
			}
			if !slices.Contains(d.Options, value) {
				return nil, invalidField(d.Key)
			}
			if !slices.Contains(cleaned, value) {
				cleaned = append(cleaned, value)
			}
		}
		return cleaned, nil
	case KindWeights:
		var value Weights
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, invalidField(d.Key)
		}
		if !value.Valid() {
			return nil, fault.New(fault.Invalid, fault.CodeValidation).WithField(d.Key, "setting.weights_sum")
		}
		return value, nil
	}
	return nil, fmt.Errorf("setting: unsupported kind %q", d.Kind)
}

func invalidField(key string) error {
	return fault.New(fault.Invalid, fault.CodeValidation).WithField(key, fault.CodeInvalidValue)
}
