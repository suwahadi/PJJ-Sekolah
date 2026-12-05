package assignment

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"

	"pjj/internal/modules/audit"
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

type Settings interface {
	Int(ctx context.Context, key string) int
	Strings(ctx context.Context, key string) []string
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
	Uploads    Uploads
	Settings   Settings
	Audit      Auditor
	Clock      clock.Clock
}

type Service struct {
	notifier   Notifier
	locks      Locks
	repo       *Repository
	db         *database.DB
	classrooms Classrooms
	uploads    Uploads
	settings   Settings
	audit      Auditor
	clock      clock.Clock
}

func NewService(d Deps) *Service {
	return &Service{
		locks: d.Locks, notifier: d.Notifier,
		repo: d.Repo, db: d.DB, classrooms: d.Classrooms, uploads: d.Uploads, settings: d.Settings, audit: d.Audit,
		clock: d.Clock,
	}
}

func (s *Service) List(ctx context.Context, actor access.Actor, classroomID uuid.UUID) ([]Assignment, error) {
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

func (s *Service) load(ctx context.Context, actor access.Actor, id uuid.UUID) (Assignment, classroom.Membership, error) {
	item, err := s.repo.Get(ctx, id)
	if err != nil {
		return Assignment{}, classroom.Membership{}, err
	}
	membership, err := s.classrooms.Access(ctx, actor, item.ClassroomID)
	if err != nil {
		return Assignment{}, classroom.Membership{}, err
	}
	if !membership.CanManage() && !item.VisibleAt(s.clock.Now()) {
		return Assignment{}, classroom.Membership{}, fault.ErrNotFound
	}
	return item, membership, nil
}

func (s *Service) loadManaged(ctx context.Context, actor access.Actor, id uuid.UUID) (Assignment, error) {
	item, membership, err := s.load(ctx, actor, id)
	if err != nil {
		return Assignment{}, err
	}
	if !membership.CanManage() {
		return Assignment{}, fault.ErrForbidden
	}
	return item, nil
}

func (s *Service) Get(ctx context.Context, actor access.Actor, id uuid.UUID) (Assignment, error) {
	item, membership, err := s.load(ctx, actor, id)
	if err != nil {
		return Assignment{}, err
	}
	if membership.IsStudent {
		current, err := s.repo.Current(ctx, id, actor.UserID)
		if err != nil {
			return Assignment{}, err
		}
		if current != nil {
			item.MySubmissionID, item.MySubmissionLate, item.MyScore = &current.ID, &current.IsLate, current.Score
		}
	}
	item.Attachments, err = s.repo.Attachments(ctx, id)
	return item, err
}

func normalizeType(raw string) string {
	ext := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(raw)), ".")
	if ext == "jpeg" {
		return "jpg"
	}
	return ext
}

func (s *Service) maxFileMB(ctx context.Context) int {
	return max(s.settings.Int(ctx, setting.KeyMaxMBDocument), s.settings.Int(ctx, setting.KeyMaxMBImage), s.settings.Int(ctx, setting.KeyMaxMBAudio))
}

func (s *Service) normalize(ctx context.Context, in Input) (Input, error) {
	in.Title = strings.TrimSpace(in.Title)
	var fields fault.Fields
	fields.Text("title", in.Title, true, config.MaxNameLen)
	fields.Text("instructions", in.Instructions, false, config.MaxRichTextLen)
	fields.Check(!in.DueAt.IsZero(), "due_at", fault.CodeRequired)
	if in.MaxScore < 1 || in.MaxScore > config.MaxAssignmentScore {
		fields.AddWith("max_score", fault.CodeOutOfRange, map[string]any{"min": 1, "max": config.MaxAssignmentScore})
	}
	fields.Check(in.SubmissionType == TypeFile || in.SubmissionType == TypeText || in.SubmissionType == TypeBoth, "submission_type", codeSubmissionType)
	fields.Check(in.Status == StatusDraft || in.Status == StatusPublished, "status", codeStatus)
	global := s.settings.Strings(ctx, setting.KeyAllowedTypes)
	types := make([]string, 0, len(in.AllowedTypes))
	for _, raw := range in.AllowedTypes {
		ext := normalizeType(raw)
		if !slices.Contains(global, ext) {
			fields.AddWith("allowed_types", codeAllowedType, map[string]any{"type": raw})
			continue
		}
		if !slices.Contains(types, ext) {
			types = append(types, ext)
		}
	}
	in.AllowedTypes = types
	capMB := s.maxFileMB(ctx)
	if in.MaxFileMB == nil {
		def := s.settings.Int(ctx, setting.KeyMaxMBDocument)
		in.MaxFileMB = &def
	}
	if *in.MaxFileMB < 1 || *in.MaxFileMB > capMB {
		fields.AddWith("max_file_mb", fault.CodeOutOfRange, map[string]any{"min": 1, "max": capMB})
	}
	capFiles := s.settings.Int(ctx, setting.KeyMaxFilesPerSubmission)
	if in.MaxFiles == nil {
		in.MaxFiles = &capFiles
	}
	if *in.MaxFiles < 1 || *in.MaxFiles > capFiles {
		fields.AddWith("max_files", fault.CodeOutOfRange, map[string]any{"min": 1, "max": capFiles})
	}
	if len(in.AttachmentIDs) > config.MaxAttachments {
		fields.AddWith("attachment_ids", fault.CodeOutOfRange, map[string]any{"min": 0, "max": config.MaxAttachments})
	}
	if err := fields.Err(); err != nil {
		return in, err
	}
	in.DueAt = in.DueAt.UTC()
	if in.Status == StatusPublished && in.PublishAt == nil {
		now := s.clock.Now()
		in.PublishAt = &now
	}
	if in.Status == StatusDraft {
		in.PublishAt = nil
	}
	return in, nil
}

