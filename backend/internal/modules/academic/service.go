package academic

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"pjj/internal/modules/audit"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

type Settings interface {
	String(ctx context.Context, key string) string
}

type Auditor interface {
	Record(ctx context.Context, entry audit.Entry) error
}

type TeacherDirectory interface {
	IsActiveTeacher(ctx context.Context, id uuid.UUID) (bool, error)
}

type Service struct {
	repo     *Repository
	db       *database.DB
	settings Settings
	clock    clock.Clock
	audit    Auditor
	teachers TeacherDirectory
}

type Deps struct {
	Repo     *Repository
	DB       *database.DB
	Settings Settings
	Clock    clock.Clock
	Audit    Auditor
	Teachers TeacherDirectory
}

func NewService(d Deps) *Service {
	return &Service{repo: d.Repo, db: d.DB, settings: d.Settings, clock: d.Clock, audit: d.Audit, teachers: d.Teachers}
}

func deleted(affected int64, err error) error {
	if err != nil {
		return database.MapError(err)
	}
	if affected == 0 {
		return errInUse
	}
	return nil
}

func validateYear(in *YearInput) error {
	in.Name = strings.TrimSpace(in.Name)
	var fields fault.Fields
	fields.Text("name", in.Name, true, config.MaxCodeLen)
	fields.Check(!in.StartsOn.IsZero(), "starts_on", fault.CodeInvalidValue)
	fields.Check(!in.EndsOn.IsZero(), "ends_on", fault.CodeInvalidValue)
	if fields.Empty() && !in.EndsOn.After(in.StartsOn) {
		fields.Add("ends_on", codeDateRange)
	}
	return fields.Err()
}

func (s *Service) Years(ctx context.Context) ([]AcademicYear, error) {
	return s.repo.Years(ctx)
}

func (s *Service) CreateYear(ctx context.Context, in YearInput) (AcademicYear, error) {
	if err := validateYear(&in); err != nil {
		return AcademicYear{}, err
	}
	return s.repo.CreateYear(ctx, in)
}

func (s *Service) UpdateYear(ctx context.Context, id uuid.UUID, in YearInput) (AcademicYear, error) {
	if err := validateYear(&in); err != nil {
		return AcademicYear{}, err
	}
	semesters, err := s.repo.YearSemesters(ctx, id)
	if err != nil {
		return AcademicYear{}, err
	}
	for _, semester := range semesters {
		if semester.StartsOn.Before(in.StartsOn) || semester.EndsOn.After(in.EndsOn) {
			return AcademicYear{}, fault.New(fault.Invalid, fault.CodeValidation).WithField("starts_on", codeOutsideYear)
		}
	}
	return s.repo.UpdateYear(ctx, id, in, s.clock.Now())
}

func (s *Service) DeleteYear(ctx context.Context, id uuid.UUID) error {
	if _, err := s.repo.Year(ctx, id); err != nil {
		return err
	}
	return deleted(s.repo.DeleteYear(ctx, id, s.clock.Now()))
}

func (s *Service) Semesters(ctx context.Context, yearID *uuid.UUID) ([]Semester, error) {
	return s.repo.Semesters(ctx, yearID)
}

func (s *Service) Semester(ctx context.Context, id uuid.UUID) (Semester, error) {
	return s.repo.Semester(ctx, id)
}

func (s *Service) ActiveSemester(ctx context.Context) (Semester, error) {
	return s.repo.ActiveSemester(ctx)
}

func (s *Service) validateSemesterDates(ctx context.Context, yearID uuid.UUID, in SemesterInput) error {
	year, err := s.repo.Year(ctx, yearID)
	if err != nil {
		return fault.New(fault.Invalid, fault.CodeValidation).WithField("academic_year_id", fault.CodeInvalidValue)
	}
	var fields fault.Fields
	fields.Check(!in.StartsOn.IsZero(), "starts_on", fault.CodeInvalidValue)
	fields.Check(!in.EndsOn.IsZero(), "ends_on", fault.CodeInvalidValue)
	if fields.Empty() {
		fields.Check(in.EndsOn.After(in.StartsOn), "ends_on", codeDateRange)
		fields.Check(!in.StartsOn.Before(year.StartsOn) && !in.EndsOn.After(year.EndsOn), "starts_on", codeOutsideYear)
	}
	return fields.Err()
}

