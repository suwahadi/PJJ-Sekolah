package academic

import (
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/setting"
	"pjj/internal/platform/fault"
)

const (
	auditEntitySemester   = "semester"
	auditEntityClass      = "class"
	auditEntityEnrollment = "enrollment"
	auditActionActivate   = "academic.semester_activate"
	auditActionLock       = "academic.grades_lock"
	auditActionUnlock     = "academic.grades_unlock"
	auditActionHomeroom   = "academic.homeroom_assign"
	auditActionEnroll     = "academic.student_enroll"
	codeDateRange         = "academic.date_range_invalid"
	codeOutsideYear       = "academic.semester_outside_year"
	codeGradeLevel        = "academic.grade_level_invalid"
	codeMajorNotAllowed   = "academic.major_not_allowed"
	codeTeacherInvalid    = "academic.teacher_invalid"
	codeTermInvalid       = "academic.term_invalid"
)

var (
	errNoActiveSemester = fault.New(fault.NotFound, "academic.no_active_semester")
	errGradesLocked     = fault.New(fault.Conflict, "academic.grades_already_locked")
	errNameTaken        = fault.New(fault.Conflict, "academic.name_taken")
	errCodeTaken        = fault.New(fault.Conflict, "academic.code_taken")
	errTermTaken        = fault.New(fault.Conflict, "academic.term_taken")
	errHomeroomTaken    = fault.New(fault.Conflict, "academic.homeroom_taken")
	errInUse            = fault.New(fault.Conflict, "common.in_use")
	errSemesterActive   = fault.New(fault.Conflict, "academic.semester_active")
)

type AcademicYear struct {
	ID       uuid.UUID
	Name     string
	StartsOn time.Time
	EndsOn   time.Time
}

type YearInput struct {
	Name     string
	StartsOn time.Time
	EndsOn   time.Time
}

type Semester struct {
	ID               uuid.UUID
	AcademicYearID   uuid.UUID
	AcademicYearName string
	Term             int
	StartsOn         time.Time
	EndsOn           time.Time
	IsActive         bool
	GradesLockedAt   *time.Time
	SnapshotPending  int
}

type SemesterInput struct {
	AcademicYearID uuid.UUID
	Term           int
	StartsOn       time.Time
	EndsOn         time.Time
}

type Catalog struct {
	ID   uuid.UUID
	Code string
	Name string
}

type CatalogInput struct {
	Code string
	Name string
}

type Class struct {
	ID                  uuid.UUID
	AcademicYearID      uuid.UUID
	GradeLevel          int
	MajorID             *uuid.UUID
	MajorCode           *string
	Name                string
	HomeroomTeacherID   *uuid.UUID
	HomeroomTeacherName *string
	StudentCount        int
}

type ClassInput struct {
	AcademicYearID uuid.UUID
	GradeLevel     int
	MajorID        *uuid.UUID
	Name           string
}

type gradeRange struct {
	min, max int
	majors   bool
}

func rangeForLevel(level string) gradeRange {
	switch level {
	case setting.LevelSD:
		return gradeRange{min: 1, max: 6}
	case setting.LevelSMA, setting.LevelSMK:
		return gradeRange{min: 10, max: 12, majors: true}
	default:
		return gradeRange{min: 7, max: 9}
	}
}
