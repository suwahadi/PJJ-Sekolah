package announcement

import (
	"time"

	"github.com/google/uuid"
)

type announcementRequest struct {
	Title        string      `json:"title"`
	Body         string      `json:"body"`
	Audience     string      `json:"audience"`
	TargetIDs    []uuid.UUID `json:"target_ids"`
	Pinned       bool        `json:"pinned"`
	VisibleFrom  *time.Time  `json:"visible_from"`
	VisibleUntil *time.Time  `json:"visible_until"`
}

func (r announcementRequest) input() Input {
	return Input(r)
}

type targetResponse struct {
	ID          uuid.UUID `json:"id"`
	Kind        string    `json:"kind"`
	ClassName   string    `json:"class_name"`
	SubjectName *string   `json:"subject_name"`
}

type authorResponse struct {
	ID       uuid.UUID `json:"id"`
	FullName string    `json:"full_name"`
}

type announcementResponse struct {
	ID           uuid.UUID        `json:"id"`
	Title        string           `json:"title"`
	Body         string           `json:"body"`
	Audience     string           `json:"audience"`
	Targets      []targetResponse `json:"targets"`
	Pinned       bool             `json:"pinned"`
	VisibleFrom  time.Time        `json:"visible_from"`
	VisibleUntil *time.Time       `json:"visible_until"`
	State        string           `json:"state"`
	Author       authorResponse   `json:"author"`
	CanManage    bool             `json:"can_manage"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
}

func toResponse(a Announcement, now time.Time, canManage bool) announcementResponse {
	targets := make([]targetResponse, len(a.Targets))
	for i, target := range a.Targets {
		kind := AudienceClassrooms
		if target.ClassID != nil {
			kind = AudienceClasses
		}
		targets[i] = targetResponse{ID: target.ID(), Kind: kind, ClassName: target.ClassName, SubjectName: target.SubjectName}
	}
	return announcementResponse{
		ID: a.ID, Title: a.Title, Body: a.Body, Audience: a.Audience, Targets: targets, Pinned: a.Pinned,
		VisibleFrom: a.VisibleFrom, VisibleUntil: a.VisibleUntil, State: a.State(now),
		Author: authorResponse{ID: a.AuthorID, FullName: a.AuthorName}, CanManage: canManage,
		CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt,
	}
}
