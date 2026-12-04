package auth

import (
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/access"
)

type loginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type resetRequest struct {
	Identifier string `json:"identifier"`
}

type resetConfirmRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

type userResponse struct {
	ID                 uuid.UUID   `json:"id"`
	Role               access.Role `json:"role"`
	FullName           string      `json:"full_name"`
	Username           *string     `json:"username"`
	NISN               *string     `json:"nisn"`
	NIP                *string     `json:"nip"`
	Email              *string     `json:"email"`
	MustChangePassword bool        `json:"must_change_password"`
	HomeroomClassID    *uuid.UUID  `json:"homeroom_class_id"`
	LastLoginAt        *time.Time  `json:"last_login_at"`
}

type meResponse struct {
	User      userResponse `json:"user"`
	CSRFToken string       `json:"csrf_token"`
	ExpiresAt *time.Time   `json:"expires_at,omitempty"`
}

type sessionResponse struct {
	ID          uuid.UUID `json:"id"`
	DeviceLabel string    `json:"device_label"`
	IP          string    `json:"ip"`
	CreatedAt   time.Time `json:"created_at"`
	LastSeenAt  time.Time `json:"last_seen_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	Current     bool      `json:"current"`
}

func toUser(user User, homeroom *uuid.UUID) userResponse {
	return userResponse{
		ID: user.ID, Role: user.Role, FullName: user.FullName, Username: user.Username, NISN: user.NISN,
		NIP: user.NIP, Email: user.Email, MustChangePassword: user.MustChangePassword,
		HomeroomClassID: homeroom, LastLoginAt: user.LastLoginAt,
	}
}

func toSession(info SessionInfo) sessionResponse {
	return sessionResponse(info)
}
