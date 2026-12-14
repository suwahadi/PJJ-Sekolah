package classroom_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/academic"
	"pjj/internal/modules/classroom"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/user"
	"pjj/internal/platform/access"
	"pjj/internal/platform/fault"
)

type yearSetup struct {
	year      academic.AcademicYear
	semesters [2]academic.Semester
}

func createYear(t *testing.T, env *apptest.Env, name string, startYear int) yearSetup {
	t.Helper()
	ctx := context.Background()
	start := time.Date(startYear, 7, 13, 0, 0, 0, 0, time.UTC)
	year, err := env.Academic.CreateYear(ctx, academic.YearInput{Name: name, StartsOn: start, EndsOn: start.AddDate(1, 0, -14)})
	if err != nil {
		t.Fatal(err)
	}
	setup := yearSetup{year: year}
	for term := 1; term <= 2; term++ {
		termStart := start.AddDate(0, 6*(term-1), 0)
		semester, err := env.Academic.CreateSemester(ctx, academic.SemesterInput{
			AcademicYearID: year.ID, Term: term, StartsOn: termStart, EndsOn: termStart.AddDate(0, 5, 0),
		})
		if err != nil {
			t.Fatal(err)
		}
		setup.semesters[term-1] = semester
	}
	return setup
}

func createClass(t *testing.T, env *apptest.Env, yearID uuid.UUID, grade int, name string) uuid.UUID {
	t.Helper()
	class, err := env.Academic.CreateClass(context.Background(), academic.ClassInput{AcademicYearID: yearID, GradeLevel: grade, Name: name})
	if err != nil {
		t.Fatal(err)
	}
	return class.ID
}

