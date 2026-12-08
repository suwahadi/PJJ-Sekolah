package user_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/academic"
	"pjj/internal/modules/auth"
	"pjj/internal/modules/user"
	"pjj/internal/platform/access"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/sheet"
)

type school struct {
	env    *apptest.Env
	yearID uuid.UUID
	classA uuid.UUID
	classB uuid.UUID
}

func newSchool(t *testing.T) school {
	t.Helper()
	env := apptest.New(t)
	ctx := context.Background()
	start, _ := time.Parse(time.DateOnly, "2026-07-13")
	end, _ := time.Parse(time.DateOnly, "2027-06-30")
	year, err := env.Academic.CreateYear(ctx, academic.YearInput{Name: "2026/2027", StartsOn: start, EndsOn: end})
	if err != nil {
		t.Fatal(err)
	}
	semester, err := env.Academic.CreateSemester(ctx, academic.SemesterInput{AcademicYearID: year.ID, Term: 1, StartsOn: start, EndsOn: start.AddDate(0, 5, 0)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.Academic.ActivateSemester(ctx, env.Admin, semester.ID); err != nil {
		t.Fatal(err)
	}
	classA, err := env.Academic.CreateClass(ctx, academic.ClassInput{AcademicYearID: year.ID, GradeLevel: 7, Name: "7A"})
	if err != nil {
		t.Fatal(err)
	}
	classB, err := env.Academic.CreateClass(ctx, academic.ClassInput{AcademicYearID: year.ID, GradeLevel: 7, Name: "7B"})
	if err != nil {
		t.Fatal(err)
	}
	return school{env: env, yearID: year.ID, classA: classA.ID, classB: classB.ID}
}

func login(t *testing.T, env *apptest.Env, identifier, password string) (auth.Issued, error) {
	t.Helper()
	return env.Auth.Login(context.Background(), auth.LoginInput{Identifier: identifier, Password: password, IP: "10.0.0.9", UserAgent: "test"})
}

func TestCreateStudentWithInitialPasswordAndClass(t *testing.T) {
	s := newSchool(t)
	ctx := context.Background()
	created, err := s.env.Users.Create(ctx, s.env.Admin, access.RoleStudent, user.ProfileInput{Gender: user.GenderFemale,
		Identifier: "0091234567", FullName: "Siti Aminah", Email: " Siti@Example.ID ", ClassID: &s.classA,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.User.ClassName == nil || *created.User.ClassName != "7A" || *created.User.Email != "siti@example.id" ||
		created.User.Gender == nil || *created.User.Gender != user.GenderFemale {
		t.Fatalf("unexpected student %+v", created.User)
	}
	if len(created.InitialPassword) < 8 {
		t.Fatalf("initial password too short: %q", created.InitialPassword)
	}
	var sealed string
	if err := s.env.DB.Pool().QueryRow(ctx, "SELECT initial_password FROM users WHERE id = $1", created.User.ID).Scan(&sealed); err != nil {
		t.Fatal(err)
	}
	opened, err := s.env.Keyring.OpenCredential(sealed)
	if err != nil || opened != created.InitialPassword {
		t.Fatalf("initial password must be stored encrypted and recoverable, got %q %v", opened, err)
	}
	issued, err := login(t, s.env, "0091234567", created.InitialPassword)
	if err != nil {
		t.Fatal(err)
	}
	if !issued.User.MustChangePassword {
		t.Fatal("new accounts must change their password on first login")
	}
	for _, gender := range []string{"", "other"} {
		_, err := s.env.Users.Create(ctx, s.env.Admin, access.RoleStudent, user.ProfileInput{Gender: gender, Identifier: "0091234599", FullName: "Tanpa Gender"})
		invalid, ok := fault.As(err)
		if !ok || invalid.Fields["gender"] == "" {
			t.Fatalf("gender %q must be rejected, got %v", gender, err)
		}
	}
	if _, err := s.env.Users.Create(ctx, s.env.Admin, access.RoleStudent, user.ProfileInput{Gender: user.GenderMale, Identifier: "0091234567", FullName: "Duplikat"}); !fault.HasCode(err, "user.identifier_taken") {
		t.Fatalf("expected duplicate NISN conflict, got %v", err)
	}
	moved, err := s.env.Users.MoveStudent(ctx, s.env.Admin, created.User.ID, s.classB)
	if err != nil || moved.ClassName == nil || *moved.ClassName != "7B" {
		t.Fatalf("expected student moved to 7B, got %+v %v", moved, err)
	}
	actor, _, err := s.env.Auth.Authenticate(ctx, issued.Token, "10.0.0.9", "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.env.Auth.ChangePassword(ctx, actor, created.InitialPassword, "kucing-oranye-77"); err != nil {
		t.Fatal(err)
	}
	var remaining *string
	if err := s.env.DB.Pool().QueryRow(ctx, "SELECT initial_password FROM users WHERE id = $1", created.User.ID).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != nil {
		t.Fatal("initial password must be cleared once the user sets their own password")
	}
}

func TestDeactivationRevokesSessions(t *testing.T) {
	s := newSchool(t)
	ctx := context.Background()
	created, err := s.env.Users.Create(ctx, s.env.Admin, access.RoleTeacher, user.ProfileInput{Gender: user.GenderMale, Identifier: "T-001", FullName: "Rina Wati"})
	if err != nil {
		t.Fatal(err)
	}
	issued, err := login(t, s.env, "T-001", created.InitialPassword)
	if err != nil {
		t.Fatal(err)
	}
	updated, err := s.env.Users.SetActive(ctx, s.env.Admin, access.RoleTeacher, created.User.ID, false)
	if err != nil || updated.IsActive {
		t.Fatalf("expected inactive teacher, got %+v %v", updated, err)
	}
	if _, _, err := s.env.Auth.Authenticate(ctx, issued.Token, "10.0.0.9", "test"); err == nil {
		t.Fatal("sessions of a deactivated account must be revoked")
	}
	if _, err := login(t, s.env, "T-001", created.InitialPassword); !fault.HasCode(err, "auth.account_inactive") {
		t.Fatalf("inactive account must not log in, got %v", err)
	}
	if _, err := s.env.Users.Get(ctx, access.RoleStudent, created.User.ID); !fault.HasCode(err, "common.not_found") {
		t.Fatalf("teacher must not be visible as student, got %v", err)
	}
}

func TestHomeroomTeacherResetsOnlyOwnStudents(t *testing.T) {
	s := newSchool(t)
	ctx := context.Background()
	teacher, err := s.env.Users.Create(ctx, s.env.Admin, access.RoleTeacher, user.ProfileInput{Gender: user.GenderMale, Identifier: "T-002", FullName: "Wali 7A"})
	if err != nil {
		t.Fatal(err)
	}
	own, err := s.env.Users.Create(ctx, s.env.Admin, access.RoleStudent, user.ProfileInput{Gender: user.GenderMale, Identifier: "0090000001", FullName: "Andi", ClassID: &s.classA})
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.env.Users.Create(ctx, s.env.Admin, access.RoleStudent, user.ProfileInput{Gender: user.GenderMale, Identifier: "0090000002", FullName: "Bayu", ClassID: &s.classB})
	if err != nil {
		t.Fatal(err)
	}
	actor := access.Actor{UserID: teacher.User.ID, Role: access.RoleTeacher}
	if _, err := s.env.Users.HomeroomResetPassword(ctx, actor, own.User.ID); !fault.HasCode(err, "user.not_homeroom") {
		t.Fatalf("teacher without homeroom must be refused, got %v", err)
	}
	if _, err := s.env.Academic.SetHomeroom(ctx, s.env.Admin, s.classA, &teacher.User.ID); err != nil {
		t.Fatal(err)
	}
	students, err := s.env.Users.HomeroomStudents(ctx, actor, user.Filter{}, pageOf(20))
	if err != nil || len(students) != 1 || students[0].ID != own.User.ID {
		t.Fatalf("expected only own student, got %+v %v", students, err)
	}
	temporary, err := s.env.Users.HomeroomResetPassword(ctx, actor, own.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := login(t, s.env, "0090000001", temporary); err != nil {
		t.Fatalf("temporary password must work: %v", err)
	}
	if _, err := s.env.Users.HomeroomResetPassword(ctx, actor, other.User.ID); !fault.HasCode(err, "common.not_found") {
		t.Fatalf("other class student must not be resettable, got %v", err)
	}
}

func TestStudentImportPreviewAndAtomicCommit(t *testing.T) {
	s := newSchool(t)
	ctx := context.Background()
	if _, err := s.env.Users.Create(ctx, s.env.Admin, access.RoleStudent, user.ProfileInput{Gender: user.GenderMale, Identifier: "0099999999", FullName: "Sudah Ada"}); err != nil {
		t.Fatal(err)
	}
	bad := strings.Join([]string{
		"NISN;Nama Lengkap;Jenis Kelamin;Email;Kelas",
		"0010000001;Ani;P;ani@example.id;7A",
		"0010000001;Ani Lagi;P;;7A",
		"0010000002;Budi;L;bukan-email;7A",
		"0010000003;Cici;Perempuan;;9Z",
		"0099999999;Dobel;L;;7B",
		";Tanpa NISN;L;;7B",
		"0010000004;Dedi;X;;7B",
		"0010000005;Euis;;;7B",
	}, "\n")
	preview, err := s.env.Users.PreviewImport(ctx, s.env.Admin, user.EntityStudents, "siswa.csv", []byte(bad))
	if err != nil {
		t.Fatal(err)
	}
	codes := map[int]string{}
	for _, problem := range preview.Errors {
		codes[problem.Line] = problem.Code
	}
	expected := map[int]string{3: "user.duplicate_in_file", 4: "user.email_invalid", 5: "user.class_not_found", 6: "user.identifier_taken", 7: "validation.required", 8: "validation.invalid_value", 9: "validation.required"}
	for line, code := range expected {
		if codes[line] != code {
			t.Errorf("line %d: expected %s, got %q (all: %+v)", line, code, codes[line], preview.Errors)
		}
	}
	if preview.TotalRows != 8 || len(preview.Rows) != 1 {
		t.Fatalf("expected 8 rows with 1 valid, got %d/%d", preview.TotalRows, len(preview.Rows))
	}
	if _, err := s.env.Users.CommitImport(ctx, preview.ID); !fault.HasCode(err, "import.has_errors") {
		t.Fatalf("preview with errors must not commit, got %v", err)
	}

	template, err := s.env.Users.ImportTemplate(user.EntityStudents, user.FormatXLSX)
	if err != nil {
		t.Fatal(err)
	}
	header, err := sheet.Read(template.Body)
	if err != nil {
		t.Fatal(err)
	}
	good := strings.Join(header[0], ",") + "\n0010000011,Eka,P,,7A\n0010000012,Fajar,Laki-laki,fajar@example.id,7b\n"
	preview, err = s.env.Users.PreviewImport(ctx, s.env.Admin, user.EntityStudents, "siswa.csv", []byte(good))
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Errors) != 0 || len(preview.Rows) != 2 {
		t.Fatalf("expected clean preview, got %+v", preview.Errors)
	}
	s.env.Queue.Take()
	committing, err := s.env.Users.CommitImport(ctx, preview.ID)
	if err != nil || committing.Status != "committing" {
		t.Fatalf("expected committing status, got %v %v", committing.Status, err)
	}
	if queued := s.env.Queue.Take(); len(queued) != 1 {
		t.Fatalf("expected one queued import job, got %d", len(queued))
	}
	if _, err := s.env.Users.CommitImport(ctx, preview.ID); !fault.HasCode(err, "import.already_processed") {
		t.Fatalf("second commit must be refused, got %v", err)
	}
	if err := s.env.Users.RunImport(ctx, preview.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.env.Users.RunImport(ctx, preview.ID); err != nil {
		t.Fatal(err)
	}
	done, err := s.env.Users.Import(ctx, preview.ID)
	if err != nil || done.Status != user.StatusCommitted {
		t.Fatalf("expected committed import, got %v %v", done.Status, err)
	}
	students, err := s.env.Users.List(ctx, access.RoleStudent, user.Filter{ClassID: &s.classB}, pageOf(20))
	if err != nil || len(students) != 1 || students[0].FullName != "Fajar" {
		t.Fatalf("expected Fajar enrolled in 7B, got %+v %v", students, err)
	}

	conflicting := strings.Join(header[0], ",") + "\n0010000021,Gita,P,,7A\n0010000022,Hadi,L,,7A\n"
	preview, err = s.env.Users.PreviewImport(ctx, s.env.Admin, user.EntityStudents, "siswa.csv", []byte(conflicting))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.env.Users.CommitImport(ctx, preview.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.env.Users.Create(ctx, s.env.Admin, access.RoleStudent, user.ProfileInput{Gender: user.GenderMale, Identifier: "0010000022", FullName: "Penyusup"}); err != nil {
		t.Fatal(err)
	}
	if err := s.env.Users.RunImport(ctx, preview.ID); err != nil {
		t.Fatal(err)
	}
	failed, err := s.env.Users.Import(ctx, preview.ID)
	if err != nil || failed.Status != user.StatusFailed || failed.FailureCode == nil || *failed.FailureCode != "user.identifier_taken" {
		t.Fatalf("expected failed import, got %+v %v", failed, err)
	}
	found, err := s.env.Users.List(ctx, access.RoleStudent, user.Filter{Search: ptr("0010000021")}, pageOf(20))
	if err != nil || len(found) != 0 {
		t.Fatalf("failed import must not leave partial accounts, got %+v %v", found, err)
	}
}

func TestImportRejectsMissingColumnsAndUnknownEntity(t *testing.T) {
	s := newSchool(t)
	ctx := context.Background()
	if _, err := s.env.Users.PreviewImport(ctx, s.env.Admin, user.EntityTeachers, "guru.csv", []byte("Nama Lengkap\nBudi\n")); !fault.HasCode(err, "import.column_missing") {
		t.Fatalf("expected missing column error, got %v", err)
	}
	if _, err := s.env.Users.PreviewImport(ctx, s.env.Admin, "parents", "x.csv", []byte("a\nb\n")); !fault.HasCode(err, "common.not_found") {
		t.Fatalf("expected unknown entity error, got %v", err)
	}
	preview, err := s.env.Users.PreviewImport(ctx, s.env.Admin, user.EntityTeachers, "guru.csv", []byte("nip,full_name,gender\n1980.01,Budi,L\n"))
	if err != nil || len(preview.Rows) != 1 {
		t.Fatalf("english header keys must be accepted, got %+v %v", preview, err)
	}
}

func TestListFiltersByGender(t *testing.T) {
	s := newSchool(t)
	ctx := context.Background()
	ids := map[string]string{}
	for identifier, gender := range map[string]string{"0091110001": user.GenderMale, "0091110002": user.GenderFemale, "0091110003": user.GenderFemale} {
		created, err := s.env.Users.Create(ctx, s.env.Admin, access.RoleStudent, user.ProfileInput{Gender: gender, Identifier: identifier, FullName: "Siswa " + identifier})
		if err != nil {
			t.Fatal(err)
		}
		ids[identifier] = created.User.ID.String()
	}
	if _, err := s.env.DB.Pool().Exec(ctx, "UPDATE users SET gender = NULL WHERE nisn = '0091110003'"); err != nil {
		t.Fatal(err)
	}
	expect := map[string][]string{
		user.GenderMale:   {"0091110001"},
		user.GenderFemale: {"0091110002"},
		user.GenderUnset:  {"0091110003"},
	}
	for gender, want := range expect {
		found, err := s.env.Users.List(ctx, access.RoleStudent, user.Filter{Gender: ptr(gender)}, pageOf(20))
		if err != nil {
			t.Fatal(err)
		}
		if len(found) != len(want) || found[0].ID.String() != ids[want[0]] {
			t.Fatalf("gender %s: expected %v, got %+v", gender, want, found)
		}
	}
	all, err := s.env.Users.List(ctx, access.RoleStudent, user.Filter{}, pageOf(20))
	if err != nil || len(all) != 3 {
		t.Fatalf("no gender filter must list every student, got %d %v", len(all), err)
	}
}

func TestPhoneIsOptionalButValidated(t *testing.T) {
	s := newSchool(t)
	ctx := context.Background()
	for i, phone := range []string{"081234567890", "6281234567890", " 0812345678 "} {
		created, err := s.env.Users.Create(ctx, s.env.Admin, access.RoleTeacher, user.ProfileInput{Gender: user.GenderMale, Identifier: fmt.Sprintf("P-%d", i), FullName: "Guru", Phone: phone})
		if err != nil {
			t.Fatalf("phone %q must be accepted: %v", phone, err)
		}
		if created.User.Phone == nil || *created.User.Phone != strings.TrimSpace(phone) {
			t.Fatalf("phone %q must be stored trimmed, got %v", phone, created.User.Phone)
		}
	}
	for i, phone := range []string{"+6281234567890", "0812-3456-7890", "0812 3456 7890", "08123abc890", "12345678901", "081234567", "0812345678901234"} {
		_, err := s.env.Users.Create(ctx, s.env.Admin, access.RoleTeacher, user.ProfileInput{Gender: user.GenderMale, Identifier: fmt.Sprintf("Q-%d", i), FullName: "Guru", Phone: phone})
		invalid, ok := fault.As(err)
		if !ok || invalid.Fields["phone"] != "user.phone_invalid" {
			t.Fatalf("phone %q must be rejected, got %v", phone, err)
		}
	}
	without, err := s.env.Users.Create(ctx, s.env.Admin, access.RoleTeacher, user.ProfileInput{Gender: user.GenderFemale, Identifier: "P-none", FullName: "Guru"})
	if err != nil || without.User.Phone != nil {
		t.Fatalf("phone must be optional, got %+v %v", without.User, err)
	}
	updated, err := s.env.Users.Update(ctx, s.env.Admin, access.RoleTeacher, without.User.ID, user.ProfileInput{Gender: user.GenderFemale, Identifier: "P-none", FullName: "Guru", Phone: "087700001111"})
	if err != nil || updated.Phone == nil || *updated.Phone != "087700001111" {
		t.Fatalf("phone must be updatable, got %+v %v", updated, err)
	}

	csv := "NIP,Nama Lengkap,Jenis Kelamin,Email,Nomor Telepon\nT-91,Ana,P,,081299990000\nT-92,Beni,L,,0812-9999\nT-93,Cici,P,,\n"
	preview, err := s.env.Users.PreviewImport(ctx, s.env.Admin, user.EntityTeachers, "guru.csv", []byte(csv))
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Rows) != 2 || len(preview.Errors) != 1 || preview.Errors[0].Line != 3 || preview.Errors[0].Field != "phone" {
		t.Fatalf("import must validate the optional phone column: %+v %+v", preview.Rows, preview.Errors)
	}
	if preview.Rows[0].Phone == nil || *preview.Rows[0].Phone != "081299990000" || preview.Rows[1].Phone != nil {
		t.Fatalf("unexpected imported phones %+v", preview.Rows)
	}
}

func TestExportAccountsFollowsFiltersAndTemplate(t *testing.T) {
	s := newSchool(t)
	ctx := context.Background()
	if _, err := s.env.Users.Create(ctx, s.env.Admin, access.RoleStudent, user.ProfileInput{Gender: user.GenderFemale, Identifier: "0092220001", FullName: "Dewi", Phone: "081211112222", Email: "dewi@example.id", ClassID: &s.classA}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.env.Users.Create(ctx, s.env.Admin, access.RoleStudent, user.ProfileInput{Gender: user.GenderMale, Identifier: "0092220002", FullName: "Eko", ClassID: &s.classB}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.env.Users.ExportAccounts(ctx, "parents", user.Filter{}, user.FormatXLSX); !fault.HasCode(err, "common.not_found") {
		t.Fatalf("unknown entity must be rejected, got %v", err)
	}
	file, err := s.env.Users.ExportAccounts(ctx, user.EntityStudents, user.Filter{Gender: ptr(user.GenderFemale)}, user.FormatCSV)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(file.FileName, ".csv") {
		t.Fatalf("unexpected file name %q", file.FileName)
	}
	rows, err := sheet.Read(file.Body)
	if err != nil {
		t.Fatal(err)
	}
	template, err := s.env.Users.ImportTemplate(user.EntityStudents, user.FormatCSV)
	if err != nil {
		t.Fatal(err)
	}
	header, _ := sheet.Read(template.Body)
	if strings.Join(rows[0], "|") != strings.Join(header[0], "|") {
		t.Fatalf("export header must match the import template: %q vs %q", rows[0], header[0])
	}
	if len(rows) != 2 || strings.Join(rows[1], "|") != "0092220001|Dewi|P|dewi@example.id|7A|081211112222" {
		t.Fatalf("export must follow the gender filter and template order, got %q", rows)
	}
	preview, err := s.env.Users.PreviewImport(ctx, s.env.Admin, user.EntityStudents, "data-siswa.csv", file.Body)
	if err != nil || len(preview.Errors) != 1 || preview.Errors[0].Code != "user.identifier_taken" {
		t.Fatalf("exported file must be readable by the importer, got %+v %v", preview.Errors, err)
	}
}
