package academic

import (
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/fault"
	"pjj/internal/platform/httpx"
)

type yearRequest struct {
	Name     string `json:"name"`
	StartsOn string `json:"starts_on"`
	EndsOn   string `json:"ends_on"`
}

type yearResponse struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	StartsOn string    `json:"starts_on"`
	EndsOn   string    `json:"ends_on"`
}

type semesterRequest struct {
	AcademicYearID uuid.UUID `json:"academic_year_id"`
	Term           int       `json:"term"`
	StartsOn       string    `json:"starts_on"`
	EndsOn         string    `json:"ends_on"`
}

type semesterResponse struct {
	ID               uuid.UUID  `json:"id"`
	AcademicYearID   uuid.UUID  `json:"academic_year_id"`
	AcademicYearName string     `json:"academic_year_name"`
	Term             int        `json:"term"`
	StartsOn         string     `json:"starts_on"`
	EndsOn           string     `json:"ends_on"`
	IsActive         bool       `json:"is_active"`
	GradesLockedAt   *time.Time `json:"grades_locked_at"`
	SnapshotPending  int        `json:"snapshot_pending"`
}

type catalogRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type catalogResponse struct {
	ID   uuid.UUID `json:"id"`
	Code string    `json:"code"`
	Name string    `json:"name"`
}

type classRequest struct {
	AcademicYearID uuid.UUID  `json:"academic_year_id"`
	GradeLevel     int        `json:"grade_level"`
	MajorID        *uuid.UUID `json:"major_id"`
	Name           string     `json:"name"`
}

type homeroomRequest struct {
	TeacherID *uuid.UUID `json:"teacher_id"`
}

type classResponse struct {
	ID                  uuid.UUID  `json:"id"`
	AcademicYearID      uuid.UUID  `json:"academic_year_id"`
	GradeLevel          int        `json:"grade_level"`
	MajorID             *uuid.UUID `json:"major_id"`
	MajorCode           *string    `json:"major_code"`
	Name                string     `json:"name"`
	HomeroomTeacherID   *uuid.UUID `json:"homeroom_teacher_id"`
	HomeroomTeacherName *string    `json:"homeroom_teacher_name"`
	StudentCount        int        `json:"student_count"`
}

func parseRange(startsOn, endsOn string) (time.Time, time.Time, error) {
	var fields fault.Fields
	start, okStart := httpx.ParseDate(startsOn)
	end, okEnd := httpx.ParseDate(endsOn)
	fields.Check(okStart, "starts_on", fault.CodeInvalidValue)
	fields.Check(okEnd, "ends_on", fault.CodeInvalidValue)
	return start, end, fields.Err()
}

func toYear(y AcademicYear) yearResponse {
	return yearResponse{ID: y.ID, Name: y.Name, StartsOn: httpx.FormatDate(y.StartsOn), EndsOn: httpx.FormatDate(y.EndsOn)}
}

func toSemester(s Semester) semesterResponse {
	return semesterResponse{
		ID: s.ID, AcademicYearID: s.AcademicYearID, AcademicYearName: s.AcademicYearName, Term: s.Term,
		StartsOn: httpx.FormatDate(s.StartsOn), EndsOn: httpx.FormatDate(s.EndsOn), IsActive: s.IsActive,
		GradesLockedAt: s.GradesLockedAt, SnapshotPending: s.SnapshotPending,
	}
}

func toCatalog(c Catalog) catalogResponse {
	return catalogResponse(c)
}

func toClass(c Class) classResponse {
	return classResponse(c)
}

func mapSlice[T, R any](items []T, fn func(T) R) []R {
	out := make([]R, len(items))
	for i, item := range items {
		out[i] = fn(item)
	}
	return out
}
