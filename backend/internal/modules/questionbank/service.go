package questionbank

import (
	"context"

	"github.com/google/uuid"

	"pjj/internal/modules/upload"
	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

type Teachers interface {
	TeachesSubject(ctx context.Context, teacherID, subjectID uuid.UUID) (bool, error)
}

type Uploads interface {
	Claim(ctx context.Context, actor access.Actor, purpose string, ids []uuid.UUID) ([]upload.File, error)
}

type Deps struct {
	Repo     *Repository
	DB       *database.DB
	Teachers Teachers
	Uploads  Uploads
	Clock    clock.Clock
}

type Service struct {
	repo     *Repository
	db       *database.DB
	teachers Teachers
	uploads  Uploads
	clock    clock.Clock
}

func NewService(d Deps) *Service {
	return &Service{repo: d.Repo, db: d.DB, teachers: d.Teachers, uploads: d.Uploads, clock: d.Clock}
}

func (s *Service) CanUseSubject(ctx context.Context, actor access.Actor, subjectID uuid.UUID) (bool, error) {
	switch actor.Role {
	case access.RoleAdmin:
		return true, nil
	case access.RoleTeacher:
		return s.teachers.TeachesSubject(ctx, actor.UserID, subjectID)
	default:
		return false, nil
	}
}

func (s *Service) requireSubject(ctx context.Context, actor access.Actor, subjectID uuid.UUID) error {
	allowed, err := s.CanUseSubject(ctx, actor, subjectID)
	if err != nil {
		return err
	}
	if !allowed {
		return fault.ErrForbidden
	}
	return nil
}

func (s *Service) List(ctx context.Context, actor access.Actor, subjectID uuid.UUID, filter Filter, page database.Page) ([]Question, error) {
	if err := s.requireSubject(ctx, actor, subjectID); err != nil {
		return nil, err
	}
	return s.repo.List(ctx, subjectID, filter, page)
}

func (s *Service) Tags(ctx context.Context, actor access.Actor, subjectID uuid.UUID) ([]string, error) {
	if err := s.requireSubject(ctx, actor, subjectID); err != nil {
		return nil, err
	}
	return s.repo.Tags(ctx, subjectID)
}

func (s *Service) Get(ctx context.Context, actor access.Actor, id uuid.UUID) (Question, error) {
	question, err := s.repo.Get(ctx, id)
	if err != nil {
		return Question{}, err
	}
	if err := s.requireSubject(ctx, actor, question.SubjectID); err != nil {
		return Question{}, fault.ErrNotFound
	}
	return question, nil
}

func (s *Service) editable(ctx context.Context, actor access.Actor, id uuid.UUID) (Question, error) {
	question, err := s.Get(ctx, actor, id)
	if err != nil {
		return Question{}, err
	}
	if actor.Role != access.RoleAdmin && question.OwnerID != actor.UserID {
		return Question{}, fault.ErrForbidden
	}
	return question, nil
}

func (s *Service) validate(in Input) (Input, error) {
	normalized, fields := normalize(in)
	return normalized, fields.Err()
}

func (s *Service) claimMedia(ctx context.Context, actor access.Actor, in Input) error {
	_, err := s.uploads.Claim(ctx, actor, upload.PurposeQuestion, in.fileIDs())
	return err
}

func (s *Service) Create(ctx context.Context, actor access.Actor, subjectID uuid.UUID, in Input) (Question, error) {
	if err := s.requireSubject(ctx, actor, subjectID); err != nil {
		return Question{}, err
	}
	in, err := s.validate(in)
	if err != nil {
		return Question{}, err
	}
	var id uuid.UUID
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.claimMedia(ctx, actor, in); err != nil {
			return err
		}
		id, err = s.repo.Create(ctx, subjectID, actor.UserID, in)
		return err
	})
	if err != nil {
		return Question{}, err
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) Update(ctx context.Context, actor access.Actor, id uuid.UUID, in Input) (Question, error) {
	if _, err := s.editable(ctx, actor, id); err != nil {
		return Question{}, err
	}
	in, err := s.validate(in)
	if err != nil {
		return Question{}, err
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.claimMedia(ctx, actor, in); err != nil {
			return err
		}
		return s.repo.Update(ctx, id, in, s.clock.Now())
	})
	if err != nil {
		return Question{}, err
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) Delete(ctx context.Context, actor access.Actor, id uuid.UUID) error {
	if _, err := s.editable(ctx, actor, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id, s.clock.Now())
}