func (s *Service) CreateSemester(ctx context.Context, in SemesterInput) (Semester, error) {
	if in.Term != 1 && in.Term != 2 {
		return Semester{}, fault.New(fault.Invalid, fault.CodeValidation).WithField("term", codeTermInvalid)
	}
	if err := s.validateSemesterDates(ctx, in.AcademicYearID, in); err != nil {
		return Semester{}, err
	}
	created, err := s.repo.CreateSemester(ctx, in)
	if err != nil {
		return Semester{}, err
	}
	return s.repo.Semester(ctx, created.ID)
}

func (s *Service) UpdateSemester(ctx context.Context, id uuid.UUID, in SemesterInput) (Semester, error) {
	current, err := s.repo.Semester(ctx, id)
	if err != nil {
		return Semester{}, err
	}
	if err := s.validateSemesterDates(ctx, current.AcademicYearID, in); err != nil {
		return Semester{}, err
	}
	if err := s.repo.UpdateSemester(ctx, id, in.StartsOn, in.EndsOn, s.clock.Now()); err != nil {
		return Semester{}, err
	}
	return s.repo.Semester(ctx, id)
}

func (s *Service) DeleteSemester(ctx context.Context, id uuid.UUID) error {
	current, err := s.repo.Semester(ctx, id)
	if err != nil {
		return err
	}
	if current.IsActive {
		return errSemesterActive
	}
	return deleted(s.repo.DeleteSemester(ctx, id))
}

func (s *Service) ActivateSemester(ctx context.Context, actor access.Actor, id uuid.UUID) (Semester, error) {
	var before *uuid.UUID
	if active, err := s.repo.ActiveSemester(ctx); err == nil {
		before = &active.ID
	} else if !fault.HasCode(err, errNoActiveSemester.Code) {
		return Semester{}, err
	}
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Activate(ctx, id, s.clock.Now()); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			Actor: actor, Action: auditActionActivate, Entity: auditEntitySemester, EntityID: id.String(),
			Before: map[string]any{"active_semester_id": before}, After: map[string]any{"active_semester_id": id},
		})
	})
	if err != nil {
		return Semester{}, err
	}
	return s.repo.Semester(ctx, id)
}

func (s *Service) LockGrades(ctx context.Context, actor access.Actor, id uuid.UUID) (Semester, error) {
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.repo.Semester(ctx, id); err != nil {
			return err
		}
		locked, err := s.repo.LockGrades(ctx, id, s.clock.Now())
		if err != nil {
			return err
		}
		if !locked {
			return errGradesLocked
		}
		return s.audit.Record(ctx, audit.Entry{
			Actor: actor, Action: auditActionLock, Entity: auditEntitySemester, EntityID: id.String(),
			After: map[string]any{"grades_locked": true},
		})
	})
	if err != nil {
		return Semester{}, err
	}
	return s.repo.Semester(ctx, id)
}

func (s *Service) UnlockGrades(ctx context.Context, actor access.Actor, id uuid.UUID, reason string) (Semester, error) {
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		before, err := s.repo.Semester(ctx, id)
		if err != nil {
			return err
		}
		if err := s.repo.UnlockGrades(ctx, id, s.clock.Now()); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			Actor: actor, Action: auditActionUnlock, Entity: auditEntitySemester, EntityID: id.String(), Reason: reason,
			Before: map[string]any{"grades_locked_at": before.GradesLockedAt}, After: map[string]any{"grades_locked": false},
		})
	})
	if err != nil {
		return Semester{}, err
	}
	return s.repo.Semester(ctx, id)
}

func validateCatalog(in *CatalogInput) error {
	in.Code, in.Name = strings.TrimSpace(in.Code), strings.TrimSpace(in.Name)
	var fields fault.Fields
	fields.Text("code", in.Code, true, config.MaxCodeLen)
	fields.Text("name", in.Name, true, config.MaxNameLen)
	return fields.Err()
}

func (s *Service) Majors(ctx context.Context) ([]Catalog, error) {
	return s.repo.Majors(ctx)
}

func (s *Service) CreateMajor(ctx context.Context, in CatalogInput) (Catalog, error) {
	if err := validateCatalog(&in); err != nil {
		return Catalog{}, err
	}
	return s.repo.CreateMajor(ctx, in)
}

