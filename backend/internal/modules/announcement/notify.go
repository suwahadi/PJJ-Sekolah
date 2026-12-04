package announcement

import (
	"context"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/notification"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
)

func (s *Service) announce(ctx context.Context, id uuid.UUID, in Input) error {
	return s.notifier.Notify(ctx, notification.Event{Topic: notification.TopicAnnouncement, EntityID: id, At: *in.VisibleFrom})
}

func (s *Service) NotificationTarget(ctx context.Context, id uuid.UUID, now time.Time) (notification.Delivery, bool, error) {
	item, err := s.repo.Get(ctx, id)
	if err != nil || item.State(now) != StateActive {
		return notification.Delivery{}, false, err
	}
	recipients, err := s.recipients(ctx, item)
	if err != nil {
		return notification.Delivery{}, false, err
	}
	return notification.Delivery{
		Type: setting.EventAnnouncement, Recipients: recipients, Exclude: []uuid.UUID{item.AuthorID},
		Params: map[string]string{"title": item.Title},
	}, true, nil
}

func (s *Service) recipients(ctx context.Context, item Announcement) ([]uuid.UUID, error) {
	switch item.Audience {
	case AudienceAll:
		return s.users.ActiveIDs(ctx, access.RoleTeacher, access.RoleStudent)
	case AudienceTeachers:
		return s.users.ActiveIDs(ctx, access.RoleTeacher)
	case AudienceStudents:
		return s.users.ActiveIDs(ctx, access.RoleStudent)
	}
	var out []uuid.UUID
	for _, target := range item.Targets {
		var ids []uuid.UUID
		var err error
		if target.ClassID != nil {
			ids, err = s.academic.ClassStudentIDs(ctx, *target.ClassID)
		} else {
			ids, err = s.classrooms.StudentIDs(ctx, *target.ClassroomID)
		}
		if err != nil {
			return nil, err
		}
		out = append(out, ids...)
	}
	return out, nil
}
