package quiz

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/audit"
	"pjj/internal/modules/classroom"
	"pjj/internal/modules/notification"
	"pjj/internal/modules/questionbank"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/cache"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/jobs"
)

type Classrooms interface {
	Access(ctx context.Context, actor access.Actor, classroomID uuid.UUID) (classroom.Membership, error)
}

type Questions interface {
	Select(ctx context.Context, subjectID uuid.UUID, ids []uuid.UUID) ([]questionbank.Question, error)
	Pool(ctx context.Context, subjectID uuid.UUID, difficulty string, tags []string) ([]uuid.UUID, error)
}

type Settings interface {
	Int(ctx context.Context, key string) int
	Bool(ctx context.Context, key string) bool
}

type Limiter interface {
	Hit(ctx context.Context, key string, limit int64, window time.Duration) (cache.Decision, error)
}

type Locks interface {
	Writable(ctx context.Context, actor access.Actor, classroomID uuid.UUID) error
}

type Auditor interface {
	Record(ctx context.Context, entry audit.Entry) error
}

type Notifier interface {
	Notify(ctx context.Context, e notification.Event) error
}

type Deps struct {
	Notifier   Notifier
	Locks      Locks
	Repo       *Repository
	DB         *database.DB
	Classrooms Classrooms
	Questions  Questions
	Settings   Settings
	Limiter    Limiter
	Audit      Auditor
	Jobs       jobs.Enqueuer
	Clock      clock.Clock
}

type Service struct {
	notifier   Notifier
	locks      Locks
	repo       *Repository
	db         *database.DB
	classrooms Classrooms
	questions  Questions
	settings   Settings
	limiter    Limiter
	audit      Auditor
	jobs       jobs.Enqueuer
	clock      clock.Clock
}

func NewService(d Deps) *Service {
	return &Service{
		locks: d.Locks, notifier: d.Notifier,
		repo: d.Repo, db: d.DB, classrooms: d.Classrooms, questions: d.Questions, settings: d.Settings, limiter: d.Limiter,
		audit: d.Audit, jobs: d.Jobs, clock: d.Clock,
	}
}

func (s *Service) membership(ctx context.Context, actor access.Actor, classroomID uuid.UUID, manage bool) (classroom.Membership, error) {
	membership, err := s.classrooms.Access(ctx, actor, classroomID)
	if err != nil {
		return classroom.Membership{}, err
	}
	if manage && !membership.CanManage() {
		return classroom.Membership{}, fault.ErrForbidden
	}
	return membership, nil
}

func (s *Service) List(ctx context.Context, actor access.Actor, classroomID uuid.UUID) ([]Quiz, error) {
	membership, err := s.membership(ctx, actor, classroomID, false)
	if err != nil {
		return nil, err
	}
	var viewer *uuid.UUID
	if membership.IsStudent {
		viewer = &actor.UserID
	}
	return s.repo.List(ctx, classroomID, viewer, !membership.CanManage())
}

func (s *Service) load(ctx context.Context, actor access.Actor, id uuid.UUID, manage bool) (Quiz, classroom.Membership, error) {
	item, err := s.repo.Get(ctx, id)
	if err != nil {
		return Quiz{}, classroom.Membership{}, err
	}
	membership, err := s.membership(ctx, actor, item.ClassroomID, manage)
	if err != nil {
		return Quiz{}, classroom.Membership{}, err
	}
	if !membership.CanManage() && item.Status != StatusPublished {
		return Quiz{}, classroom.Membership{}, fault.ErrNotFound
	}
	return item, membership, nil
}

func (s *Service) Get(ctx context.Context, actor access.Actor, id uuid.UUID) (Quiz, error) {
	item, membership, err := s.load(ctx, actor, id, false)
	if err != nil {
		return Quiz{}, err
	}
	if !membership.IsStudent {
		return item, nil
	}
	item.QuestionIDs = nil
	if item.MyAttemptCount, err = s.repo.StudentAttemptCount(ctx, id, actor.UserID); err != nil {
		return Quiz{}, err
	}
	open, err := s.repo.OpenAttempt(ctx, id, actor.UserID)
	if err != nil {
		return Quiz{}, err
	}
	if open != nil {
		item.OpenAttemptID = &open.ID
	}
	return item, nil
}

