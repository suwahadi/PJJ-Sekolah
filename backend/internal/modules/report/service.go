package report

import (
	"context"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/academic"
	"pjj/internal/modules/audit"
	"pjj/internal/modules/classroom"
	"pjj/internal/modules/grading"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/user"
	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/printout"
)

const (
	auditActionLoginCards = "report.login_cards"
	auditEntityClass      = "class"
)

type Classrooms interface {
	Access(ctx context.Context, actor access.Actor, classroomID uuid.UUID) (classroom.Membership, error)
	List(ctx context.Context, filter classroom.Filter) ([]classroom.Assignment, error)
	StudentIDs(ctx context.Context, classroomID uuid.UUID) ([]uuid.UUID, error)
}

type Academic interface {
	ActiveSemester(ctx context.Context) (academic.Semester, error)
	Class(ctx context.Context, id uuid.UUID) (academic.Class, error)
	Classes(ctx context.Context, yearID *uuid.UUID) ([]academic.Class, error)
	HomeroomClassID(ctx context.Context, teacherID uuid.UUID) (*uuid.UUID, error)
}

type Grades interface {
	Ledger(ctx context.Context, actor access.Actor, classID uuid.UUID, semesterID *uuid.UUID) (grading.Ledger, error)
}

type Credentials interface {
	Credentials(ctx context.Context, classID uuid.UUID) ([]user.Credential, error)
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
	Repo        *Repository
	Classrooms  Classrooms
	Academic    Academic
	Grades      Grades
	Credentials Credentials
	Settings    Settings
	Audit       Auditor
	Printouts   printout.Source
	Clock       clock.Clock
	Origin      string
}

type Service struct {
	repo        *Repository
	classrooms  Classrooms
	academic    Academic
	grades      Grades
	credentials Credentials
	settings    Settings
	audit       Auditor
	printouts   printout.Source
	clock       clock.Clock
	origin      string
}

func NewService(d Deps) *Service {
	return &Service{
		repo: d.Repo, classrooms: d.Classrooms, academic: d.Academic, grades: d.Grades, credentials: d.Credentials,
		settings: d.Settings, audit: d.Audit, printouts: d.Printouts, clock: d.Clock, origin: d.Origin,
	}
}

func isHomeroom(actor access.Actor, class academic.Class) bool {
	if actor.IsAdmin() {
		return true
	}
	return actor.Role == access.RoleTeacher && class.HomeroomTeacherID != nil && *class.HomeroomTeacherID == actor.UserID
}

func requiredClass() error {
	var f fault.Fields
	f.Add("class_id", fault.CodeRequired)
	return f.Err()
}

func (s *Service) resolveClass(ctx context.Context, actor access.Actor, classID *uuid.UUID) (academic.Class, error) {
	if classID == nil && actor.Role == access.RoleTeacher {
		own, err := s.academic.HomeroomClassID(ctx, actor.UserID)
		if err != nil {
			return academic.Class{}, err
		}
		classID = own
	}
	if classID == nil {
		return academic.Class{}, requiredClass()
	}
	class, err := s.academic.Class(ctx, *classID)
	if err != nil {
		return academic.Class{}, err
	}
	if !isHomeroom(actor, class) {
		return academic.Class{}, fault.ErrNotFound
	}
	return class, nil
}

func (s *Service) classClassrooms(ctx context.Context, classID, semesterID uuid.UUID) ([]uuid.UUID, error) {
	rooms, err := s.classrooms.List(ctx, classroom.Filter{SemesterID: &semesterID, ClassID: &classID})
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(rooms))
	for i, room := range rooms {
		ids[i] = room.ID
	}
	return ids, nil
}

func (s *Service) classScope(ctx context.Context, class academic.Class, semesterID uuid.UUID) (Scope, error) {
	ids, err := s.classClassrooms(ctx, class.ID, semesterID)
	if err != nil {
		return Scope{}, err
	}
	students, err := s.repo.ClassRoster(ctx, class.ID)
	if err != nil {
		return Scope{}, err
	}
	id := class.ID
	return Scope{ClassID: &id, ClassName: class.Name, ClassroomIDs: ids, Students: students}, nil
}

