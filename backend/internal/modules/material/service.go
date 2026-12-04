package material

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/classroom"
	"pjj/internal/modules/notification"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/upload"
	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

type Classrooms interface {
	Access(ctx context.Context, actor access.Actor, classroomID uuid.UUID) (classroom.Membership, error)
	Members(ctx context.Context, actor access.Actor, classroomID uuid.UUID) (classroom.Membership, []classroom.Member, error)
}

type Uploads interface {
	Claim(ctx context.Context, actor access.Actor, purpose string, ids []uuid.UUID) ([]upload.File, error)
}

type Notifier interface {
	Notify(ctx context.Context, e notification.Event) error
}

type Deps struct {
	Repo       *Repository
	DB         *database.DB
	Classrooms Classrooms
	Uploads    Uploads
	Notifier   Notifier
	Clock      clock.Clock
}

type Service struct {
	repo       *Repository
	db         *database.DB
	classrooms Classrooms
	uploads    Uploads
	notifier   Notifier
	clock      clock.Clock
}

func NewService(d Deps) *Service {
	return &Service{repo: d.Repo, db: d.DB, classrooms: d.Classrooms, uploads: d.Uploads, notifier: d.Notifier, clock: d.Clock}
}

func (s *Service) announce(ctx context.Context, id uuid.UUID, in MeetingInput) error {
	if in.Status != StatusPublished || in.PublishAt == nil {
		return nil
	}
	return s.notifier.Notify(ctx, notification.Event{Topic: notification.TopicMaterial, EntityID: id, At: *in.PublishAt})
}

func (s *Service) NotificationTarget(ctx context.Context, id uuid.UUID, now time.Time) (notification.Delivery, bool, error) {
	meeting, err := s.repo.Get(ctx, id)
	if err != nil || !meeting.VisibleAt(now) {
		return notification.Delivery{}, false, err
	}
	return notification.Delivery{
		Type: setting.EventMaterialPublished, ClassroomID: &meeting.ClassroomID, ToClassroom: true,
		Params: map[string]string{"title": meeting.Title},
	}, true, nil
}

func (s *Service) List(ctx context.Context, actor access.Actor, classroomID uuid.UUID) ([]Meeting, error) {
	membership, err := s.classrooms.Access(ctx, actor, classroomID)
	if err != nil {
		return nil, err
	}
	var viewer *uuid.UUID
	if membership.IsStudent {
		viewer = &actor.UserID
	}
	return s.repo.List(ctx, classroomID, viewer, !membership.CanManage(), s.clock.Now())
}

func (s *Service) load(ctx context.Context, actor access.Actor, id uuid.UUID) (Meeting, classroom.Membership, error) {
	meeting, err := s.repo.Get(ctx, id)
	if err != nil {
		return Meeting{}, classroom.Membership{}, err
	}
	membership, err := s.classrooms.Access(ctx, actor, meeting.ClassroomID)
	if err != nil {
		return Meeting{}, classroom.Membership{}, err
	}
	if !membership.CanManage() && !meeting.VisibleAt(s.clock.Now()) {
		return Meeting{}, classroom.Membership{}, fault.ErrNotFound
	}
	return meeting, membership, nil
}

func (s *Service) Get(ctx context.Context, actor access.Actor, id uuid.UUID) (Meeting, error) {
	meeting, membership, err := s.load(ctx, actor, id)
	if err != nil {
		return Meeting{}, err
	}
	if membership.IsStudent {
		if err := s.repo.RecordView(ctx, id, actor.UserID, s.clock.Now()); err != nil {
			return Meeting{}, err
		}
		meeting.Viewed = true
	}
	meeting.Attachments, err = s.repo.Attachments(ctx, id)
	return meeting, err
}

func (s *Service) normalize(in MeetingInput) (MeetingInput, *string, error) {
	in.Title = strings.TrimSpace(in.Title)
	var fields fault.Fields
	fields.Text("title", in.Title, true, config.MaxNameLen)
	fields.Text("content", in.Content, false, config.MaxRichTextLen)
	youtubeID, ok := parseYouTube(in.VideoURL)
	fields.Check(ok, "video_url", codeVideoURL)
	fields.Check(in.Status == StatusDraft || in.Status == StatusPublished, "status", codeStatus)
	if in.Number != nil && *in.Number < 1 {
		fields.Add("number", fault.CodeInvalidValue)
	}
	if len(in.AttachmentIDs) > config.MaxAttachments {
		fields.AddWith("attachment_ids", fault.CodeOutOfRange, map[string]any{"min": 0, "max": config.MaxAttachments})
	}
	if err := fields.Err(); err != nil {
		return in, nil, err
	}
	if in.Status == StatusPublished && in.PublishAt == nil {
		now := s.clock.Now()
		in.PublishAt = &now
	}
	if in.Status == StatusDraft {
		in.PublishAt = nil
	}
	return in, youtubeID, nil
}

