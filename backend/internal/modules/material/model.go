package material

import (
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/upload"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

const (
	StatusDraft     = "draft"
	StatusPublished = "published"
	stateScheduled  = "scheduled"
	codeVideoURL    = "material.video_url_invalid"
	codeStatus      = "material.status_invalid"
	embedPrefix     = "https://www.youtube-nocookie.com/embed/"
)

var (
	errNumberTaken    = fault.New(fault.Conflict, "material.number_taken")
	youtubeIDPattern  = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
	youtubeHosts      = map[string]bool{"youtube.com": true, "www.youtube.com": true, "m.youtube.com": true, "youtube-nocookie.com": true, "www.youtube-nocookie.com": true}
	youtubePathPrefix = []string{"/embed/", "/shorts/", "/live/", "/v/"}
)

type Meeting struct {
	ID          uuid.UUID
	ClassroomID uuid.UUID
	Number      int
	Title       string
	Content     string
	YouTubeID   *string
	Status      string
	PublishAt   *time.Time
	CreatedBy   uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
	ViewCount   int
	Viewed      bool
	Attachments []upload.File
}

func (m Meeting) State(now time.Time) string {
	if m.Status == StatusPublished && m.PublishAt != nil && m.PublishAt.After(now) {
		return stateScheduled
	}
	return m.Status
}

func (m Meeting) VisibleAt(now time.Time) bool {
	return m.Status == StatusPublished && m.PublishAt != nil && !m.PublishAt.After(now)
}

type MeetingInput struct {
	Number        *int
	Title         string
	Content       string
	VideoURL      string
	Status        string
	PublishAt     *time.Time
	AttachmentIDs []uuid.UUID
}

type View struct {
	StudentID     uuid.UUID
	FullName      string
	FirstViewedAt *time.Time
	LastViewedAt  *time.Time
	ViewCount     int
}

func meetingFromRow(row query.Meeting) Meeting {
	return Meeting{
		ID: row.ID, ClassroomID: row.ClassroomID, Number: int(row.Number), Title: row.Title, Content: row.Content,
		YouTubeID: row.YoutubeID, Status: row.Status, PublishAt: row.PublishAt, CreatedBy: row.CreatedBy,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func parseYouTube(raw string) (*string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, true
	}
	if youtubeIDPattern.MatchString(raw) {
		return &raw, true
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return nil, false
	}
	host := strings.ToLower(parsed.Hostname())
	var id string
	switch {
	case host == "youtu.be" || host == "www.youtu.be":
		id = strings.Trim(parsed.Path, "/")
	case youtubeHosts[host] && parsed.Path == "/watch":
		id = parsed.Query().Get("v")
	case youtubeHosts[host]:
		for _, prefix := range youtubePathPrefix {
			if strings.HasPrefix(parsed.Path, prefix) {
				id = strings.Trim(strings.TrimPrefix(parsed.Path, prefix), "/")
			}
		}
	}
	if !youtubeIDPattern.MatchString(id) {
		return nil, false
	}
	return &id, true
}

func EmbedURL(id *string) *string {
	if id == nil {
		return nil
	}
	embed := embedPrefix + *id
	return &embed
}