func (s *Service) UpdateMajor(ctx context.Context, id uuid.UUID, in CatalogInput) (Catalog, error) {
	if err := validateCatalog(&in); err != nil {
		return Catalog{}, err
	}
	return s.repo.UpdateMajor(ctx, id, in, s.clock.Now())
}

func (s *Service) DeleteMajor(ctx context.Context, id uuid.UUID) error {
	if _, err := s.repo.Major(ctx, id); err != nil {
		return err
	}
	return deleted(s.repo.DeleteMajor(ctx, id, s.clock.Now()))
}

func (s *Service) Subjects(ctx context.Context) ([]Catalog, error) {
	return s.repo.Subjects(ctx)
}

func (s *Service) Subject(ctx context.Context, id uuid.UUID) (Catalog, error) {
	return s.repo.Subject(ctx, id)
}

func (s *Service) CreateSubject(ctx context.Context, in CatalogInput) (Catalog, error) {
	if err := validateCatalog(&in); err != nil {
		return Catalog{}, err
	}
	return s.repo.CreateSubject(ctx, in)
}

func (s *Service) UpdateSubject(ctx context.Context, id uuid.UUID, in CatalogInput) (Catalog, error) {
	if err := validateCatalog(&in); err != nil {
		return Catalog{}, err
	}
	return s.repo.UpdateSubject(ctx, id, in, s.clock.Now())
}

func (s *Service) DeleteSubject(ctx context.Context, id uuid.UUID) error {
	if _, err := s.repo.Subject(ctx, id); err != nil {
		return err
	}
	return deleted(s.repo.DeleteSubject(ctx, id, s.clock.Now()))
}

func (s *Service) ActiveYearID(ctx context.Context) (uuid.UUID, error) {
	active, err := s.repo.ActiveSemester(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	return active.AcademicYearID, nil
}

func (s *Service) Classes(ctx context.Context, yearID *uuid.UUID) ([]Class, error) {
	if yearID == nil {
		active, err := s.ActiveYearID(ctx)
		if err != nil {
			return nil, err
		}
		yearID = &active
	}
	return s.repo.Classes(ctx, *yearID)
}

func (s *Service) Class(ctx context.Context, id uuid.UUID) (Class, error) {
	return s.repo.Class(ctx, id)
}

func (s *Service) validateClass(ctx context.Context, in *ClassInput) error {
	in.Name = strings.TrimSpace(in.Name)
	allowed := rangeForLevel(s.settings.String(ctx, setting.KeyAcademicLevel))
	var fields fault.Fields
	fields.Text("name", in.Name, true, config.MaxIdentifierLen)
	if in.GradeLevel < allowed.min || in.GradeLevel > allowed.max {
		fields.Add("grade_level", codeGradeLevel)
	}
	if in.MajorID != nil {
		if !allowed.majors {
			fields.Add("major_id", codeMajorNotAllowed)
		} else if _, err := s.repo.Major(ctx, *in.MajorID); err != nil {
			fields.Add("major_id", fault.CodeInvalidValue)
		}
	}
	if err := fields.Err(); err != nil {
		invalid, _ := fault.As(err)
		return invalid.WithParam("min", allowed.min).WithParam("max", allowed.max)
	}
	return nil
}

func (s *Service) CreateClass(ctx context.Context, in ClassInput) (Class, error) {
	if _, err := s.repo.Year(ctx, in.AcademicYearID); err != nil {
		return Class{}, fault.New(fault.Invalid, fault.CodeValidation).WithField("academic_year_id", fault.CodeInvalidValue)
	}
	if err := s.validateClass(ctx, &in); err != nil {
		return Class{}, err
	}
	id, err := s.repo.CreateClass(ctx, in)
	if err != nil {
		return Class{}, err
	}
	return s.repo.Class(ctx, id)
}

func (s *Service) UpdateClass(ctx context.Context, id uuid.UUID, in ClassInput) (Class, error) {
	if _, err := s.repo.Class(ctx, id); err != nil {
		return Class{}, err
	}
	if err := s.validateClass(ctx, &in); err != nil {
		return Class{}, err
	}
	if err := s.repo.UpdateClass(ctx, id, in, s.clock.Now()); err != nil {
		return Class{}, err
	}
	return s.repo.Class(ctx, id)
}

func (s *Service) DeleteClass(ctx context.Context, id uuid.UUID) error {
	if _, err := s.repo.Class(ctx, id); err != nil {
		return err
	}
	return deleted(s.repo.DeleteClass(ctx, id, s.clock.Now()))
}

func (s *Service) SetHomeroom(ctx context.Context, actor access.Actor, classID uuid.UUID, teacherID *uuid.UUID) (Class, error) {
	current, err := s.repo.Class(ctx, classID)
	if err != nil {
		return Class{}, err
	}
	if teacherID != nil {
		ok, err := s.teachers.IsActiveTeacher(ctx, *teacherID)
		if err != nil {
			return Class{}, err
		}
		if !ok {
			return Class{}, fault.New(fault.Invalid, fault.CodeValidation).WithField("teacher_id", codeTeacherInvalid)
		}
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.SetHomeroom(ctx, classID, teacherID, s.clock.Now()); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			Actor: actor, Action: auditActionHomeroom, Entity: auditEntityClass, EntityID: classID.String(),
			Before: map[string]any{"homeroom_teacher_id": current.HomeroomTeacherID},
			After:  map[string]any{"homeroom_teacher_id": teacherID},
		})
	})
	if err != nil {
		return Class{}, err
	}
	return s.repo.Class(ctx, classID)
}

