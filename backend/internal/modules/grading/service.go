package grading

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"pjj/internal/modules/academic"
	"pjj/internal/modules/audit"
	"pjj/internal/modules/classroom"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/i18n"
	"pjj/internal/platform/jobs"
	"pjj/internal/platform/printout"
)

type Classrooms interface {
	Get(ctx context.Context, id uuid.UUID) (classroom.Assignment, error)
	Access(ctx context.Context, actor access.Actor, classroomID uuid.UUID) (classroom.Membership, error)
	Roster(ctx context.Context, classroomID uuid.UUID) ([]classroom.Member, error)
	SetWeights(ctx context.Context, id uuid.UUID, weights setting.Weights) (classroom.Assignment, error)
}

type Academic interface {
	Semester(ctx context.Context, id uuid.UUID) (academic.Semester, error)
	ActiveSemester(ctx context.Context) (academic.Semester, error)
	Class(ctx context.Context, id uuid.UUID) (academic.Class, error)
	LockGrades(ctx context.Context, actor access.Actor, id uuid.UUID) (academic.Semester, error)
	UnlockGrades(ctx context.Context, actor access.Actor, id uuid.UUID, reason string) (academic.Semester, error)
}

type Settings interface {
	Int(ctx context.Context, key string) int
	String(ctx context.Context, key string) string
	Location(ctx context.Context) *time.Location
}

type Auditor interface {
	Record(ctx context.Context, entry audit.Entry) error
}

type Deps struct {
	Repo       *Repository
	DB         *database.DB
	Classrooms Classrooms
	Academic   Academic
	Settings   Settings
	Audit      Auditor
	Jobs       jobs.Enqueuer
	Printouts  printout.Source
	Clock      clock.Clock
}

type Service struct {
	repo       *Repository
	db         *database.DB
	classrooms Classrooms
	academic   Academic
	settings   Settings
	audit      Auditor
	jobs       jobs.Enqueuer
	printouts  printout.Source
	clock      clock.Clock
}

func NewService(d Deps) *Service {
	return &Service{
		repo: d.Repo, db: d.DB, classrooms: d.Classrooms, academic: d.Academic, settings: d.Settings, audit: d.Audit,
		jobs: d.Jobs, printouts: d.Printouts, clock: d.Clock,
	}
}

func (s *Service) room(ctx context.Context, id uuid.UUID) (classroom.Classroom, error) {
	a, err := s.classrooms.Get(ctx, id)
	if err != nil {
		return classroom.Classroom{}, err
	}
	return classroom.Classroom{
		ID: a.ID, SemesterID: a.SemesterID, ClassID: a.ClassID, ClassName: a.ClassName, GradeLevel: a.GradeLevel,
		SubjectID: a.SubjectID, SubjectCode: a.SubjectCode, SubjectName: a.SubjectName, TeacherID: a.TeacherID,
		TeacherName: a.TeacherName, GradeWeights: a.GradeWeights,
	}, nil
}

func semesterLabel(semester academic.Semester) string {
	return i18n.T("grading.semester_label", map[string]any{"year": semester.AcademicYearName, "term": semester.Term})
}

func (s *Service) lockedAt(ctx context.Context, semesterID uuid.UUID) (*time.Time, error) {
	semester, err := s.academic.Semester(ctx, semesterID)
	if err != nil {
		return nil, err
	}
	return semester.GradesLockedAt, nil
}

func (s *Service) Writable(ctx context.Context, actor access.Actor, classroomID uuid.UUID) error {
	room, err := s.room(ctx, classroomID)
	if err != nil {
		return err
	}
	locked, err := s.repo.LockedForWrite(ctx, room.SemesterID)
	if err != nil || locked == nil {
		return err
	}
	if actor.Role != access.RoleAdmin {
		return errLocked
	}
	return s.jobs.Enqueue(ctx, RefreshArgs{ClassroomID: classroomID}, nil)
}

func (s *Service) compute(ctx context.Context, room classroom.Classroom) (Recap, error) {
	return s.computeFor(ctx, room, false)
}