func (s *Service) antiCheat(ctx context.Context, in AntiCheatInput) (AntiCheat, error) {
	out := AntiCheat{
		ViolationLimit:    s.settings.Int(ctx, setting.KeyViolationLimit),
		RequireFullscreen: s.settings.Bool(ctx, setting.KeyRequireFullscreen),
		Watermark:         s.settings.Bool(ctx, setting.KeyWatermark),
		BlockCopy:         s.settings.Bool(ctx, setting.KeyBlockCopy),
		CountDevtools:     s.settings.Bool(ctx, setting.KeyCountDevtools),
	}
	if in.ViolationLimit != nil {
		out.ViolationLimit = *in.ViolationLimit
	}
	if in.RequireFullscreen != nil {
		out.RequireFullscreen = *in.RequireFullscreen
	}
	if in.Watermark != nil {
		out.Watermark = *in.Watermark
	}
	if in.BlockCopy != nil {
		out.BlockCopy = *in.BlockCopy
	}
	if in.CountDevtools != nil {
		out.CountDevtools = *in.CountDevtools
	}
	var fields fault.Fields
	if out.ViolationLimit < 1 || out.ViolationLimit > config.MaxViolationLimit {
		fields.AddWith("anti_cheat.violation_limit", fault.CodeOutOfRange, map[string]any{"min": 1, "max": config.MaxViolationLimit})
	}
	return out, fields.Err()
}

func (s *Service) normalize(ctx context.Context, subjectID uuid.UUID, in Input) (Input, AntiCheat, error) {
	in.Title = strings.TrimSpace(in.Title)
	var fields fault.Fields
	fields.Text("title", in.Title, true, config.MaxNameLen)
	fields.Text("instructions", in.Instructions, false, config.MaxRichTextLen)
	fields.Check(!in.OpensAt.IsZero() && in.ClosesAt.After(in.OpensAt), "closes_at", codeWindow)
	if in.DurationMinutes < 1 || in.DurationMinutes > config.MaxQuizMinutes {
		fields.AddWith("duration_minutes", fault.CodeOutOfRange, map[string]any{"min": 1, "max": config.MaxQuizMinutes})
	}
	if in.MaxAttempts < 1 || in.MaxAttempts > config.MaxQuizAttempts {
		fields.AddWith("max_attempts", fault.CodeOutOfRange, map[string]any{"min": 1, "max": config.MaxQuizAttempts})
	}
	fields.Check(in.Status == StatusDraft || in.Status == StatusPublished, "status", codeStatus)
	switch in.SelectionMode {
	case SelectionManual:
		in.PackageRules = nil
		s.checkManual(ctx, subjectID, &in, &fields)
	case SelectionPackage:
		in.QuestionIDs = nil
		s.checkPackage(ctx, subjectID, &in, &fields)
	default:
		fields.Add("selection_mode", codeSelection)
	}
	anti, err := s.antiCheat(ctx, in.AntiCheat)
	if err != nil {
		return in, anti, err
	}
	if err := fields.Err(); err != nil {
		return in, anti, err
	}
	in.OpensAt, in.ClosesAt = in.OpensAt.UTC(), in.ClosesAt.UTC()
	return in, anti, nil
}

func (s *Service) checkManual(ctx context.Context, subjectID uuid.UUID, in *Input, fields *fault.Fields) {
	unique := make([]uuid.UUID, 0, len(in.QuestionIDs))
	for _, id := range in.QuestionIDs {
		if !slices.Contains(unique, id) {
			unique = append(unique, id)
		}
	}
	in.QuestionIDs = unique
	if len(unique) == 0 || len(unique) > config.MaxQuizQuestions {
		fields.AddWith("question_ids", codeQuestions, map[string]any{"max": config.MaxQuizQuestions})
		return
	}
	found, err := s.questions.Select(ctx, subjectID, unique)
	if err != nil || len(found) != len(unique) {
		fields.Add("question_ids", codeQuestionValue)
	}
}