func (s *Service) Create(ctx context.Context, actor access.Actor, classroomID uuid.UUID, in MeetingInput) (Meeting, error) {
	membership, err := s.classrooms.Access(ctx, actor, classroomID)
	if err != nil {
		return Meeting{}, err
	}
	if !membership.CanManage() {
		return Meeting{}, fault.ErrForbidden
	}
	in, youtubeID, err := s.normalize(in)
	if err != nil {
		return Meeting{}, err
	}
	var id uuid.UUID
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		number := 0
		if in.Number != nil {
			number = *in.Number
		} else if number, err = s.repo.NextNumber(ctx, classroomID); err != nil {
			return err
		}
		created, err := s.repo.Create(ctx, query.CreateMeetingParams{
			ClassroomID: classroomID, Number: int32(number), Title: in.Title, Content: in.Content, YoutubeID: youtubeID,
			Status: in.Status, PublishAt: in.PublishAt, CreatedBy: actor.UserID,
		})
		if err != nil {
			return err
		}
		id = created.ID
		if err := s.attach(ctx, actor, id, in.AttachmentIDs); err != nil {
			return err
		}
		return s.announce(ctx, id, in)
	})
	if err != nil {
		return Meeting{}, err
	}
	return s.Get(ctx, actor, id)
}

func (s *Service) attach(ctx context.Context, actor access.Actor, meetingID uuid.UUID, ids []uuid.UUID) error {
	files, err := s.uploads.Claim(ctx, actor, upload.PurposeMaterial, ids)
	if err != nil {
		return err
	}
	return s.repo.ReplaceAttachments(ctx, meetingID, files)
}

func (s *Service) Update(ctx context.Context, actor access.Actor, id uuid.UUID, in MeetingInput) (Meeting, error) {
	current, membership, err := s.load(ctx, actor, id)
	if err != nil {
		return Meeting{}, err
	}
	if !membership.CanManage() {
		return Meeting{}, fault.ErrForbidden
	}
	in, youtubeID, err := s.normalize(in)
	if err != nil {
		return Meeting{}, err
	}
	number := current.Number
	if in.Number != nil {
		number = *in.Number
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Update(ctx, query.UpdateMeetingParams{
			ID: id, Number: int32(number), Title: in.Title, Content: in.Content, YoutubeID: youtubeID, Status: in.Status,
			PublishAt: in.PublishAt, UpdatedAt: s.clock.Now(),
		}); err != nil {
			return err
		}
		if err := s.attach(ctx, actor, id, in.AttachmentIDs); err != nil {
			return err
		}
		return s.announce(ctx, id, in)
	})
	if err != nil {
		return Meeting{}, err
	}
	return s.Get(ctx, actor, id)
}

func (s *Service) Delete(ctx context.Context, actor access.Actor, id uuid.UUID) error {
	_, membership, err := s.load(ctx, actor, id)
	if err != nil {
		return err
	}
	if !membership.CanManage() {
		return fault.ErrForbidden
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) Views(ctx context.Context, actor access.Actor, id uuid.UUID) ([]View, error) {
	meeting, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	membership, students, err := s.classrooms.Members(ctx, actor, meeting.ClassroomID)
	if err != nil {
		return nil, err
	}
	if !membership.CanManage() {
		return nil, fault.ErrForbidden
	}
	views, err := s.repo.Views(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]View, len(students))
	for i, student := range students {
		out[i] = View{StudentID: student.ID, FullName: student.FullName}
		if view, ok := views[student.ID]; ok {
			first, last := view.FirstViewedAt, view.LastViewedAt
			out[i].FirstViewedAt, out[i].LastViewedAt, out[i].ViewCount = &first, &last, int(view.ViewCount)
		}
	}
	return out, nil
}

func (s *Service) FileAccess(ctx context.Context, actor access.Actor, file upload.File) (bool, error) {
	meetings, err := s.repo.MeetingsForFile(ctx, file.ID)
	if err != nil {
		return false, err
	}
	now := s.clock.Now()
	for _, meeting := range meetings {
		membership, err := s.classrooms.Access(ctx, actor, meeting.ClassroomID)
		if fault.HasCode(err, fault.ErrNotFound.Code) {
			continue
		}
		if err != nil {
			return false, err
		}
		if membership.CanManage() || meeting.VisibleAt(now) {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) MeetingClassroom(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	meeting, err := s.repo.Get(ctx, id)
	if err != nil {
		return uuid.Nil, err
	}
	return meeting.ClassroomID, nil
}
