package classroom

import (
	"context"

	"github.com/google/uuid"

	"pjj/internal/modules/setting"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

type Academic interface {
	ActiveSemesterID(ctx context.Context) (uuid.UUID, error)
	SemesterYearID(ctx context.Context, semesterID uuid.UUID) (uuid.UUID, error)
	ClassYearID(ctx context.Context, classID uuid.UUID) (uuid.UUID, error)
	EnsureSubject(ctx context.Context, id uuid.UUID) error
	PromoteStudents(ctx context.Context, fromClassID, toClassID uuid.UUID) (int, error)
}

type TeacherDirectory interface {
	IsActiveTeacher(ctx context.Context, id uuid.UUID) (bool, error)
}

type Settings interface {
	Weights(ctx context.Context, key string) setting.Weights
}

type Deps struct {
	Repo     *Repository
	DB       *database.DB
	Academic Academic
	Teachers TeacherDirectory
	Settings Settings
	Clock    clock.Clock
}

type Service struct {
	repo     *Repository
	db       *database.DB
	academic Academic
	teachers TeacherDirectory
	settings Settings
	clock    clock.Clock
}

func NewService(d Deps) *Service {
	return &Service{repo: d.Repo, db: d.DB, academic: d.Academic, teachers: d.Teachers, settings: d.Settings, clock: d.Clock}
}

func invalid(field, code string) error {
	return fault.New(fault.Invalid, fault.CodeValidation).WithField(field, code)
}

func (s *Service) List(ctx context.Context, filter Filter) ([]Assignment, error) {
	semesterID := filter.SemesterID
	if semesterID == nil {
		active, err := s.academic.ActiveSemesterID(ctx)
		if err != nil {
			return nil, err
		}
		semesterID = &active
	}
	return s.repo.List(ctx, *semesterID, filter)
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (Assignment, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) checkTeacher(ctx context.Context, teacherID uuid.UUID) error {
	ok, err := s.teachers.IsActiveTeacher(ctx, teacherID)
	if err != nil {
		return err
	}
	if !ok {
		return invalid("teacher_id", codeTeacherInvalid)
	}
	return nil
}

func (s *Service) Create(ctx context.Context, in AssignmentInput) (Assignment, error) {
	semesterYear, err := s.academic.SemesterYearID(ctx, in.SemesterID)
	if err != nil {
		return Assignment{}, invalid("semester_id", fault.CodeInvalidValue)
	}
	classYear, err := s.academic.ClassYearID(ctx, in.ClassID)
	if err != nil {
		return Assignment{}, invalid("class_id", fault.CodeInvalidValue)
	}
	if classYear != semesterYear {
		return Assignment{}, invalid("class_id", codeClassMismatch)
	}
	if err := s.academic.EnsureSubject(ctx, in.SubjectID); err != nil {
		return Assignment{}, invalid("subject_id", fault.CodeInvalidValue)
	}
	if err := s.checkTeacher(ctx, in.TeacherID); err != nil {
		return Assignment{}, err
	}
	id, err := s.repo.Create(ctx, in, s.settings.Weights(ctx, setting.KeyDefaultWeights))
	if err != nil {
		return Assignment{}, err
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) ChangeTeacher(ctx context.Context, id, teacherID uuid.UUID) (Assignment, error) {
	if _, err := s.repo.Get(ctx, id); err != nil {
		return Assignment{}, err
	}
	if err := s.checkTeacher(ctx, teacherID); err != nil {
		return Assignment{}, err
	}
	if err := s.repo.SetTeacher(ctx, id, teacherID, s.clock.Now()); err != nil {
		return Assignment{}, err
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *Service) resolveMapping(ctx context.Context, sourceYear, targetYear uuid.UUID, in CopyInput) (map[uuid.UUID]uuid.UUID, error) {
	mapping := map[uuid.UUID]uuid.UUID{}
	if len(in.ClassMap) == 0 {
		if sourceYear != targetYear {
			return nil, invalid("class_map", codeClassMapMissing)
		}
		return nil, nil
	}
	for _, entry := range in.ClassMap {
		fromYear, err := s.academic.ClassYearID(ctx, entry.FromClassID)
		if err != nil || fromYear != sourceYear {
			return nil, invalid("class_map", codeClassMismatch)
		}
		toYear, err := s.academic.ClassYearID(ctx, entry.ToClassID)
		if err != nil || toYear != targetYear {
			return nil, invalid("class_map", codeClassMismatch)
		}
		mapping[entry.FromClassID] = entry.ToClassID
	}
	return mapping, nil
}

func (s *Service) CopyAssignments(ctx context.Context, targetSemesterID uuid.UUID, in CopyInput) (CopyResult, error) {
	if in.SourceSemesterID == targetSemesterID {
		return CopyResult{}, invalid("source_semester_id", codeSameSemester)
	}
	targetYear, err := s.academic.SemesterYearID(ctx, targetSemesterID)
	if err != nil {
		return CopyResult{}, err
	}
	sourceYear, err := s.academic.SemesterYearID(ctx, in.SourceSemesterID)
	if err != nil {
		return CopyResult{}, invalid("source_semester_id", fault.CodeInvalidValue)
	}
	mapping, err := s.resolveMapping(ctx, sourceYear, targetYear, in)
	if err != nil {
		return CopyResult{}, err
	}
	var result CopyResult
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		rows, err := s.repo.SemesterRows(ctx, in.SourceSemesterID)
		if err != nil {
			return err
		}
		for _, row := range rows {
			targetClass := row.ClassID
			if mapping != nil {
				mapped, ok := mapping[row.ClassID]
				if !ok {
					continue
				}
				targetClass = mapped
			}
			created, err := s.repo.InsertIfAbsent(ctx, targetSemesterID, targetClass, row)
			if err != nil {
				return err
			}
			if created {
				result.Created++
			} else {
				result.Skipped++
			}
		}
		if !in.PromoteStudents {
			return nil
		}
		for from, to := range mapping {
			promoted, err := s.academic.PromoteStudents(ctx, from, to)
			if err != nil {
				return err
			}
			result.Promoted += promoted
		}
		return nil
	})
	return result, err
}
