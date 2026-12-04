package auth

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/access"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

const (
	auditEntityUser        = "user"
	auditActionPassword    = "auth.password_change"
	auditActionReset       = "auth.password_reset"
	auditActionTempReset   = "auth.password_reset_by_staff"
	auditActionForceLogout = "auth.force_logout"
	maxPasswordLength      = 128
)

var (
	errInvalidCredentials = fault.New(fault.Unauthenticated, "auth.invalid_credentials")
	errAccountLocked      = fault.New(fault.Locked, "auth.account_locked")
	errAccountInactive    = fault.New(fault.Forbidden, "auth.account_inactive")
	errSessionExpired     = fault.New(fault.Unauthenticated, "auth.session_expired")
	errCurrentPassword    = fault.New(fault.Invalid, fault.CodeValidation).WithField("current_password", "auth.current_password_wrong")
	errConfirmPassword    = fault.New(fault.Invalid, fault.CodeValidation).WithField("password", "auth.current_password_wrong")
	errResetTokenInvalid  = fault.New(fault.Invalid, "auth.reset_token_invalid")
	errTooManyAttempts    = fault.New(fault.TooMany, "auth.too_many_attempts")
)

type User struct {
	ID                 uuid.UUID
	Role               access.Role
	Username           *string
	NISN               *string
	NIP                *string
	FullName           string
	Email              *string
	PasswordHash       string
	MustChangePassword bool
	IsActive           bool
	LastLoginAt        *time.Time
}

func (u User) Identifier() string {
	switch u.Role {
	case access.RoleStudent:
		return deref(u.NISN)
	case access.RoleTeacher:
		return deref(u.NIP)
	default:
		return deref(u.Username)
	}
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func userFromRow(row query.User) User {
	return User{
		ID: row.ID, Role: access.Role(row.Role), Username: row.Username, NISN: row.Nisn, NIP: row.Nip,
		FullName: row.FullName, Email: row.Email, PasswordHash: row.PasswordHash,
		MustChangePassword: row.MustChangePassword, IsActive: row.IsActive, LastLoginAt: row.LastLoginAt,
	}
}

type SessionInfo struct {
	ID          uuid.UUID
	DeviceLabel string
	IP          string
	CreatedAt   time.Time
	LastSeenAt  time.Time
	ExpiresAt   time.Time
	Current     bool
}

type cachedSession struct {
	SessionID          uuid.UUID   `json:"session_id"`
	UserID             uuid.UUID   `json:"user_id"`
	Role               access.Role `json:"role"`
	FullName           string      `json:"full_name"`
	MustChangePassword bool        `json:"must_change_password"`
	CSRFToken          string      `json:"csrf_token"`
	LastSeenAt         time.Time   `json:"last_seen_at"`
	ExpiresAt          time.Time   `json:"expires_at"`
}

type LoginInput struct {
	Identifier string
	Password   string
	IP         string
	UserAgent  string
}

type Issued struct {
	Token     string
	CSRFToken string
	ExpiresAt time.Time
	User      User
}

func DeviceLabel(userAgent string) string {
	ua := strings.ToLower(userAgent)
	platform := ""
	switch {
	case strings.Contains(ua, "iphone"):
		platform = "iPhone"
	case strings.Contains(ua, "ipad"):
		platform = "iPad"
	case strings.Contains(ua, "android"):
		platform = "Android"
	case strings.Contains(ua, "windows"):
		platform = "Windows"
	case strings.Contains(ua, "mac os"):
		platform = "macOS"
	case strings.Contains(ua, "linux"):
		platform = "Linux"
	}
	browser := ""
	switch {
	case strings.Contains(ua, "edg/"):
		browser = "Edge"
	case strings.Contains(ua, "samsungbrowser"):
		browser = "Samsung Internet"
	case strings.Contains(ua, "firefox"):
		browser = "Firefox"
	case strings.Contains(ua, "chrome"):
		browser = "Chrome"
	case strings.Contains(ua, "safari"):
		browser = "Safari"
	}
	if browser == "" || platform == "" {
		return browser + platform
	}
	return browser + " · " + platform
}