func (s *Service) Import(ctx context.Context, actor access.Actor, subjectID uuid.UUID, text string, commit bool) (ImportResult, error) {
	if err := s.requireSubject(ctx, actor, subjectID); err != nil {
		return ImportResult{}, err
	}
	return s.saveImport(ctx, actor, subjectID, Parse(text), commit)
}

func (s *Service) ImportSheet(ctx context.Context, actor access.Actor, subjectID uuid.UUID, data []byte, commit bool) (ImportResult, error) {
	if err := s.requireSubject(ctx, actor, subjectID); err != nil {
		return ImportResult{}, err
	}
	result, err := ParseSheet(data)
	if err != nil {
		return ImportResult{}, err
	}
	return s.saveImport(ctx, actor, subjectID, result, commit)
}

func (s *Service) saveImport(ctx context.Context, actor access.Actor, subjectID uuid.UUID, result ImportResult, commit bool) (ImportResult, error) {
	if !commit || len(result.Issues) > 0 {
		return result, nil
	}
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		for _, in := range result.Questions {
			if _, err := s.repo.Create(ctx, subjectID, actor.UserID, in); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return ImportResult{}, err
	}
	result.Saved = len(result.Questions)
	return result, nil
}

func (s *Service) Template(ctx context.Context, actor access.Actor, subjectID uuid.UUID, format string) (SheetFile, error) {
	if err := s.requireSubject(ctx, actor, subjectID); err != nil {
		return SheetFile{}, err
	}
	return writeSheet(format, templateFileKey, [][]string{sheetHeader()})
}

func (s *Service) Export(ctx context.Context, actor access.Actor, subjectID uuid.UUID, filter Filter, format string) (SheetFile, error) {
	if err := s.requireSubject(ctx, actor, subjectID); err != nil {
		return SheetFile{}, err
	}
	questions, err := s.repo.All(ctx, subjectID, filter, config.MaxExportQuestions)
	if err != nil {
		return SheetFile{}, err
	}
	if len(questions) > config.MaxExportQuestions {
		return SheetFile{}, errExportTooMany.WithParam("max", config.MaxExportQuestions)
	}
	rows := make([][]string, 0, len(questions)+1)
	rows = append(rows, sheetHeader())
	for _, question := range questions {
		rows = append(rows, sheetRow(question))
	}
	return writeSheet(format, exportFileKey, rows)
}

func (s *Service) Select(ctx context.Context, subjectID uuid.UUID, ids []uuid.UUID) ([]Question, error) {
	found, err := s.repo.ByIDs(ctx, subjectID, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[uuid.UUID]Question, len(found))
	for _, question := range found {
		byID[question.ID] = question
	}
	out := make([]Question, 0, len(ids))
	for _, id := range ids {
		if question, ok := byID[id]; ok {
			out = append(out, question)
		}
	}
	return out, nil
}

func (s *Service) Pool(ctx context.Context, subjectID uuid.UUID, difficulty string, tags []string) ([]uuid.UUID, error) {
	return s.repo.Pool(ctx, subjectID, difficulty, tags)
}

func (s *Service) StaffFileAccess(ctx context.Context, actor access.Actor, file upload.File) (bool, error) {
	if actor.Role == access.RoleStudent {
		return false, nil
	}
	subjects, err := s.repo.SubjectsForFile(ctx, file.ID)
	if err != nil {
		return false, err
	}
	for _, subjectID := range subjects {
		allowed, err := s.CanUseSubject(ctx, actor, subjectID)
		if err != nil || allowed {
			return allowed, err
		}
	}
	return false, nil
}