func (s *Service) Create(ctx context.Context, actor access.Actor, classroomID uuid.UUID, in Input) (Assignment, error) {
	membership, err := s.classrooms.Access(ctx, actor, classroomID)
	if err != nil {
		return Assignment{}, err
	}
	if !membership.CanManage() {
		return Assignment{}, fault.ErrForbidden
	}
	in, err = s.normalize(ctx, in)
	if err != nil {
		return Assignment{}, err
	}
	var id uuid.UUID
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		created, err := s.repo.Create(ctx, query.CreateAssignmentParams{
			ClassroomID: classroomID, Title: in.Title, Instructions: in.Instructions, DueAt: in.DueAt,
			MaxScore: int32(in.MaxScore), SubmissionType: in.SubmissionType, AllowedTypes: in.AllowedTypes,
			MaxFileMb: int32(*in.MaxFileMB), MaxFiles: int32(*in.MaxFiles), AllowLate: in.AllowLate, Status: in.Status,
			PublishAt: in.PublishAt, CreatedBy: actor.UserID,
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
		return Assignment{}, err
	}
	return s.Get(ctx, actor, id)
}

func (s *Service) attach(ctx context.Context, actor access.Actor, id uuid.UUID, ids []uuid.UUID) error {
	files, err := s.uploads.Claim(ctx, actor, upload.PurposeAssignment, ids)
	if err != nil {
		return err
	}
	return s.repo.ReplaceAttachments(ctx, id, files)
}

func (s *Service) Update(ctx context.Context, actor access.Actor, id uuid.UUID, in Input) (Assignment, error) {
	if _, err := s.loadManaged(ctx, actor, id); err != nil {
		return Assignment{}, err
	}
	in, err := s.normalize(ctx, in)
	if err != nil {
		return Assignment{}, err
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Update(ctx, query.UpdateAssignmentParams{
			ID: id, Title: in.Title, Instructions: in.Instructions, DueAt: in.DueAt, MaxScore: int32(in.MaxScore),
			SubmissionType: in.SubmissionType, AllowedTypes: in.AllowedTypes, MaxFileMb: int32(*in.MaxFileMB),
			MaxFiles: int32(*in.MaxFiles), AllowLate: in.AllowLate, Status: in.Status, PublishAt: in.PublishAt,
			UpdatedAt: s.clock.Now(),
		}); err != nil {
			return err
		}
		if err := s.attach(ctx, actor, id, in.AttachmentIDs); err != nil {
			return err
		}
		return s.announce(ctx, id, in)
	})
	if err != nil {
		return Assignment{}, err
	}
	return s.Get(ctx, actor, id)
}

func (s *Service) Delete(ctx context.Context, actor access.Actor, id uuid.UUID) error {
	if _, err := s.loadManaged(ctx, actor, id); err != nil {
		return err
	}
	deleted, err := s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}
	if !deleted {
		return errHasSubmissions
	}
	return nil
}

func (s *Service) withFiles(ctx context.Context, submission Submission) (Submission, error) {
	files, err := s.repo.SubmissionFiles(ctx, submission.ID)
	submission.Files = files
	return submission, err
}

func fileAllowed(item Assignment, file upload.File) bool {
	if len(item.AllowedTypes) == 0 || slices.Contains(item.AllowedTypes, file.Extension) {
		return true
	}
	return upload.IsImageExtension(file.Extension) && slices.ContainsFunc(item.AllowedTypes, upload.IsImageExtension)
}

