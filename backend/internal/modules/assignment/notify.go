package assignment

import (
	"context"
	"strconv"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/notification"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/config"
)

func (s *Service) announce(ctx context.Context, id uuid.UUID, in Input) error {
	if in.Status != StatusPublished || in.PublishAt == nil {
		return nil
	}
	if err := s.notifier.Notify(ctx, notification.Event{Topic: notification.TopicAssignment, EntityID: id, At: *in.PublishAt}); err != nil {
		return err
	}
	remindAt := in.DueAt.Add(-config.AssignmentReminderLead)
	if !remindAt.After(*in.PublishAt) || !remindAt.After(s.clock.Now()) {
		return nil
	}
	return s.notifier.Notify(ctx, notification.Event{Topic: notification.TopicAssignmentDue, EntityID: id, At: remindAt})
}

func published(item Assignment, now time.Time) bool {
	return item.Status == StatusPublished && item.PublishAt != nil && !item.PublishAt.After(now)
}

func (s *Service) NotificationTarget(ctx context.Context, id uuid.UUID, now time.Time) (notification.Delivery, bool, error) {
	item, err := s.repo.Get(ctx, id)
	if err != nil || !published(item, now) {
		return notification.Delivery{}, false, err
	}
	return notification.Delivery{
		Type: setting.EventAssignmentPublished, ClassroomID: &item.ClassroomID, ToClassroom: true,
		Params: map[string]string{"title": item.Title},
	}, true, nil
}

func (s *Service) ReminderTarget(ctx context.Context, id uuid.UUID, now time.Time) (notification.Delivery, bool, error) {
	item, err := s.repo.Get(ctx, id)
	if err != nil || !published(item, now) || !item.DueAt.After(now) || item.DueAt.Sub(now) > config.AssignmentReminderLead {
		return notification.Delivery{}, false, err
	}
	submitted, err := s.repo.CurrentSubmissions(ctx, id)
	if err != nil {
		return notification.Delivery{}, false, err
	}
	exclude := make([]uuid.UUID, 0, len(submitted))
	for studentID := range submitted {
		exclude = append(exclude, studentID)
	}
	return notification.Delivery{
		Type: setting.EventAssignmentDue, ClassroomID: &item.ClassroomID, ToClassroom: true, Exclude: exclude,
		Params: map[string]string{"title": item.Title},
		Key:    setting.EventAssignmentDue + ":" + id.String() + ":" + strconv.FormatInt(item.DueAt.Unix(), 10),
	}, true, nil
}

func (s *Service) GradeTarget(ctx context.Context, submissionID uuid.UUID, _ time.Time) (notification.Delivery, bool, error) {
	submission, err := s.repo.Submission(ctx, submissionID)
	if err != nil || submission.GradedAt == nil || !submission.IsCurrent {
		return notification.Delivery{}, false, err
	}
	item, err := s.repo.Get(ctx, submission.AssignmentID)
	if err != nil {
		return notification.Delivery{}, false, err
	}
	return notification.Delivery{
		Type: setting.EventGradeReleased, Recipients: []uuid.UUID{submission.StudentID}, ClassroomID: &item.ClassroomID,
		Params: map[string]string{"title": item.Title},
	}, true, nil
}
