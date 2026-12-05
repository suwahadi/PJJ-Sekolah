package quiz

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/audit"
	"pjj/internal/modules/notification"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/upload"
	"pjj/internal/platform/access"
	"pjj/internal/platform/config"
	"pjj/internal/platform/fault"
)

func (s *Service) Attempts(ctx context.Context, actor access.Actor, quizID uuid.UUID) ([]Attempt, error) {
	if _, _, err := s.load(ctx, actor, quizID, true); err != nil {
		return nil, err
	}
	return s.repo.QuizAttempts(ctx, quizID)
}

func (s *Service) managedAttempt(ctx context.Context, actor access.Actor, attemptID uuid.UUID) (Attempt, Quiz, error) {
	attempt, err := s.repo.Attempt(ctx, attemptID)
	if err != nil {
		return Attempt{}, Quiz{}, err
	}
	q, _, err := s.load(ctx, actor, attempt.QuizID, true)
	if err != nil {
		return Attempt{}, Quiz{}, err
	}
	return attempt, q, nil
}

func (s *Service) Events(ctx context.Context, actor access.Actor, attemptID uuid.UUID) ([]Event, error) {
	if _, _, err := s.managedAttempt(ctx, actor, attemptID); err != nil {
		return nil, err
	}
	return s.repo.Events(ctx, attemptID)
}

func (s *Service) Timeline(ctx context.Context, actor access.Actor, attemptID uuid.UUID) (Attempt, []TimelineEntry, error) {
	attempt, _, err := s.managedAttempt(ctx, actor, attemptID)
	if err != nil {
		return Attempt{}, nil, err
	}
	events, err := s.repo.Events(ctx, attemptID)
	if err != nil {
		return Attempt{}, nil, err
	}
	entries := make([]TimelineEntry, 0, len(events)+2)
	entries = append(entries, TimelineEntry{At: attempt.StartedAt, Type: TimelineStarted, Meta: json.RawMessage(`{}`)})
	for _, event := range events {
		entries = append(entries, TimelineEntry{At: event.ServerTime, Type: event.Type, Counted: event.Counted, Meta: event.Meta})
	}
	if attempt.SubmittedAt != nil {
		meta, err := json.Marshal(map[string]any{"reason": attempt.SubmitReason})
		if err != nil {
			return Attempt{}, nil, err
		}
		entries = append(entries, TimelineEntry{At: *attempt.SubmittedAt, Type: TimelineSubmitted, Meta: meta})
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].At.Before(entries[j].At) })
	return attempt, entries, nil
}

func requireReason(reason string) (string, error) {
	reason = strings.TrimSpace(reason)
	var fields fault.Fields
	fields.Check(reason != "", "reason", codeReason)
	fields.Text("reason", reason, false, config.MaxNoteLen)
	return reason, fields.Err()
}

func checkMinutes(minutes, minimum int) error {
	var fields fault.Fields
	if minutes < minimum || minutes > config.MaxExtendMinutes {
		fields.AddWith("minutes", fault.CodeOutOfRange, map[string]any{"min": minimum, "max": config.MaxExtendMinutes})
	}
	return fields.Err()
}

func (s *Service) proctor(ctx context.Context, actor access.Actor, attemptID uuid.UUID, reason, action, eventType string, change func(ctx context.Context, current Attempt) (Attempt, error)) (Attempt, error) {
	reason, err := requireReason(reason)
	if err != nil {
		return Attempt{}, err
	}
	if _, _, err := s.managedAttempt(ctx, actor, attemptID); err != nil {
		return Attempt{}, err
	}
	var updated Attempt
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		current, err := s.repo.LockAttempt(ctx, attemptID)
		if err != nil {
			return err
		}
		if updated, err = change(ctx, current); err != nil {
			return err
		}
		meta, err := json.Marshal(map[string]any{"reason": reason, "by": actor.UserID})
		if err != nil {
			return err
		}
		if err := s.repo.InsertEvent(ctx, attemptID, eventType, false, s.clock.Now(), meta); err != nil {
			return err
		}
		if updated.Open() {
			if err := s.scheduleAutoSubmit(ctx, updated); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, audit.Entry{
			Actor: actor, Action: action, Entity: auditEntity, EntityID: attemptID.String(), Reason: reason,
			Before: map[string]any{"status": current.Status, "deadline_at": current.DeadlineAt, "strikes": current.Strikes},
			After:  map[string]any{"status": updated.Status, "deadline_at": updated.DeadlineAt, "strikes": updated.Strikes},
		})
	})
	return updated, err
}

func (s *Service) requireAlive(ctx context.Context, current Attempt) error {
	if !current.Open() {
		return errAttemptClosed
	}
	q, err := s.repo.Settings(ctx, current.QuizID)
	if err != nil {
		return err
	}
	if !s.clock.Now().Before(s.dueAt(ctx, current, q)) {
		return errTimeUp
	}
	return nil
}

func (s *Service) Unlock(ctx context.Context, actor access.Actor, attemptID uuid.UUID, reason string, extraMinutes int) (Attempt, error) {
	if err := checkMinutes(extraMinutes, 0); err != nil {
		return Attempt{}, err
	}
	return s.proctor(ctx, actor, attemptID, reason, auditUnlock, EventUnlocked, func(ctx context.Context, current Attempt) (Attempt, error) {
		if err := s.requireAlive(ctx, current); err != nil {
			return Attempt{}, err
		}
		deadline := current.DeadlineAt.Add(time.Duration(extraMinutes) * time.Minute)
		if current.LockedAt != nil && !s.settings.Bool(ctx, setting.KeyTimerRunsWhenLocked) {
			deadline = deadline.Add(s.clock.Now().Sub(*current.LockedAt))
		}
		return s.repo.Unlock(ctx, attemptID, deadline)
	})
}