func validateSubmission(item Assignment, in SubmitInput) (*string, error) {
	var fields fault.Fields
	text := strings.TrimSpace(in.Text)
	switch {
	case item.acceptsText():
		fields.Text("text", text, item.SubmissionType == TypeText || item.SubmissionType == TypeBoth, config.MaxRichTextLen)
	case text != "":
		fields.Add("text", fault.CodeInvalidValue)
	}
	switch {
	case !item.acceptsFiles() && len(in.FileIDs) > 0:
		fields.Add("file_ids", fault.CodeInvalidValue)
	case item.acceptsFiles() && len(in.FileIDs) == 0:
		fields.Add("file_ids", fault.CodeRequired)
	case len(in.FileIDs) > item.MaxFiles:
		fields.AddWith("file_ids", fault.CodeOutOfRange, map[string]any{"min": 1, "max": item.MaxFiles})
	}
	if err := fields.Err(); err != nil {
		return nil, err
	}
	if text == "" {
		return nil, nil
	}
	return &text, nil
}

func validateFiles(item Assignment, files []upload.File) error {
	var fields fault.Fields
	limit := int64(item.MaxFileMB) << 20
	for _, file := range files {
		if !fileAllowed(item, file) {
			fields.AddWith("file_ids", codeFileType, map[string]any{"name": file.OriginalName, "types": strings.Join(item.AllowedTypes, ", ")})
		}
		if file.Size > limit {
			fields.AddWith("file_ids", codeFileSize, map[string]any{"name": file.OriginalName, "max": item.MaxFileMB})
		}
	}
	return fields.Err()
}

func (s *Service) Submit(ctx context.Context, actor access.Actor, id uuid.UUID, in SubmitInput) (Submission, error) {
	item, membership, err := s.load(ctx, actor, id)
	if err != nil {
		return Submission{}, err
	}
	if !membership.IsStudent {
		return Submission{}, fault.ErrForbidden
	}
	replay, err := s.repo.ByIdempotencyKey(ctx, actor.UserID, in.IdempotencyKey)
	if err != nil {
		return Submission{}, err
	}
	if replay != nil {
		if replay.AssignmentID != id {
			return Submission{}, errKeyReused
		}
		return s.withFiles(ctx, *replay)
	}
	text, err := validateSubmission(item, in)
	if err != nil {
		return Submission{}, err
	}
	now := s.clock.Now()
	late := now.After(item.DueAt)
	var created Submission
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.LockSlot(ctx, id, actor.UserID); err != nil {
			return err
		}
		replay, err := s.repo.ByIdempotencyKey(ctx, actor.UserID, in.IdempotencyKey)
		if err != nil {
			return err
		}
		if replay != nil {
			if replay.AssignmentID != id {
				return errKeyReused
			}
			created, err = s.withFiles(ctx, *replay)
			return err
		}
		current, err := s.repo.Current(ctx, id, actor.UserID)
		if err != nil {
			return err
		}
		switch {
		case late && (!item.AllowLate || current != nil):
			return errClosed
		case current != nil && current.GradedAt != nil:
			return errAlreadyGraded
		}
		files, err := s.uploads.Claim(ctx, actor, upload.PurposeSubmission, in.FileIDs)
		if err != nil {
			return err
		}
		if err := validateFiles(item, files); err != nil {
			return err
		}
		version := 1
		if current != nil {
			version = current.Version + 1
			retired, err := s.repo.Retire(ctx, id, actor.UserID)
			if err != nil {
				return err
			}
			if !retired {
				return errAlreadyGraded
			}
		}
		created, err = s.repo.CreateSubmission(ctx, query.CreateSubmissionParams{
			AssignmentID: id, StudentID: actor.UserID, Version: int32(version), TextBody: text, IsLate: late,
			SubmittedAt: now, IdempotencyKey: in.IdempotencyKey,
		}, files)
		return err
	})
	if fault.HasCode(err, fault.ErrConflict.Code) {
		if replay, findErr := s.repo.ByIdempotencyKey(ctx, actor.UserID, in.IdempotencyKey); findErr == nil && replay != nil {
			if replay.AssignmentID != id {
				return Submission{}, errKeyReused
			}
			return s.withFiles(ctx, *replay)
		}
	}
	return created, err
}

func (s *Service) History(ctx context.Context, actor access.Actor, id uuid.UUID, studentID *uuid.UUID) ([]Submission, error) {
	_, membership, err := s.load(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	target := actor.UserID
	if membership.CanManage() {
		if studentID == nil {
			return nil, fault.New(fault.Invalid, fault.CodeValidation).WithField("student_id", fault.CodeRequired)
		}
		target = *studentID
	} else if !membership.IsStudent {
		return nil, fault.ErrForbidden
	}
	items, err := s.repo.History(ctx, id, target)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i], err = s.withFiles(ctx, items[i]); err != nil {
			return nil, err
		}
	}
	return items, nil
}

func (s *Service) Submission(ctx context.Context, actor access.Actor, id uuid.UUID) (Submission, error) {
	submission, err := s.repo.Submission(ctx, id)
	if err != nil {
		return Submission{}, err
	}
	if submission.StudentID != actor.UserID {
		if _, err := s.loadManaged(ctx, actor, submission.AssignmentID); err != nil {
			return Submission{}, fault.ErrNotFound
		}
	}
	return s.withFiles(ctx, submission)
}

