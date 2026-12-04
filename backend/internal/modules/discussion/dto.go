package discussion

import (
	"time"

	"github.com/google/uuid"
)

type threadRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type postRequest struct {
	Body string `json:"body"`
}

type pinRequest struct {
	Pinned bool `json:"pinned"`
}

type authorResponse struct {
	ID       uuid.UUID `json:"id"`
	FullName string    `json:"full_name"`
	Role     string    `json:"role"`
}

type threadResponse struct {
	ID             uuid.UUID      `json:"id"`
	ClassroomID    uuid.UUID      `json:"classroom_id"`
	Title          string         `json:"title"`
	Body           string         `json:"body"`
	Pinned         bool           `json:"pinned"`
	Author         authorResponse `json:"author"`
	PostCount      int            `json:"post_count"`
	LastActivityAt time.Time      `json:"last_activity_at"`
	CreatedAt      time.Time      `json:"created_at"`
	CanPin         bool           `json:"can_pin"`
	CanDelete      bool           `json:"can_delete"`
}

type postResponse struct {
	ID        uuid.UUID      `json:"id"`
	ThreadID  uuid.UUID      `json:"thread_id"`
	Body      string         `json:"body"`
	Pinned    bool           `json:"pinned"`
	Author    authorResponse `json:"author"`
	CreatedAt time.Time      `json:"created_at"`
	CanPin    bool           `json:"can_pin"`
	CanDelete bool           `json:"can_delete"`
}

func toThread(t Thread) threadResponse {
	return threadResponse{
		ID: t.ID, ClassroomID: t.ClassroomID, Title: t.Title, Body: t.Body, Pinned: t.Pinned,
		Author: authorResponse(t.Author), PostCount: t.PostCount, LastActivityAt: t.LastActivityAt, CreatedAt: t.CreatedAt,
		CanPin: t.CanPin, CanDelete: t.CanDelete,
	}
}

func toPost(p Post) postResponse {
	return postResponse{
		ID: p.ID, ThreadID: p.ThreadID, Body: p.Body, Pinned: p.Pinned, Author: authorResponse(p.Author),
		CreatedAt: p.CreatedAt, CanPin: p.CanPin, CanDelete: p.CanDelete,
	}
}