func TestTeachingAssignmentRules(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	current := createYear(t, env, "2026/2027", 2026)
	next := createYear(t, env, "2027/2028", 2027)
	if _, err := env.Academic.ActivateSemester(ctx, env.Admin, current.semesters[0].ID); err != nil {
		t.Fatal(err)
	}
	class7A := createClass(t, env, current.year.ID, 7, "7A")
	class8A := createClass(t, env, next.year.ID, 8, "8A")
	subject, err := env.Academic.CreateSubject(ctx, academic.CatalogInput{Code: "MTK", Name: "Matematika"})
	if err != nil {
		t.Fatal(err)
	}
	teacher, err := env.Users.Create(ctx, env.Admin, access.RoleTeacher, user.ProfileInput{Gender: user.GenderMale, Identifier: "T-100", FullName: "Pak Guru"})
	if err != nil {
		t.Fatal(err)
	}
	env.SetSetting(t, setting.GroupGrading, setting.KeyDefaultWeights, setting.Weights{Assignment: 50, Quiz: 30, Attendance: 20})
	in := classroom.AssignmentInput{SemesterID: current.semesters[0].ID, ClassID: class7A, SubjectID: subject.ID, TeacherID: teacher.User.ID}
	created, err := env.Classrooms.Create(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if created.GradeWeights.Assignment != 50 || created.SubjectName != "Matematika" || created.ClassName != "7A" {
		t.Fatalf("unexpected assignment %+v", created)
	}
	if _, err := env.Classrooms.Create(ctx, in); !fault.HasCode(err, "classroom.assignment_taken") {
		t.Fatalf("expected duplicate assignment conflict, got %v", err)
	}
	mismatch := in
	mismatch.ClassID = class8A
	if _, err := env.Classrooms.Create(ctx, mismatch); err == nil {
		t.Fatal("class from another academic year must be rejected")
	}
	if _, err := env.Users.SetActive(ctx, env.Admin, access.RoleTeacher, teacher.User.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := env.Classrooms.ChangeTeacher(ctx, created.ID, teacher.User.ID); err == nil {
		t.Fatal("inactive teacher must be rejected")
	}
	listed, err := env.Classrooms.List(ctx, classroom.Filter{})
	if err != nil || len(listed) != 1 {
		t.Fatalf("expected one assignment in active semester, got %d %v", len(listed), err)
	}
	if err := env.Academic.DeleteSubject(ctx, subject.ID); !fault.HasCode(err, "common.in_use") {
		t.Fatalf("subject with classrooms must not be deletable, got %v", err)
	}
}

func TestCopyAssignmentsWithPromotion(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	current := createYear(t, env, "2026/2027", 2026)
	next := createYear(t, env, "2027/2028", 2027)
	if _, err := env.Academic.ActivateSemester(ctx, env.Admin, current.semesters[0].ID); err != nil {
		t.Fatal(err)
	}
	class7A := createClass(t, env, current.year.ID, 7, "7A")
	class7B := createClass(t, env, current.year.ID, 7, "7B")
	class8A := createClass(t, env, next.year.ID, 8, "8A")
	teacher, err := env.Users.Create(ctx, env.Admin, access.RoleTeacher, user.ProfileInput{Gender: user.GenderMale, Identifier: "T-200", FullName: "Bu Guru"})
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"MTK", "IPA"} {
		subject, err := env.Academic.CreateSubject(ctx, academic.CatalogInput{Code: code, Name: code})
		if err != nil {
			t.Fatal(err)
		}
		for _, classID := range []uuid.UUID{class7A, class7B} {
			if _, err := env.Classrooms.Create(ctx, classroom.AssignmentInput{
				SemesterID: current.semesters[0].ID, ClassID: classID, SubjectID: subject.ID, TeacherID: teacher.User.ID,
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, nisn := range []string{"0080000001", "0080000002"} {
		if _, err := env.Users.Create(ctx, env.Admin, access.RoleStudent, user.ProfileInput{Gender: user.GenderMale,
			Identifier: nisn, FullName: "Siswa " + nisn, ClassID: &class7A,
		}); err != nil {
			t.Fatal(err)
		}
	}

	sameYear, err := env.Classrooms.CopyAssignments(ctx, current.semesters[1].ID, classroom.CopyInput{SourceSemesterID: current.semesters[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	if sameYear.Created != 4 || sameYear.Skipped != 0 {
		t.Fatalf("expected 4 copied assignments, got %+v", sameYear)
	}
	again, err := env.Classrooms.CopyAssignments(ctx, current.semesters[1].ID, classroom.CopyInput{SourceSemesterID: current.semesters[0].ID})
	if err != nil || again.Created != 0 || again.Skipped != 4 {
		t.Fatalf("copy must be idempotent, got %+v %v", again, err)
	}

	if _, err := env.Classrooms.CopyAssignments(ctx, next.semesters[0].ID, classroom.CopyInput{SourceSemesterID: current.semesters[1].ID}); err == nil {
		t.Fatal("copy across years requires a class map")
	}
	promoted, err := env.Classrooms.CopyAssignments(ctx, next.semesters[0].ID, classroom.CopyInput{
		SourceSemesterID: current.semesters[1].ID,
		ClassMap:         []classroom.ClassMapping{{FromClassID: class7A, ToClassID: class8A}},
		PromoteStudents:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if promoted.Created != 2 || promoted.Promoted != 2 {
		t.Fatalf("expected 2 assignments and 2 promoted students, got %+v", promoted)
	}
	semesterID := next.semesters[0].ID
	listed, err := env.Classrooms.List(ctx, classroom.Filter{SemesterID: &semesterID})
	if err != nil || len(listed) != 2 || listed[0].ClassID != class8A {
		t.Fatalf("expected assignments for 8A, got %+v %v", listed, err)
	}
	students, err := env.Academic.ClassStudentIDs(ctx, class8A)
	if err != nil || len(students) != 2 {
		t.Fatalf("expected 2 students in 8A, got %d %v", len(students), err)
	}
}

func TestMembershipsMarkManagedClassrooms(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	current := createYear(t, env, "2026/2027", 2026)
	if _, err := env.Academic.ActivateSemester(ctx, env.Admin, current.semesters[0].ID); err != nil {
		t.Fatal(err)
	}
	class := createClass(t, env, current.year.ID, 7, "7A")
	subject, err := env.Academic.CreateSubject(ctx, academic.CatalogInput{Code: "IPA", Name: "Ilmu Pengetahuan Alam"})
	if err != nil {
		t.Fatal(err)
	}
	teacher, err := env.Users.Create(ctx, env.Admin, access.RoleTeacher, user.ProfileInput{Gender: user.GenderFemale, Identifier: "T-200", FullName: "Bu Guru"})
	if err != nil {
		t.Fatal(err)
	}
	for _, semester := range current.semesters {
		in := classroom.AssignmentInput{SemesterID: semester.ID, ClassID: class, SubjectID: subject.ID, TeacherID: teacher.User.ID}
		if _, err := env.Classrooms.Create(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	actor := access.Actor{UserID: teacher.User.ID, Role: access.RoleTeacher}
	mine, err := env.Classrooms.Memberships(ctx, actor, nil)
	if err != nil || len(mine) != 1 || !mine[0].CanManage() || !mine[0].Classroom.SemesterActive {
		t.Fatalf("teacher manages the active classroom: %v %+v", err, mine)
	}
	later, err := env.Classrooms.Memberships(ctx, actor, &current.semesters[1].ID)
	if err != nil || len(later) != 1 || later[0].Classroom.SemesterActive {
		t.Fatalf("other semesters are not active: %v %+v", err, later)
	}
	admin, err := env.Classrooms.Memberships(ctx, env.Admin, nil)
	if err != nil || len(admin) != 1 || !admin[0].CanManage() {
		t.Fatalf("admins manage every classroom: %v %+v", err, admin)
	}
}
