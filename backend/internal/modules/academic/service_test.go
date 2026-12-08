package academic_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/academic"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/user"
	"pjj/internal/platform/access"
	"pjj/internal/platform/fault"
)

func date(value string) time.Time {
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		panic(err)
	}
	return parsed
}

func seedYear(t *testing.T, env *apptest.Env) (academic.AcademicYear, academic.Semester) {
	t.Helper()
	ctx := context.Background()
	year, err := env.Academic.CreateYear(ctx, academic.YearInput{Name: "2026/2027", StartsOn: date("2026-07-13"), EndsOn: date("2027-06-30")})
	if err != nil {
		t.Fatal(err)
	}
	semester, err := env.Academic.CreateSemester(ctx, academic.SemesterInput{
		AcademicYearID: year.ID, Term: 1, StartsOn: date("2026-07-13"), EndsOn: date("2026-12-19"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.Academic.ActivateSemester(ctx, env.Admin, semester.ID); err != nil {
		t.Fatal(err)
	}
	return year, semester
}

func TestSemesterRulesAndSingleActive(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	year, first := seedYear(t, env)
	_, err := env.Academic.CreateSemester(ctx, academic.SemesterInput{
		AcademicYearID: year.ID, Term: 2, StartsOn: date("2027-01-04"), EndsOn: date("2027-08-01"),
	})
	if invalid, ok := fault.As(err); !ok || invalid.Fields["starts_on"] != "academic.semester_outside_year" {
		t.Fatalf("expected outside-year error, got %v", err)
	}
	second, err := env.Academic.CreateSemester(ctx, academic.SemesterInput{
		AcademicYearID: year.ID, Term: 2, StartsOn: date("2027-01-04"), EndsOn: date("2027-06-19"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.Academic.CreateSemester(ctx, academic.SemesterInput{
		AcademicYearID: year.ID, Term: 2, StartsOn: date("2027-01-04"), EndsOn: date("2027-06-19"),
	}); !fault.HasCode(err, "academic.term_taken") {
		t.Fatalf("expected duplicate term conflict, got %v", err)
	}
	if _, err := env.Academic.ActivateSemester(ctx, env.Admin, second.ID); err != nil {
		t.Fatal(err)
	}
	active, err := env.Academic.ActiveSemester(ctx)
	if err != nil || active.ID != second.ID {
		t.Fatalf("expected second semester active, got %v %v", active.ID, err)
	}
	semesters, err := env.Academic.Semesters(ctx, &year.ID)
	if err != nil {
		t.Fatal(err)
	}
	activeCount := 0
	for _, semester := range semesters {
		if semester.IsActive {
			activeCount++
		}
	}
	if activeCount != 1 {
		t.Fatalf("expected exactly one active semester, got %d", activeCount)
	}
	if err := env.Academic.DeleteSemester(ctx, second.ID); !fault.HasCode(err, "academic.semester_active") {
		t.Fatalf("active semester must not be deletable, got %v", err)
	}
	if err := env.Academic.DeleteSemester(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	if err := env.Academic.DeleteYear(ctx, year.ID); !fault.HasCode(err, "common.in_use") {
		t.Fatalf("year with semesters must not be deletable, got %v", err)
	}
}

func TestClassGradeLevelsFollowSchoolLevel(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	year, _ := seedYear(t, env)
	_, err := env.Academic.CreateClass(ctx, academic.ClassInput{AcademicYearID: year.ID, GradeLevel: 10, Name: "X-1"})
	invalid, ok := fault.As(err)
	if !ok || invalid.Fields["grade_level"] != "academic.grade_level_invalid" || invalid.Params["min"] != 7 {
		t.Fatalf("SMP must reject grade 10, got %v", err)
	}
	major, err := env.Academic.CreateMajor(ctx, academic.CatalogInput{Code: "TKJ", Name: "Teknik Komputer dan Jaringan"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.Academic.CreateClass(ctx, academic.ClassInput{AcademicYearID: year.ID, GradeLevel: 8, MajorID: &major.ID, Name: "8A"}); err == nil {
		t.Fatal("SMP must reject majors")
	}
	env.SetSetting(t, setting.GroupAcademic, setting.KeyAcademicLevel, setting.LevelSMK)
	class, err := env.Academic.CreateClass(ctx, academic.ClassInput{AcademicYearID: year.ID, GradeLevel: 10, MajorID: &major.ID, Name: "X TKJ 1"})
	if err != nil {
		t.Fatal(err)
	}
	if class.MajorCode == nil || *class.MajorCode != "TKJ" {
		t.Fatalf("expected major code, got %+v", class)
	}
	if _, err := env.Academic.CreateClass(ctx, academic.ClassInput{AcademicYearID: year.ID, GradeLevel: 10, Name: "x tkj 1"}); !fault.HasCode(err, "academic.name_taken") {
		t.Fatalf("class names must be unique per year ignoring case, got %v", err)
	}
	if err := env.Academic.DeleteMajor(ctx, major.ID); !fault.HasCode(err, "common.in_use") {
		t.Fatalf("major used by a class must not be deletable, got %v", err)
	}
}

func TestHomeroomAssignment(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	year, _ := seedYear(t, env)
	classA, err := env.Academic.CreateClass(ctx, academic.ClassInput{AcademicYearID: year.ID, GradeLevel: 7, Name: "7A"})
	if err != nil {
		t.Fatal(err)
	}
	classB, err := env.Academic.CreateClass(ctx, academic.ClassInput{AcademicYearID: year.ID, GradeLevel: 7, Name: "7B"})
	if err != nil {
		t.Fatal(err)
	}
	teacher, err := env.Users.Create(ctx, env.Admin, access.RoleTeacher, user.ProfileInput{Gender: user.GenderMale, Identifier: "198001012005011001", FullName: "Budi Santoso"})
	if err != nil {
		t.Fatal(err)
	}
	stranger := uuid.New()
	if _, err := env.Academic.SetHomeroom(ctx, env.Admin, classA.ID, &stranger); err == nil {
		t.Fatal("unknown teacher must be rejected")
	}
	updated, err := env.Academic.SetHomeroom(ctx, env.Admin, classA.ID, &teacher.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.HomeroomTeacherName == nil || *updated.HomeroomTeacherName != "Budi Santoso" {
		t.Fatalf("expected homeroom name, got %+v", updated)
	}
	if _, err := env.Academic.SetHomeroom(ctx, env.Admin, classB.ID, &teacher.User.ID); !fault.HasCode(err, "academic.homeroom_taken") {
		t.Fatalf("teacher may hold one homeroom per year, got %v", err)
	}
	homeroom, err := env.Academic.HomeroomClassID(ctx, teacher.User.ID)
	if err != nil || homeroom == nil || *homeroom != classA.ID {
		t.Fatalf("expected homeroom class, got %v %v", homeroom, err)
	}
	if _, err := env.Academic.SetHomeroom(ctx, env.Admin, classA.ID, nil); err != nil {
		t.Fatal(err)
	}
	homeroom, err = env.Academic.HomeroomClassID(ctx, teacher.User.ID)
	if err != nil || homeroom != nil {
		t.Fatalf("expected no homeroom after unassigning, got %v %v", homeroom, err)
	}
}
