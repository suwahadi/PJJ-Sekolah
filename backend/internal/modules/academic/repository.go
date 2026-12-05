package academic

import (
	"context"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

type Repository struct {
	db *database.DB
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

func mapUnique(err error, conflict error) error {
	if _, unique := database.UniqueConstraint(err); unique {
		return conflict
	}
	return database.MapError(err)
}

func yearFromRow(row query.AcademicYear) AcademicYear {
	return AcademicYear{ID: row.ID, Name: row.Name, StartsOn: row.StartsOn, EndsOn: row.EndsOn}
}

func (r *Repository) Years(ctx context.Context) ([]AcademicYear, error) {
	rows, err := r.db.Q(ctx).ListAcademicYears(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]AcademicYear, len(rows))
	for i, row := range rows {
		out[i] = yearFromRow(row)
	}
	return out, nil
}

func (r *Repository) Year(ctx context.Context, id uuid.UUID) (AcademicYear, error) {
	row, err := r.db.Q(ctx).GetAcademicYear(ctx, id)
	if err != nil {
		return AcademicYear{}, database.MapError(err)
	}
	return yearFromRow(row), nil
}

func (r *Repository) CreateYear(ctx context.Context, in YearInput) (AcademicYear, error) {
	row, err := r.db.Q(ctx).CreateAcademicYear(ctx, query.CreateAcademicYearParams{Name: in.Name, StartsOn: in.StartsOn, EndsOn: in.EndsOn})
	if err != nil {
		return AcademicYear{}, mapUnique(err, errNameTaken)
	}
	return yearFromRow(row), nil
}

func (r *Repository) UpdateYear(ctx context.Context, id uuid.UUID, in YearInput, at time.Time) (AcademicYear, error) {
	row, err := r.db.Q(ctx).UpdateAcademicYear(ctx, query.UpdateAcademicYearParams{
		ID: id, Name: in.Name, StartsOn: in.StartsOn, EndsOn: in.EndsOn, UpdatedAt: at,
	})
	if err != nil {
		return AcademicYear{}, mapUnique(err, errNameTaken)
	}
	return yearFromRow(row), nil
}

func (r *Repository) DeleteYear(ctx context.Context, id uuid.UUID, at time.Time) (int64, error) {
	return r.db.Q(ctx).SoftDeleteAcademicYear(ctx, query.SoftDeleteAcademicYearParams{ID: id, DeletedAt: &at})
}

func semesterFrom(row query.Semester, yearName string) Semester {
	return Semester{
		ID: row.ID, AcademicYearID: row.AcademicYearID, AcademicYearName: yearName, Term: int(row.Term),
		StartsOn: row.StartsOn, EndsOn: row.EndsOn, IsActive: row.IsActive, GradesLockedAt: row.GradesLockedAt,
	}
}

func (r *Repository) Semesters(ctx context.Context, yearID *uuid.UUID) ([]Semester, error) {
	rows, err := r.db.Q(ctx).ListSemesters(ctx, yearID)
	if err != nil {
		return nil, err
	}
	out := make([]Semester, len(rows))
	for i, row := range rows {
		out[i] = semesterFrom(query.Semester{
			ID: row.ID, AcademicYearID: row.AcademicYearID, Term: row.Term, StartsOn: row.StartsOn, EndsOn: row.EndsOn,
			IsActive: row.IsActive, GradesLockedAt: row.GradesLockedAt,
		}, row.AcademicYearName)
		out[i].SnapshotPending = int(row.SnapshotPending)
	}
	return out, nil
}

func (r *Repository) YearSemesters(ctx context.Context, yearID uuid.UUID) ([]Semester, error) {
	rows, err := r.db.Q(ctx).ListYearSemesters(ctx, yearID)
	if err != nil {
		return nil, err
	}
	out := make([]Semester, len(rows))
	for i, row := range rows {
		out[i] = semesterFrom(row, "")
	}
	return out, nil
}

func (r *Repository) Semester(ctx context.Context, id uuid.UUID) (Semester, error) {
	row, err := r.db.Q(ctx).GetSemester(ctx, id)
	if err != nil {
		return Semester{}, database.MapError(err)
	}
	semester := semesterFrom(query.Semester{
		ID: row.ID, AcademicYearID: row.AcademicYearID, Term: row.Term, StartsOn: row.StartsOn, EndsOn: row.EndsOn,
		IsActive: row.IsActive, GradesLockedAt: row.GradesLockedAt,
	}, row.AcademicYearName)
	semester.SnapshotPending = int(row.SnapshotPending)
	return semester, nil
}

func (r *Repository) ActiveSemester(ctx context.Context) (Semester, error) {
	row, err := r.db.Q(ctx).GetActiveSemester(ctx)
	if database.IsNotFound(err) {
		return Semester{}, errNoActiveSemester
	}
	if err != nil {
		return Semester{}, err
	}
	semester := semesterFrom(query.Semester{
		ID: row.ID, AcademicYearID: row.AcademicYearID, Term: row.Term, StartsOn: row.StartsOn, EndsOn: row.EndsOn,
		IsActive: row.IsActive, GradesLockedAt: row.GradesLockedAt,
	}, row.AcademicYearName)
	semester.SnapshotPending = int(row.SnapshotPending)
	return semester, nil
}

func (r *Repository) CreateSemester(ctx context.Context, in SemesterInput) (Semester, error) {
	row, err := r.db.Q(ctx).CreateSemester(ctx, query.CreateSemesterParams{
		AcademicYearID: in.AcademicYearID, Term: int16(in.Term), StartsOn: in.StartsOn, EndsOn: in.EndsOn,
	})
	if err != nil {
		return Semester{}, mapUnique(err, errTermTaken)
	}
	return semesterFrom(row, ""), nil
}

func (r *Repository) UpdateSemester(ctx context.Context, id uuid.UUID, startsOn, endsOn, at time.Time) error {
	_, err := r.db.Q(ctx).UpdateSemester(ctx, query.UpdateSemesterParams{ID: id, StartsOn: startsOn, EndsOn: endsOn, UpdatedAt: at})
	return database.MapError(err)
}

func (r *Repository) DeleteSemester(ctx context.Context, id uuid.UUID) (int64, error) {
	return r.db.Q(ctx).DeleteSemester(ctx, id)
}

func (r *Repository) Activate(ctx context.Context, id uuid.UUID, at time.Time) error {
	q := r.db.Q(ctx)
	if err := q.DeactivateSemesters(ctx, at); err != nil {
		return err
	}
	affected, err := q.ActivateSemester(ctx, query.ActivateSemesterParams{ID: id, UpdatedAt: at})
	if err != nil {
		return err
	}
	if affected == 0 {
		return fault.ErrNotFound
	}
	return nil
}

func (r *Repository) Majors(ctx context.Context) ([]Catalog, error) {
	rows, err := r.db.Q(ctx).ListMajors(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Catalog, len(rows))
	for i, row := range rows {
		out[i] = Catalog{ID: row.ID, Code: row.Code, Name: row.Name}
	}
	return out, nil
}

func (r *Repository) Major(ctx context.Context, id uuid.UUID) (Catalog, error) {
	row, err := r.db.Q(ctx).GetMajor(ctx, id)
	if err != nil {
		return Catalog{}, database.MapError(err)
	}
	return Catalog{ID: row.ID, Code: row.Code, Name: row.Name}, nil
}

func (r *Repository) CreateMajor(ctx context.Context, in CatalogInput) (Catalog, error) {
	row, err := r.db.Q(ctx).CreateMajor(ctx, query.CreateMajorParams{Code: in.Code, Name: in.Name})
	if err != nil {
		return Catalog{}, mapUnique(err, errCodeTaken)
	}
	return Catalog{ID: row.ID, Code: row.Code, Name: row.Name}, nil
}

func (r *Repository) UpdateMajor(ctx context.Context, id uuid.UUID, in CatalogInput, at time.Time) (Catalog, error) {
	row, err := r.db.Q(ctx).UpdateMajor(ctx, query.UpdateMajorParams{ID: id, Code: in.Code, Name: in.Name, UpdatedAt: at})
	if err != nil {
		return Catalog{}, mapUnique(err, errCodeTaken)
	}
	return Catalog{ID: row.ID, Code: row.Code, Name: row.Name}, nil
}

func (r *Repository) DeleteMajor(ctx context.Context, id uuid.UUID, at time.Time) (int64, error) {
	return r.db.Q(ctx).SoftDeleteMajor(ctx, query.SoftDeleteMajorParams{ID: id, DeletedAt: &at})
}

func (r *Repository) Subjects(ctx context.Context) ([]Catalog, error) {
	rows, err := r.db.Q(ctx).ListSubjects(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Catalog, len(rows))
	for i, row := range rows {
		out[i] = Catalog{ID: row.ID, Code: row.Code, Name: row.Name}
	}
	return out, nil
}

func (r *Repository) Subject(ctx context.Context, id uuid.UUID) (Catalog, error) {
	row, err := r.db.Q(ctx).GetSubject(ctx, id)
	if err != nil {
		return Catalog{}, database.MapError(err)
	}
	return Catalog{ID: row.ID, Code: row.Code, Name: row.Name}, nil
}

func (r *Repository) CreateSubject(ctx context.Context, in CatalogInput) (Catalog, error) {
	row, err := r.db.Q(ctx).CreateSubject(ctx, query.CreateSubjectParams{Code: in.Code, Name: in.Name})
	if err != nil {
		return Catalog{}, mapUnique(err, errCodeTaken)
	}
	return Catalog{ID: row.ID, Code: row.Code, Name: row.Name}, nil
}

func (r *Repository) UpdateSubject(ctx context.Context, id uuid.UUID, in CatalogInput, at time.Time) (Catalog, error) {
	row, err := r.db.Q(ctx).UpdateSubject(ctx, query.UpdateSubjectParams{ID: id, Code: in.Code, Name: in.Name, UpdatedAt: at})
	if err != nil {
		return Catalog{}, mapUnique(err, errCodeTaken)
	}
	return Catalog{ID: row.ID, Code: row.Code, Name: row.Name}, nil
}

func (r *Repository) DeleteSubject(ctx context.Context, id uuid.UUID, at time.Time) (int64, error) {
	return r.db.Q(ctx).SoftDeleteSubject(ctx, query.SoftDeleteSubjectParams{ID: id, DeletedAt: &at})
}

func classFromList(row query.ListClassesRow) Class {
	return Class{
		ID: row.ID, AcademicYearID: row.AcademicYearID, GradeLevel: int(row.GradeLevel), MajorID: row.MajorID,
		MajorCode: row.MajorCode, Name: row.Name, HomeroomTeacherID: row.HomeroomTeacherID,
		HomeroomTeacherName: row.HomeroomTeacherName, StudentCount: int(row.StudentCount),
	}
}

func (r *Repository) Classes(ctx context.Context, yearID uuid.UUID) ([]Class, error) {
	rows, err := r.db.Q(ctx).ListClasses(ctx, yearID)
	if err != nil {
		return nil, err
	}
	out := make([]Class, len(rows))
	for i, row := range rows {
		out[i] = classFromList(row)
	}
	return out, nil
}

func (r *Repository) Class(ctx context.Context, id uuid.UUID) (Class, error) {
	row, err := r.db.Q(ctx).GetClass(ctx, id)
	if err != nil {
		return Class{}, database.MapError(err)
	}
	return classFromList(query.ListClassesRow(row)), nil
}

func (r *Repository) FindClassByName(ctx context.Context, yearID uuid.UUID, name string) (uuid.UUID, error) {
	row, err := r.db.Q(ctx).FindClassByName(ctx, query.FindClassByNameParams{AcademicYearID: yearID, Name: name})
	if err != nil {
		return uuid.Nil, database.MapError(err)
	}
	return row.ID, nil
}

func (r *Repository) CreateClass(ctx context.Context, in ClassInput) (uuid.UUID, error) {
	row, err := r.db.Q(ctx).CreateClass(ctx, query.CreateClassParams{
		AcademicYearID: in.AcademicYearID, GradeLevel: int16(in.GradeLevel), MajorID: in.MajorID, Name: in.Name,
	})
	if err != nil {
		return uuid.Nil, mapUnique(err, errNameTaken)
	}
	return row.ID, nil
}

func (r *Repository) UpdateClass(ctx context.Context, id uuid.UUID, in ClassInput, at time.Time) error {
	_, err := r.db.Q(ctx).UpdateClass(ctx, query.UpdateClassParams{
		ID: id, GradeLevel: int16(in.GradeLevel), MajorID: in.MajorID, Name: in.Name, UpdatedAt: at,
	})
	return mapUnique(err, errNameTaken)
}

func (r *Repository) SetHomeroom(ctx context.Context, id uuid.UUID, teacherID *uuid.UUID, at time.Time) error {
	_, err := r.db.Q(ctx).SetHomeroomTeacher(ctx, query.SetHomeroomTeacherParams{ID: id, HomeroomTeacherID: teacherID, UpdatedAt: at})
	return mapUnique(err, errHomeroomTaken)
}

func (r *Repository) DeleteClass(ctx context.Context, id uuid.UUID, at time.Time) (int64, error) {
	return r.db.Q(ctx).SoftDeleteClass(ctx, query.SoftDeleteClassParams{ID: id, DeletedAt: &at})
}

func (r *Repository) HomeroomClass(ctx context.Context, teacherID uuid.UUID) (*uuid.UUID, error) {
	id, err := r.db.Q(ctx).HomeroomClassForTeacher(ctx, &teacherID)
	if database.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func (r *Repository) Enroll(ctx context.Context, classID, studentID, yearID uuid.UUID) error {
	_, err := r.db.Q(ctx).UpsertEnrollment(ctx, query.UpsertEnrollmentParams{ClassID: classID, StudentID: studentID, AcademicYearID: yearID})
	return database.MapError(err)
}

func (r *Repository) EnrollIfAbsent(ctx context.Context, classID, studentID, yearID uuid.UUID) (bool, error) {
	affected, err := r.db.Q(ctx).InsertEnrollmentIfAbsent(ctx, query.InsertEnrollmentIfAbsentParams{
		ClassID: classID, StudentID: studentID, AcademicYearID: yearID,
	})
	return affected > 0, err
}

func (r *Repository) Enrollment(ctx context.Context, studentID, yearID uuid.UUID) (*uuid.UUID, error) {
	row, err := r.db.Q(ctx).GetEnrollment(ctx, query.GetEnrollmentParams{StudentID: studentID, AcademicYearID: yearID})
	if database.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row.ClassID, nil
}

func (r *Repository) ClassStudentIDs(ctx context.Context, classID uuid.UUID) ([]uuid.UUID, error) {
	return r.db.Q(ctx).ListClassStudentIDs(ctx, classID)
}

func (r *Repository) ActiveClassForStudent(ctx context.Context, studentID uuid.UUID) (*uuid.UUID, error) {
	row, err := r.db.Q(ctx).ActiveClassForStudent(ctx, studentID)
	if database.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row.ID, nil
}

func (r *Repository) LockGrades(ctx context.Context, id uuid.UUID, at time.Time) (bool, error) {
	affected, err := r.db.Q(ctx).LockSemesterGrades(ctx, query.LockSemesterGradesParams{ID: id, GradesLockedAt: &at})
	return affected == 1, database.MapError(err)
}

func (r *Repository) UnlockGrades(ctx context.Context, id uuid.UUID, at time.Time) error {
	affected, err := r.db.Q(ctx).UnlockSemesterGrades(ctx, query.UnlockSemesterGradesParams{ID: id, UpdatedAt: at})
	if err != nil {
		return database.MapError(err)
	}
	if affected == 0 {
		return fault.ErrNotFound
	}
	return nil
}