func (s *Service) scope(ctx context.Context, actor access.Actor, in ScopeInput) (Scope, error) {
	if in.ClassroomID != nil {
		member, err := s.classrooms.Access(ctx, actor, *in.ClassroomID)
		if err != nil {
			return Scope{}, err
		}
		if !member.CanManage() {
			return Scope{}, fault.ErrNotFound
		}
		ids, err := s.classrooms.StudentIDs(ctx, member.Classroom.ID)
		if err != nil {
			return Scope{}, err
		}
		students, err := s.repo.Students(ctx, ids)
		if err != nil {
			return Scope{}, err
		}
		id := member.Classroom.ID
		return Scope{
			ClassroomID: &id, ClassName: member.Classroom.ClassName, SubjectName: member.Classroom.SubjectName,
			ClassroomIDs: []uuid.UUID{id}, Students: students,
		}, nil
	}
	class, err := s.resolveClass(ctx, actor, in.ClassID)
	if err != nil {
		return Scope{}, err
	}
	semester, err := s.academic.ActiveSemester(ctx)
	if err != nil {
		return Scope{}, err
	}
	return s.classScope(ctx, class, semester.ID)
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func (s *Service) Dashboard(ctx context.Context) (Dashboard, error) {
	semester, err := s.academic.ActiveSemester(ctx)
	if err != nil {
		return Dashboard{}, err
	}
	now := s.clock.Now()
	today := startOfDay(now.In(s.settings.Location(ctx)))
	weekStart := today.AddDate(0, 0, -((int(today.Weekday()) + 6) % 7))
	board := Dashboard{Date: today, WeekStart: weekStart}
	if board.Attendance, err = s.repo.Attendance(ctx, semester.ID, today.UTC(), today.AddDate(0, 0, 1).UTC()); err != nil {
		return Dashboard{}, err
	}
	if board.MissingMaterial, err = s.repo.MissingMaterial(ctx, semester.ID, weekStart.UTC(), now); err != nil {
		return Dashboard{}, err
	}
	if board.ActiveQuizzes, board.RunningAttempts, err = s.repo.QuizStats(ctx, semester.ID, now); err != nil {
		return Dashboard{}, err
	}
	return board, nil
}

func (s *Service) parseMonth(ctx context.Context, raw string) (time.Time, error) {
	loc := s.settings.Location(ctx)
	if raw == "" {
		now := s.clock.Now().In(loc)
		return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc), nil
	}
	month, err := time.ParseInLocation(monthLayout, raw, loc)
	if err != nil {
		var f fault.Fields
		f.Add("month", fault.CodeInvalidValue)
		return time.Time{}, f.Err()
	}
	return month, nil
}

func (s *Service) AttendanceRecap(ctx context.Context, actor access.Actor, in ScopeInput, month string) (AttendanceRecap, error) {
	start, err := s.parseMonth(ctx, month)
	if err != nil {
		return AttendanceRecap{}, err
	}
	scope, err := s.scope(ctx, actor, in)
	if err != nil {
		return AttendanceRecap{}, err
	}
	recap := AttendanceRecap{Scope: scope, Month: start, Rows: make([]AttendanceRow, len(scope.Students))}
	counts, sessions, err := s.repo.AttendanceCounts(ctx, scope.ClassroomIDs, start.UTC(), start.AddDate(0, 1, 0).UTC())
	if err != nil {
		return AttendanceRecap{}, err
	}
	recap.Sessions = sessions
	for i, student := range scope.Students {
		count := counts[student.ID]
		recap.Rows[i] = AttendanceRow{
			Student: student, Present: int(count.Present), Excused: int(count.Excused), Sick: int(count.Sick), Absent: int(count.Absent),
		}
	}
	return recap, nil
}

func studentIDs(students []Student) []uuid.UUID {
	ids := make([]uuid.UUID, len(students))
	for i, student := range students {
		ids[i] = student.ID
	}
	return ids
}

func (s *Service) Activity(ctx context.Context, actor access.Actor, in ScopeInput) (Activity, error) {
	scope, err := s.scope(ctx, actor, in)
	if err != nil {
		return Activity{}, err
	}
	report := Activity{Scope: scope, Rows: make([]ActivityRow, len(scope.Students))}
	if report.Totals, err = s.repo.ActivityTotals(ctx, scope.ClassroomIDs, s.clock.Now()); err != nil {
		return Activity{}, err
	}
	activity, err := s.repo.Activity(ctx, scope.ClassroomIDs, studentIDs(scope.Students))
	if err != nil {
		return Activity{}, err
	}
	for i, student := range scope.Students {
		row := activity[student.ID]
		report.Rows[i] = ActivityRow{
			Student: student, MaterialsOpened: int(row.MaterialsOpened), AssignmentsSubmitted: int(row.AssignmentsSubmitted),
			QuizzesTaken: int(row.QuizzesTaken),
		}
	}
	return report, nil
}

