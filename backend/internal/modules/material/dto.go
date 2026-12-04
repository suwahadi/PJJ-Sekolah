package material

import (
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/upload"
)

type meetingRequest struct {
	Number        *int        `json:"number"`
	Title         string      `json:"title"`
	Content       string      `json:"content"`
	VideoURL      string      `json:"video_url"`
	Status        string      `json:"status"`
	PublishAt     *time.Time  `json:"publish_at"`
	AttachmentIDs []uuid.UUID `json:"attachment_ids"`
}

type meetingResponse struct {
	ID          uuid.UUID             `json:"id"`
	ClassroomID uuid.UUID             `json:"classroom_id"`
	Number      int                   `json:"number"`
	Title       string                `json:"title"`
	Content     *string               `json:"content,omitempty"`
	VideoEmbed  *string               `json:"video_embed_url"`
	Status      string                `json:"status"`
	State       string                `json:"state"`
	PublishAt   *time.Time            `json:"publish_at"`
	CreatedAt   time.Time             `json:"created_at"`
	UpdatedAt   time.Time             `json:"updated_at"`
	ViewCount   *int                  `json:"view_count,omitempty"`
	Viewed      bool                  `json:"viewed"`
	Attachments []upload.FileResponse `json:"attachments,omitempty"`
}

type viewResponse struct {
	StudentID     uuid.UUID  `json:"student_id"`
	FullName      string     `json:"full_name"`
	FirstViewedAt *time.Time `json:"first_viewed_at"`
	LastViewedAt  *time.Time `json:"last_viewed_at"`
	ViewCount     int        `json:"view_count"`
}

func (r meetingRequest) input() MeetingInput {
	return MeetingInput(r)
}

func toMeeting(m Meeting, now time.Time, manager, detailed bool) meetingResponse {
	out := meetingResponse{
		ID: m.ID, ClassroomID: m.ClassroomID, Number: m.Number, Title: m.Title, VideoEmbed: EmbedURL(m.YouTubeID),
		Status: m.Status, State: m.State(now), PublishAt: m.PublishAt, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
		Viewed: m.Viewed,
	}
	if manager {
		count := m.ViewCount
		out.ViewCount = &count
	}
	if detailed {
		content := m.Content
		out.Content = &content
		out.Attachments = upload.ToResponses(m.Attachments)
	}
	return out
}