func (s *Service) checkPackage(ctx context.Context, subjectID uuid.UUID, in *Input, fields *fault.Fields) {
	if len(in.PackageRules) == 0 || len(in.PackageRules) > config.MaxPackageRules {
		fields.AddWith("package_rules", codeQuestions, map[string]any{"max": config.MaxPackageRules})
		return
	}
	total := 0
	for i, rule := range in.PackageRules {
		rule.Difficulty = strings.TrimSpace(rule.Difficulty)
		tags := make([]string, 0, len(rule.Tags))
		for _, tag := range rule.Tags {
			if tag = strings.ToLower(strings.TrimSpace(tag)); tag != "" {
				tags = append(tags, tag)
			}
		}
		rule.Tags = tags
		in.PackageRules[i] = rule
		if !questionbank.ValidDifficulty(rule.Difficulty) || rule.Count < 1 {
			fields.Add("package_rules", codeRule)
			return
		}
		total += rule.Count
		pool, err := s.questions.Pool(ctx, subjectID, rule.Difficulty, rule.Tags)
		if err != nil || len(pool) < rule.Count {
			fields.AddWith("package_rules", errPoolInsufficient.Code, map[string]any{"available": len(pool), "requested": rule.Count})
			return
		}
	}
	if total > config.MaxQuizQuestions {
		fields.AddWith("package_rules", codeQuestions, map[string]any{"max": config.MaxQuizQuestions})
	}
}

func (s *Service) Create(ctx context.Context, actor access.Actor, classroomID uuid.UUID, in Input) (Quiz, error) {
	membership, err := s.membership(ctx, actor, classroomID, true)
	if err != nil {
		return Quiz{}, err
	}
	in, anti, err := s.normalize(ctx, membership.Classroom.SubjectID, in)
	if err != nil {
		return Quiz{}, err
	}
	var id uuid.UUID
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		id, err = s.repo.Create(ctx, classroomID, actor.UserID, in, anti)
		return err
	})
	if err != nil {
		return Quiz{}, err
	}
	return s.repo.Get(ctx, id)
}

func sameSelection(current Quiz, in Input) bool {
	if current.SelectionMode != in.SelectionMode || !slices.Equal(current.QuestionIDs, in.QuestionIDs) || len(current.PackageRules) != len(in.PackageRules) {
		return false
	}
	for i, rule := range current.PackageRules {
		next := in.PackageRules[i]
		if rule.Difficulty != next.Difficulty || rule.Count != next.Count || !slices.Equal(rule.Tags, next.Tags) {
			return false
		}
	}
	return true
}

func (s *Service) Update(ctx context.Context, actor access.Actor, id uuid.UUID, in Input) (Quiz, error) {
	current, membership, err := s.load(ctx, actor, id, true)
	if err != nil {
		return Quiz{}, err
	}
	in, anti, err := s.normalize(ctx, membership.Classroom.SubjectID, in)
	if err != nil {
		return Quiz{}, err
	}
	attempts, err := s.repo.AttemptCount(ctx, id)
	if err != nil {
		return Quiz{}, err
	}
	unchanged := sameSelection(current, in)
	if attempts > 0 && !unchanged {
		return Quiz{}, errHasAttempts
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		return s.repo.Update(ctx, id, in, anti, s.clock.Now(), !unchanged)
	})
	if err != nil {
		return Quiz{}, err
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) Delete(ctx context.Context, actor access.Actor, id uuid.UUID) error {
	if _, _, err := s.load(ctx, actor, id, true); err != nil {
		return err
	}
	deleted, err := s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}
	if !deleted {
		return errHasAttempts
	}
	return nil
}