func (s *Service) computeFor(ctx context.Context, room classroom.Classroom, student bool) (Recap, error) {
	roster, err := s.classrooms.Roster(ctx, room.ID)
	if err != nil {
		return Recap{}, err
	}
	now := s.clock.Now()
	grace := time.Duration(s.settings.Int(ctx, setting.KeySubmitGraceSeconds)) * time.Second
	sums, err := s.repo.Totals(ctx, room.ID, totalsScope{now: now, hideUnreleased: student, quizClosedBefore: now.Add(-grace)})
	if err != nil {
		return Recap{}, err
	}
	recap := Recap{
		Classroom: room, Weights: room.GradeWeights, ThresholdLabel: s.settings.String(ctx, setting.KeyThresholdLabel),
		Threshold: s.settings.Int(ctx, setting.KeyThresholdValue), ComputedAt: now,
		Students: make([]StudentGrade, len(roster)),
	}
	for i, member := range roster {
		recap.Students[i] = grade(member, sums[member.ID], recap.Weights, recap.Threshold)
	}
	return recap, nil
}

func (s *Service) load(ctx context.Context, room classroom.Classroom) (Recap, error) {
	return s.loadFor(ctx, room, false)
}

func (s *Service) loadFor(ctx context.Context, room classroom.Classroom, student bool) (Recap, error) {
	locked, err := s.lockedAt(ctx, room.SemesterID)
	if err != nil {
		return Recap{}, err
	}
	if locked == nil {
		return s.computeFor(ctx, room, student)
	}
	snapshotAt, err := s.repo.SnapshotAt(ctx, room.ID)
	if err != nil {
		return Recap{}, err
	}
	if snapshotAt == nil || !snapshotAt.Equal(*locked) {
		recap, err := s.computeFor(ctx, room, student)
		recap.LockedAt = locked
		return recap, err
	}
	snapshot, err := s.repo.Snapshot(ctx, room.ID)
	if err != nil {
		return Recap{}, err
	}
	roster, err := s.classrooms.Roster(ctx, room.ID)
	if err != nil {
		return Recap{}, err
	}
	recap := Recap{
		Classroom: room, Weights: room.GradeWeights, ThresholdLabel: s.settings.String(ctx, setting.KeyThresholdLabel),
		Threshold: s.settings.Int(ctx, setting.KeyThresholdValue), LockedAt: locked, ComputedAt: *locked,
	}
	for _, member := range roster {
		row, ok := snapshot[member.ID]
		if !ok {
			continue
		}
		row.grade.FullName, row.grade.NISN = member.FullName, member.NISN
		recap.Students = append(recap.Students, row.grade)
		recap.Weights, recap.Threshold, recap.ComputedAt = row.weights, row.threshold, row.computedAt
	}
	return recap, nil
}

func (s *Service) Recap(ctx context.Context, actor access.Actor, classroomID uuid.UUID) (Recap, error) {
	membership, err := s.classrooms.Access(ctx, actor, classroomID)
	if err != nil {
		return Recap{}, err
	}
	recap, err := s.loadFor(ctx, membership.Classroom, !membership.CanManage())
	if err != nil {
		return Recap{}, err
	}
	if !membership.CanManage() {
		own := recap.Students[:0:0]
		for _, student := range recap.Students {
			if student.StudentID == actor.UserID {
				own = append(own, student)
			}
		}
		recap.Students = own
	}
	return recap, nil
}

func (s *Service) SetWeights(ctx context.Context, actor access.Actor, classroomID uuid.UUID, weights setting.Weights) (classroom.Assignment, error) {
	membership, err := s.classrooms.Access(ctx, actor, classroomID)
	if err != nil {
		return classroom.Assignment{}, err
	}
	if !membership.CanManage() {
		return classroom.Assignment{}, fault.ErrForbidden
	}
	var updated classroom.Assignment
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.Writable(ctx, actor, classroomID); err != nil {
			return err
		}
		if updated, err = s.classrooms.SetWeights(ctx, classroomID, weights); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			Actor: actor, Action: auditWeights, Entity: auditEntity, EntityID: classroomID.String(),
			Before: membership.Classroom.GradeWeights, After: weights,
		})
	})
	return updated, err
}

func (s *Service) Refresh(ctx context.Context, classroomID uuid.UUID) error {
	return s.snapshot(ctx, classroomID, nil)
}

func (s *Service) SnapshotClassroom(ctx context.Context, classroomID uuid.UUID, lockedAt time.Time) error {
	return s.snapshot(ctx, classroomID, &lockedAt)
}