func (s *Service) Extend(ctx context.Context, actor access.Actor, attemptID uuid.UUID, reason string, minutes int) (Attempt, error) {
	if err := checkMinutes(minutes, 1); err != nil {
		return Attempt{}, err
	}
	return s.proctor(ctx, actor, attemptID, reason, auditExtend, EventExtended, func(ctx context.Context, current Attempt) (Attempt, error) {
		if err := s.requireAlive(ctx, current); err != nil {
			return Attempt{}, err
		}
		return s.repo.Extend(ctx, attemptID, current.DeadlineAt.Add(time.Duration(minutes)*time.Minute))
	})
}

func (s *Service) Reset(ctx context.Context, actor access.Actor, attemptID uuid.UUID, reason string) (Attempt, error) {
	return s.proctor(ctx, actor, attemptID, reason, auditReset, EventReset, func(ctx context.Context, current Attempt) (Attempt, error) {
		q, err := s.repo.Settings(ctx, current.QuizID)
		if err != nil {
			return Attempt{}, err
		}
		if err := s.locks.Writable(ctx, actor, q.ClassroomID); err != nil {
			return Attempt{}, err
		}
		return s.repo.Void(ctx, attemptID)
	})
}

func (s *Service) Essays(ctx context.Context, actor access.Actor, quizID uuid.UUID) ([]Essay, error) {
	if _, _, err := s.load(ctx, actor, quizID, true); err != nil {
		return nil, err
	}
	return s.repo.UngradedEssays(ctx, quizID)
}

func (s *Service) GradeEssay(ctx context.Context, actor access.Actor, answerID uuid.UUID, points float64) (Attempt, error) {
	answer, err := s.repo.Answer(ctx, answerID)
	if err != nil {
		return Attempt{}, err
	}
	_, q, err := s.managedAttempt(ctx, actor, answer.AttemptID)
	if err != nil {
		return Attempt{}, err
	}
	var updated Attempt
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.locks.Writable(ctx, actor, q.ClassroomID); err != nil {
			return err
		}
		attempt, err := s.repo.LockAttempt(ctx, answer.AttemptID)
		if err != nil {
			return err
		}
		if attempt.Status != AttemptSubmitted {
			return errNotSubmitted
		}
		item, err := s.repo.Item(ctx, attempt.ID, answer.ItemID)
		if err != nil {
			return err
		}
		if item.Snapshot.Type != typeEssay {
			return errNotEssay
		}
		var fields fault.Fields
		if points < 0 || points > float64(item.MaxPoints) {
			fields.AddWith("score", fault.CodeOutOfRange, map[string]any{"min": 0, "max": item.MaxPoints})
		}
		if err := fields.Err(); err != nil {
			return err
		}
		graded, err := s.repo.GradeAnswer(ctx, answerID, points, actor.UserID, s.clock.Now())
		if err != nil {
			return err
		}
		items, err := s.repo.Items(ctx, attempt.ID)
		if err != nil {
			return err
		}
		answers, err := s.repo.Answers(ctx, attempt.ID)
		if err != nil {
			return err
		}
		total, needsReview := score(items, answers)
		if err := s.repo.UpdateScore(ctx, attempt.ID, total, needsReview); err != nil {
			return err
		}
		attempt.Score, attempt.NeedsReview = &total, needsReview
		updated = attempt
		if !needsReview {
			if err := s.notifier.Notify(ctx, notification.Event{Topic: notification.TopicAttemptGrade, EntityID: attempt.ID, At: s.clock.Now()}); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, audit.Entry{
			Actor: actor, Action: auditGrade, Entity: auditAnswerID, EntityID: answerID.String(),
			Before: map[string]any{"score": answer.Score}, After: map[string]any{"score": graded.Score, "attempt_score": total},
		})
	})
	return updated, err
}

func (s *Service) AttemptFileAccess(ctx context.Context, actor access.Actor, file upload.File) (bool, error) {
	if actor.Role != access.RoleStudent {
		return false, nil
	}
	return s.repo.StudentHasFile(ctx, actor.UserID, file.ID)
}

func (s *Service) PurgeEvents(ctx context.Context) (int64, error) {
	days := s.settings.Int(ctx, setting.KeyRetentionExamLogDays)
	return s.repo.PurgeEvents(ctx, s.clock.Now().AddDate(0, 0, -days))
}

func (s *Service) GradeTarget(ctx context.Context, attemptID uuid.UUID, _ time.Time) (notification.Delivery, bool, error) {
	attempt, err := s.repo.Attempt(ctx, attemptID)
	if err != nil || attempt.Status != AttemptSubmitted || attempt.NeedsReview {
		return notification.Delivery{}, false, err
	}
	q, err := s.repo.Settings(ctx, attempt.QuizID)
	if err != nil || !q.ShowScore {
		return notification.Delivery{}, false, err
	}
	return notification.Delivery{
		Type: setting.EventGradeReleased, Recipients: []uuid.UUID{attempt.StudentID}, ClassroomID: &q.ClassroomID,
		Params: map[string]string{"title": q.Title},
	}, true, nil
}
