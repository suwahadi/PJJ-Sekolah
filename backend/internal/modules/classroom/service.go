package classroom

import (
	"context"

	"github.com/google/uuid"

	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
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

func (s *Service) Access(ctx context.Context, actor access.Actor, classroomID uuid.UUID) (Membership, error) {
	detail, err := s.repo.Detail(ctx, classroomID)
	if err != nil {
		return Membership{}, err
	}
	membership := Membership{Classroom: detail}
	switch actor.Role {
	case access.RoleAdmin:
		membership.IsAdmin = true
	case access.RoleTeacher:
		membership.IsTeacher = detail.TeacherID == actor.UserID
	case access.RoleStudent:
		membership.IsStudent, err = s.repo.IsStudent(ctx, classroomID, actor.UserID)
		if err != nil {
			return Membership{}, err
		}
	}
	if !membership.IsAdmin && !membership.IsTeacher && !membership.IsStudent {
		return Membership{}, errNotMember
	}
	return membership, nil
}

func (s *Service) Classrooms(ctx context.Context, actor access.Actor, semesterID *uuid.UUID) ([]Assignment, error) {
	if semesterID == nil {
		active, err := s.academic.ActiveSemesterID(ctx)
		if err != nil {
			return nil, err
		}
		semesterID = &active
	}
	switch actor.Role {
	case access.RoleTeacher:
		return s.repo.ForTeacher(ctx, *semesterID, actor.UserID)
	case access.RoleStudent:
		return s.repo.ForStudent(ctx, *semesterID, actor.UserID)
	default:
		return s.repo.List(ctx, *semesterID, Filter{})
	}
}

func (s *Service) Memberships(ctx context.Context, actor access.Actor, semesterID *uuid.UUID) ([]Membership, error) {
	active, err := s.academic.ActiveSemesterID(ctx)
	if err != nil && (semesterID == nil || !fault.HasCode(err, fault.ErrNotFound.Code)) {
		return nil, err
	}
	if semesterID == nil {
		semesterID = &active
	}
	items, err := s.Classrooms(ctx, actor, semesterID)
	if err != nil {
		return nil, err
	}
	out := make([]Membership, len(items))
	for i, item := range items {
		out[i] = Membership{
			Classroom: classroomFromAssignment(item, item.SemesterID == active),
			IsAdmin:   actor.Role == access.RoleAdmin,
			IsTeacher: actor.Role == access.RoleTeacher && item.TeacherID == actor.UserID,
			IsStudent: actor.Role == access.RoleStudent,
		}
	}
	return out, nil
}

func (s *Service) Members(ctx context.Context, actor access.Actor, classroomID uuid.UUID) (Membership, []Member, error) {
	membership, err := s.Access(ctx, actor, classroomID)
	if err != nil {
		return Membership{}, nil, err
	}
	students, err := s.repo.Students(ctx, classroomID)
	return membership, students, err
}

func (s *Service) StudentIDs(ctx context.Context, classroomID uuid.UUID) ([]uuid.UUID, error) {
	students, err := s.repo.Students(ctx, classroomID)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(students))
	for i, student := range students {
		ids[i] = student.ID
	}
	return ids, nil
}

func (s *Service) TeachesSubject(ctx context.Context, teacherID, subjectID uuid.UUID) (bool, error) {
	return s.repo.TeachesSubject(ctx, teacherID, subjectID)
}

func (s *Service) SetWeights(ctx context.Context, id uuid.UUID, weights setting.Weights) (Assignment, error) {
	if !weights.Valid() {
		var fields fault.Fields
		fields.Add("grade_weights", codeWeights)
		return Assignment{}, fields.Err()
	}
	if err := s.repo.SetWeights(ctx, id, weights, s.clock.Now()); err != nil {
		return Assignment{}, err
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) Roster(ctx context.Context, classroomID uuid.UUID) ([]Member, error) {
	return s.repo.Students(ctx, classroomID)
}