func (s *Service) thresholds(ctx context.Context) Thresholds {
	return Thresholds{
		AbsentStreak: s.settings.Int(ctx, setting.KeyRiskAbsentStreak),
		Overdue:      s.settings.Int(ctx, setting.KeyRiskPendingAssignments),
		Grade:        s.settings.Int(ctx, setting.KeyThresholdValue),
	}
}

func (s *Service) AtRisk(ctx context.Context, actor access.Actor, classID *uuid.UUID) (Thresholds, []RiskClass, error) {
	semester, err := s.academic.ActiveSemester(ctx)
	if err != nil {
		return Thresholds{}, nil, err
	}
	var classes []academic.Class
	if classID == nil && actor.IsAdmin() {
		if classes, err = s.academic.Classes(ctx, &semester.AcademicYearID); err != nil {
			return Thresholds{}, nil, err
		}
	} else {
		class, err := s.resolveClass(ctx, actor, classID)
		if err != nil {
			return Thresholds{}, nil, err
		}
		classes = []academic.Class{class}
	}
	limits := s.thresholds(ctx)
	out := []RiskClass{}
	for _, class := range classes {
		risky, err := s.classRisk(ctx, actor, class, semester.ID, limits)
		if err != nil {
			return Thresholds{}, nil, err
		}
		if len(risky.Students) > 0 {
			out = append(out, risky)
		}
	}
	return limits, out, nil
}

func lowSubjects(ledger grading.Ledger, threshold int) map[uuid.UUID][]string {
	out := map[uuid.UUID][]string{}
	for _, row := range ledger.Rows {
		for col, score := range row.Scores {
			if score != nil && *score < float64(threshold) && col < len(ledger.Subjects) {
				out[row.StudentID] = append(out[row.StudentID], ledger.Subjects[col].Code)
			}
		}
	}
	return out
}

func (s *Service) classRisk(ctx context.Context, actor access.Actor, class academic.Class, semesterID uuid.UUID, limits Thresholds) (RiskClass, error) {
	result := RiskClass{ClassID: class.ID, ClassName: class.Name, Students: []RiskStudent{}}
	scope, err := s.classScope(ctx, class, semesterID)
	if err != nil || len(scope.Students) == 0 || len(scope.ClassroomIDs) == 0 {
		return result, err
	}
	ids := studentIDs(scope.Students)
	streaks, err := s.repo.AbsentStreaks(ctx, scope.ClassroomIDs, ids)
	if err != nil {
		return result, err
	}
	overdue, err := s.repo.Overdue(ctx, scope.ClassroomIDs, ids, s.clock.Now())
	if err != nil {
		return result, err
	}
	ledger, err := s.grades.Ledger(ctx, actor, class.ID, &semesterID)
	if err != nil {
		return result, err
	}
	low := lowSubjects(ledger, limits.Grade)
	for _, student := range scope.Students {
		entry := RiskStudent{Student: student, AbsentStreak: streaks[student.ID], Overdue: overdue[student.ID], LowSubjects: low[student.ID]}
		if entry.AbsentStreak >= limits.AbsentStreak {
			entry.Reasons = append(entry.Reasons, ReasonAbsentStreak)
		}
		if entry.Overdue >= limits.Overdue {
			entry.Reasons = append(entry.Reasons, ReasonOverdue)
		}
		if len(entry.LowSubjects) > 0 {
			entry.Reasons = append(entry.Reasons, ReasonLowGrades)
		}
		if len(entry.Reasons) > 0 {
			result.Students = append(result.Students, entry)
		}
	}
	return result, nil
}

func (s *Service) LoginCards(ctx context.Context, actor access.Actor, classID *uuid.UUID) (academic.Class, []user.Credential, error) {
	class, err := s.resolveClass(ctx, actor, classID)
	if err != nil {
		return academic.Class{}, nil, err
	}
	cards, err := s.credentials.Credentials(ctx, class.ID)
	if err != nil {
		return academic.Class{}, nil, err
	}
	issued := 0
	for _, card := range cards {
		if card.InitialPassword != nil {
			issued++
		}
	}
	err = s.audit.Record(ctx, audit.Entry{
		Actor: actor, Action: auditActionLoginCards, Entity: auditEntityClass, EntityID: class.ID.String(),
		After: map[string]any{"students": len(cards), "initial_passwords": issued},
	})
	return class, cards, err
}

func (s *Service) loginOrigin(ctx context.Context) string {
	if canonical := s.settings.String(ctx, setting.KeyCanonicalOrigin); canonical != "" {
		return canonical
	}
	return s.origin
}