func (s *Service) snapshot(ctx context.Context, classroomID uuid.UUID, expected *time.Time) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		room, err := s.room(ctx, classroomID)
		if err != nil {
			return err
		}
		locked, err := s.repo.LockedForWrite(ctx, room.SemesterID)
		if err != nil || locked == nil {
			return err
		}
		if expected != nil && !locked.Equal(*expected) {
			return nil
		}
		recap, err := s.compute(ctx, room)
		if err != nil {
			return err
		}
		return s.repo.ReplaceSnapshot(ctx, recap, *locked)
	})
}

func (s *Service) LockSemester(ctx context.Context, actor access.Actor, semesterID uuid.UUID) (academic.Semester, error) {
	var locked academic.Semester
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		var err error
		if locked, err = s.academic.LockGrades(ctx, actor, semesterID); err != nil {
			return err
		}
		ids, err := s.repo.SemesterClassrooms(ctx, semesterID)
		if err != nil {
			return err
		}
		batch := make([]river.JobArgs, len(ids))
		for i, id := range ids {
			batch[i] = SnapshotArgs{ClassroomID: id, LockedAt: *locked.GradesLockedAt}
		}
		return s.jobs.EnqueueMany(ctx, batch)
	})
	return locked, err
}

func (s *Service) UnlockSemester(ctx context.Context, actor access.Actor, semesterID uuid.UUID, reason string) (academic.Semester, error) {
	reason = strings.TrimSpace(reason)
	var fields fault.Fields
	fields.Check(reason != "", "reason", codeReason)
	fields.Text("reason", reason, false, config.MaxNoteLen)
	if err := fields.Err(); err != nil {
		return academic.Semester{}, err
	}
	return s.academic.UnlockGrades(ctx, actor, semesterID, reason)
}

func (s *Service) canSeeLedger(actor access.Actor, class academic.Class) bool {
	if actor.Role == access.RoleAdmin {
		return true
	}
	return actor.Role == access.RoleTeacher && class.HomeroomTeacherID != nil && *class.HomeroomTeacherID == actor.UserID
}

func (s *Service) Ledger(ctx context.Context, actor access.Actor, classID uuid.UUID, semesterID *uuid.UUID) (Ledger, error) {
	class, err := s.academic.Class(ctx, classID)
	if err != nil {
		return Ledger{}, err
	}
	if !s.canSeeLedger(actor, class) {
		return Ledger{}, fault.ErrNotFound
	}
	var semester academic.Semester
	if semesterID == nil {
		semester, err = s.academic.ActiveSemester(ctx)
	} else {
		semester, err = s.academic.Semester(ctx, *semesterID)
	}
	if err != nil {
		return Ledger{}, err
	}
	ledger := Ledger{
		ClassID: class.ID, ClassName: class.Name, SemesterID: semester.ID, SemesterLabel: semesterLabel(semester),
		ThresholdLabel: s.settings.String(ctx, setting.KeyThresholdLabel), Threshold: s.settings.Int(ctx, setting.KeyThresholdValue),
		LockedAt: semester.GradesLockedAt,
	}
	ids, err := s.repo.ClassClassrooms(ctx, classID, semester.ID)
	if err != nil {
		return Ledger{}, err
	}
	index := map[uuid.UUID]int{}
	for col, id := range ids {
		room, err := s.room(ctx, id)
		if err != nil {
			return Ledger{}, err
		}
		ledger.Subjects = append(ledger.Subjects, LedgerSubject{ClassroomID: id, Code: room.SubjectCode, Name: room.SubjectName})
		recap, err := s.load(ctx, room)
		if err != nil {
			return Ledger{}, err
		}
		for _, student := range recap.Students {
			row, ok := index[student.StudentID]
			if !ok {
				row = len(ledger.Rows)
				index[student.StudentID] = row
				ledger.Rows = append(ledger.Rows, LedgerRow{StudentID: student.StudentID, FullName: student.FullName, NISN: student.NISN, Gender: student.Gender})
			}
			for len(ledger.Rows[row].Scores) <= col {
				ledger.Rows[row].Scores = append(ledger.Rows[row].Scores, nil)
			}
			score := student.FinalScore
			ledger.Rows[row].Scores[col] = &score
		}
	}
	for i := range ledger.Rows {
		for len(ledger.Rows[i].Scores) < len(ids) {
			ledger.Rows[i].Scores = append(ledger.Rows[i].Scores, nil)
		}
		sum, count := 0.0, 0
		for _, score := range ledger.Rows[i].Scores {
			if score != nil {
				sum += *score
				count++
			}
		}
		ledger.Rows[i].Average = average(sum, count)
	}
	return ledger, nil
}