func (s *Service) HomeroomClassID(ctx context.Context, teacherID uuid.UUID) (*uuid.UUID, error) {
	return s.repo.HomeroomClass(ctx, teacherID)
}

func (s *Service) ClassYearID(ctx context.Context, classID uuid.UUID) (uuid.UUID, error) {
	class, err := s.repo.Class(ctx, classID)
	if err != nil {
		return uuid.Nil, err
	}
	return class.AcademicYearID, nil
}

func (s *Service) SemesterYearID(ctx context.Context, semesterID uuid.UUID) (uuid.UUID, error) {
	semester, err := s.repo.Semester(ctx, semesterID)
	if err != nil {
		return uuid.Nil, err
	}
	return semester.AcademicYearID, nil
}

func (s *Service) FindClassID(ctx context.Context, yearID uuid.UUID, name string) (uuid.UUID, error) {
	return s.repo.FindClassByName(ctx, yearID, strings.TrimSpace(name))
}

func (s *Service) StudentClassID(ctx context.Context, studentID, yearID uuid.UUID) (*uuid.UUID, error) {
	return s.repo.Enrollment(ctx, studentID, yearID)
}

func (s *Service) ActiveClassForStudent(ctx context.Context, studentID uuid.UUID) (*uuid.UUID, error) {
	return s.repo.ActiveClassForStudent(ctx, studentID)
}

func (s *Service) ClassStudentIDs(ctx context.Context, classID uuid.UUID) ([]uuid.UUID, error) {
	return s.repo.ClassStudentIDs(ctx, classID)
}

func (s *Service) EnrollStudent(ctx context.Context, actor access.Actor, studentID, classID uuid.UUID) error {
	yearID, err := s.ClassYearID(ctx, classID)
	if err != nil {
		return fault.New(fault.Invalid, fault.CodeValidation).WithField("class_id", fault.CodeInvalidValue)
	}
	before, err := s.repo.Enrollment(ctx, studentID, yearID)
	if err != nil {
		return err
	}
	if before != nil && *before == classID {
		return nil
	}
	return s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Enroll(ctx, classID, studentID, yearID); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			Actor: actor, Action: auditActionEnroll, Entity: auditEntityEnrollment, EntityID: studentID.String(),
			Before: map[string]any{"class_id": before}, After: map[string]any{"class_id": classID},
		})
	})
}

func (s *Service) PromoteStudents(ctx context.Context, fromClassID, toClassID uuid.UUID) (int, error) {
	yearID, err := s.ClassYearID(ctx, toClassID)
	if err != nil {
		return 0, err
	}
	students, err := s.repo.ClassStudentIDs(ctx, fromClassID)
	if err != nil {
		return 0, err
	}
	promoted := 0
	for _, studentID := range students {
		inserted, err := s.repo.EnrollIfAbsent(ctx, toClassID, studentID, yearID)
		if err != nil {
			return 0, err
		}
		if inserted {
			promoted++
		}
	}
	return promoted, nil
}

func (s *Service) ActiveSemesterID(ctx context.Context) (uuid.UUID, error) {
	active, err := s.repo.ActiveSemester(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	return active.ID, nil
}

func (s *Service) EnsureSubject(ctx context.Context, id uuid.UUID) error {
	_, err := s.repo.Subject(ctx, id)
	return err
}