func (s *Service) Roster(ctx context.Context, actor access.Actor, id uuid.UUID) ([]RosterEntry, error) {
	item, err := s.loadManaged(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	_, members, err := s.classrooms.Members(ctx, actor, item.ClassroomID)
	if err != nil {
		return nil, err
	}
	current, err := s.repo.CurrentSubmissions(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]RosterEntry, len(members))
	for i, member := range members {
		out[i] = RosterEntry{StudentID: member.ID, StudentName: member.FullName}
		if submission, ok := current[member.ID]; ok {
			out[i].Submission = &submission
		}
	}
	return out, nil
}

func (s *Service) Grade(ctx context.Context, actor access.Actor, submissionID uuid.UUID, in GradeInput) (GradeResult, error) {
	before, err := s.repo.Submission(ctx, submissionID)
	if err != nil {
		return GradeResult{}, err
	}
	item, err := s.loadManaged(ctx, actor, before.AssignmentID)
	if err != nil {
		return GradeResult{}, err
	}
	if !before.IsCurrent {
		return GradeResult{}, errNotCurrent
	}
	in.Feedback = strings.TrimSpace(in.Feedback)
	var fields fault.Fields
	if in.Score < 0 || in.Score > float64(item.MaxScore) {
		fields.AddWith("score", fault.CodeOutOfRange, map[string]any{"min": 0, "max": item.MaxScore})
	}
	fields.Text("feedback", in.Feedback, false, config.MaxFeedbackLen)
	if err := fields.Err(); err != nil {
		return GradeResult{}, err
	}
	var graded Submission
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.locks.Writable(ctx, actor, item.ClassroomID); err != nil {
			return err
		}
		graded, err = s.repo.Grade(ctx, submissionID, in, s.clock.Now(), actor.UserID)
		if err != nil {
			return err
		}
		if err := s.notifier.Notify(ctx, notification.Event{Topic: notification.TopicSubmissionGrade, EntityID: submissionID, At: s.clock.Now()}); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			Actor: actor, Action: auditGrade, Entity: auditEntity, EntityID: submissionID.String(),
			Before: map[string]any{"score": before.Score, "feedback": before.Feedback},
			After:  map[string]any{"score": graded.Score, "feedback": graded.Feedback},
		})
	})
	if err != nil {
		return GradeResult{}, err
	}
	roster, err := s.Roster(ctx, actor, item.ID)
	if err != nil {
		return GradeResult{}, err
	}
	return GradeResult{Submission: graded, NextSubmissionID: nextUngraded(roster, graded.StudentID)}, nil
}

func nextUngraded(roster []RosterEntry, after uuid.UUID) *uuid.UUID {
	start := slices.IndexFunc(roster, func(e RosterEntry) bool { return e.StudentID == after })
	for step := 1; step <= len(roster); step++ {
		entry := roster[(start+step+len(roster))%len(roster)]
		if entry.StudentID != after && entry.Submission != nil && entry.Submission.GradedAt == nil {
			return &entry.Submission.ID
		}
	}
	return nil
}

func (s *Service) Duplicates(ctx context.Context, actor access.Actor, id uuid.UUID) ([]Duplicate, error) {
	if _, err := s.loadManaged(ctx, actor, id); err != nil {
		return nil, err
	}
	return s.repo.Duplicates(ctx, id)
}

func (s *Service) AttachmentAccess(ctx context.Context, actor access.Actor, file upload.File) (bool, error) {
	items, err := s.repo.ForFile(ctx, file.ID)
	if err != nil {
		return false, err
	}
	now := s.clock.Now()
	for _, item := range items {
		membership, err := s.classrooms.Access(ctx, actor, item.ClassroomID)
		if fault.HasCode(err, fault.ErrNotFound.Code) {
			continue
		}
		if err != nil {
			return false, err
		}
		if membership.CanManage() || item.VisibleAt(now) {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) SubmissionAccess(ctx context.Context, actor access.Actor, file upload.File) (bool, error) {
	submissions, err := s.repo.SubmissionsForFile(ctx, file.ID)
	if err != nil {
		return false, err
	}
	for _, submission := range submissions {
		if submission.StudentID == actor.UserID {
			return true, nil
		}
		item, err := s.repo.Get(ctx, submission.AssignmentID)
		if err != nil {
			return false, err
		}
		membership, err := s.classrooms.Access(ctx, actor, item.ClassroomID)
		if fault.HasCode(err, fault.ErrNotFound.Code) {
			continue
		}
		if err != nil {
			return false, err
		}
		if membership.CanManage() {
			return true, nil
		}
	}
	return false, nil
}
