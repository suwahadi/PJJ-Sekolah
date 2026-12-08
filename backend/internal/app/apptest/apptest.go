package apptest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"pjj/internal/app"
	"pjj/internal/modules/academic"
	"pjj/internal/modules/backup"
	"pjj/internal/modules/classroom"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/user"
	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/push"
	"pjj/internal/platform/storage"
	"pjj/internal/platform/testkit"
)

type Jobs struct {
	mu        sync.Mutex
	Inserted  []river.JobArgs
	ManyErr   error
	scheduled []*time.Time
}

func (j *Jobs) Enqueue(_ context.Context, args river.JobArgs, opts *river.InsertOpts) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.Inserted = append(j.Inserted, args)
	var at *time.Time
	if opts != nil && !opts.ScheduledAt.IsZero() {
		scheduled := opts.ScheduledAt
		at = &scheduled
	}
	j.scheduled = append(j.scheduled, at)
	return nil
}

func (j *Jobs) EnqueueMany(ctx context.Context, args []river.JobArgs) error {
	j.mu.Lock()
	err := j.ManyErr
	j.mu.Unlock()
	if err != nil {
		return err
	}
	for _, a := range args {
		if err := j.Enqueue(ctx, a, nil); err != nil {
			return err
		}
	}
	return nil
}

func (j *Jobs) Take() []river.JobArgs {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := j.Inserted
	j.Inserted, j.scheduled = nil, nil
	return out
}

type Scheduled struct {
	Args river.JobArgs
	At   *time.Time
}

func (j *Jobs) TakeScheduled() []Scheduled {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make([]Scheduled, len(j.Inserted))
	for i, args := range j.Inserted {
		out[i] = Scheduled{Args: args, At: j.scheduled[i]}
	}
	j.Inserted, j.scheduled = nil, nil
	return out
}

type PushRecorder struct {
	mu   sync.Mutex
	Sent []push.Message
	Subs []push.Subscription
	Err  error
}

func (p *PushRecorder) Send(_ context.Context, keys push.Keys, _ string, sub push.Subscription, msg push.Message, _ time.Time) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if keys.Public == "" || keys.Private == "" {
		return push.ErrInvalidKeys
	}
	if p.Err != nil {
		return p.Err
	}
	p.Sent = append(p.Sent, msg)
	p.Subs = append(p.Subs, sub)
	return nil
}

type Store struct {
	mu       sync.Mutex
	Objects  map[string][]byte
	Remote   map[string][]byte
	Active   string
	External bool
}

func (s *Store) bucket(backend string) (map[string][]byte, error) {
	switch backend {
	case storage.BackendLocal:
		return s.Objects, nil
	case storage.BackendExternal:
		if !s.External {
			return nil, storage.ErrBackendUnavailable
		}
		if s.Remote == nil {
			s.Remote = map[string][]byte{}
		}
		return s.Remote, nil
	}
	return nil, storage.ErrBackendUnavailable
}

func (s *Store) ActiveBackend(context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Active == "" {
		return storage.BackendLocal, nil
	}
	return s.Active, nil
}

func (s *Store) Backends(context.Context) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.External {
		return []string{storage.BackendLocal, storage.BackendExternal}, nil
	}
	return []string{storage.BackendLocal}, nil
}

func (s *Store) PutIn(_ context.Context, backend, key string, body io.Reader, _ int64, _ string) error {
	data, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	objects, err := s.bucket(backend)
	if err != nil {
		return err
	}
	objects[key] = data
	return nil
}

func (s *Store) GetFrom(_ context.Context, backend, key string) (io.ReadCloser, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	objects, err := s.bucket(backend)
	if err != nil {
		return nil, err
	}
	data, ok := objects[key]
	if !ok {
		return nil, fmt.Errorf("object %s: %w", key, storage.ErrObjectMissing)
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (s *Store) DeleteFrom(_ context.Context, backend, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	objects, err := s.bucket(backend)
	if err != nil {
		return err
	}
	delete(objects, key)
	return nil
}

func (s *Store) PresignFrom(_ context.Context, backend, key, _, _ string, _ bool) (string, error) {
	return "https://files.test/" + backend + "/" + key, nil
}

func (s *Store) WalkIn(_ context.Context, backend string, fn func(storage.Object) error) error {
	s.mu.Lock()
	objects, err := s.bucket(backend)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	listed := make([]storage.Object, 0, len(objects))
	for key, data := range objects {
		listed = append(listed, storage.Object{Key: key, Size: int64(len(data))})
	}
	s.mu.Unlock()
	sort.Slice(listed, func(i, j int) bool { return listed[i].Key < listed[j].Key })
	for _, object := range listed {
		if err := fn(object); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) Has(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.Objects[key]
	return ok
}

func (s *Store) HasRemote(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.Remote[key]
	return ok
}

func (s *Store) Switch(backend string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.External = s.External || backend == storage.BackendExternal
	s.Active = backend
}

const (
	CertificateLifetime = 60 * 24 * time.Hour
	pgBinEnv            = "TEST_PG_BIN"
	pgContainerEnv      = "TEST_PG_CONTAINER"
	containerPGAddr     = "localhost:5432"
)

type Env struct {
	*app.Container
	Clock         *clock.Manual
	Queue         *Jobs
	Files         *Store
	Push          *PushRecorder
	Admin         access.Actor
	AdminPassword string
	Tools         backup.Postgres
}

func containerTools(t *testing.T, container, databaseURL string) string {
	t.Helper()
	parsed, err := url.Parse(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, tool := range []string{"pg_dump", "pg_restore", "psql"} {
		script := "#!/usr/bin/env bash\nargs=()\nfor arg in \"$@\"; do args+=(\"${arg/" + parsed.Host + "/" + containerPGAddr + "}\"); done\n" +
			"exec docker exec -i -e PGPASSWORD " + container + " " + tool + " \"${args[@]}\"\n"
		path := filepath.Join(dir, tool)
		if err := os.WriteFile(path, []byte(script), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func pgTools(t *testing.T, databaseURL string) backup.Postgres {
	tools := backup.NewPostgres(databaseURL)
	dir := os.Getenv(pgBinEnv)
	if container := os.Getenv(pgContainerEnv); dir == "" && container != "" {
		dir = containerTools(t, container, databaseURL)
	}
	if dir != "" {
		tools.DumpBin = filepath.Join(dir, "pg_dump")
		tools.RestoreBin = filepath.Join(dir, "pg_restore")
		tools.PsqlBin = filepath.Join(dir, "psql")
	}
	return tools
}

func (e *Env) RequirePGTools(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	var serverVersion int
	if err := e.DB.Pool().QueryRow(ctx, "SELECT current_setting('server_version_num')::int").Scan(&serverVersion); err != nil {
		t.Fatal(err)
	}
	major := strconv.Itoa(serverVersion / 10000)
	for _, bin := range []string{e.Tools.DumpBin, e.Tools.RestoreBin, e.Tools.PsqlBin} {
		out, err := exec.CommandContext(ctx, bin, "--version").Output()
		fields := strings.Fields(string(out))
		if err != nil || len(fields) < 3 || strings.Split(fields[2], ".")[0] != major {
			t.Skipf("%s %s is not usable against PostgreSQL %s; set %s or %s", bin, strings.TrimSpace(string(out)), major, pgBinEnv, pgContainerEnv)
		}
	}
}

func New(t *testing.T) *Env {
	t.Helper()
	clk := testkit.Clock()
	queue := &Jobs{}
	files := &Store{Objects: map[string][]byte{}}
	pushes := &PushRecorder{}
	db := testkit.DB(t)
	cfg := config.Config{PublicHost: "203.0.113.10", DatabaseURL: db.Pool().Config().ConnString(), BackupDir: t.TempDir()}
	expiry := clk.Now().Add(CertificateLifetime)
	tools := pgTools(t, cfg.DatabaseURL)
	container := app.Assemble(app.Parts{
		Config: cfg, Logger: testkit.Logger(), Clock: clk, DB: db, Cache: testkit.Cache(t),
		Keyring: testkit.Keyring(t), Jobs: queue, Store: files, Push: pushes, Database: tools,
		Certificates: func(context.Context) (*time.Time, error) { return &expiry, nil },
	})
	env := &Env{Container: container, Clock: clk, Queue: queue, Files: files, Push: pushes, Tools: tools}
	ctx := context.Background()
	admin, password, err := container.Users.CreateAdmin(ctx, "admin", "Administrator")
	if err != nil {
		t.Fatal(err)
	}
	env.AdminPassword = password
	env.Admin = access.Actor{UserID: admin.ID, Role: access.RoleAdmin, IP: "10.0.0.1", UserAgent: "test"}
	if err := container.Settings.UpdateGroup(ctx, env.Admin, setting.GroupAuth, map[string]json.RawMessage{
		setting.KeyArgonMemoryKiB:  json.RawMessage(`8192`),
		setting.KeyArgonIterations: json.RawMessage(`1`),
	}); err != nil {
		t.Fatal(err)
	}
	return env
}

func (e *Env) Server(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(e.Handler())
	t.Cleanup(server.Close)
	return server
}

func (e *Env) SetSetting(t *testing.T, group, key string, value any) {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Settings.UpdateGroup(context.Background(), e.Admin, group, map[string]json.RawMessage{key: raw}); err != nil {
		t.Fatal(err)
	}
}

type School struct {
	env        *Env
	YearID     uuid.UUID
	SemesterID uuid.UUID
	SubjectID  uuid.UUID
	sequence   int
}

type Room struct {
	ID       uuid.UUID
	ClassID  uuid.UUID
	Teacher  access.Actor
	Students []access.Actor
}

func (e *Env) School(t *testing.T) *School {
	t.Helper()
	ctx := context.Background()
	start := time.Date(2026, 7, 13, 0, 0, 0, 0, time.UTC)
	year, err := e.Academic.CreateYear(ctx, academic.YearInput{Name: "2026/2027", StartsOn: start, EndsOn: start.AddDate(1, 0, -14)})
	if err != nil {
		t.Fatal(err)
	}
	semester, err := e.Academic.CreateSemester(ctx, academic.SemesterInput{AcademicYearID: year.ID, Term: 1, StartsOn: start, EndsOn: start.AddDate(0, 5, 0)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Academic.ActivateSemester(ctx, e.Admin, semester.ID); err != nil {
		t.Fatal(err)
	}
	subject, err := e.Academic.CreateSubject(ctx, academic.CatalogInput{Code: "MTK", Name: "Matematika"})
	if err != nil {
		t.Fatal(err)
	}
	return &School{env: e, YearID: year.ID, SemesterID: semester.ID, SubjectID: subject.ID}
}

func (s *School) next(prefix string) string {
	s.sequence++
	return fmt.Sprintf("%s-%03d", prefix, s.sequence)
}

func (s *School) Teacher(t *testing.T) access.Actor {
	t.Helper()
	created, err := s.env.Users.Create(context.Background(), s.env.Admin, access.RoleTeacher, user.ProfileInput{Gender: user.GenderMale, Identifier: s.next("T"), FullName: s.next("Guru")})
	if err != nil {
		t.Fatal(err)
	}
	return access.Actor{UserID: created.User.ID, Role: access.RoleTeacher, IP: "10.0.0.2", UserAgent: "test"}
}

func (s *School) Room(t *testing.T, teacher access.Actor, students int) Room {
	t.Helper()
	ctx := context.Background()
	class, err := s.env.Academic.CreateClass(ctx, academic.ClassInput{AcademicYearID: s.YearID, GradeLevel: 7, Name: s.next("7")})
	if err != nil {
		t.Fatal(err)
	}
	room := Room{ClassID: class.ID, Teacher: teacher}
	for range students {
		created, err := s.env.Users.Create(ctx, s.env.Admin, access.RoleStudent, user.ProfileInput{Gender: user.GenderMale,
			Identifier: s.next("1000"), FullName: s.next("Siswa"), ClassID: &class.ID,
		})
		if err != nil {
			t.Fatal(err)
		}
		room.Students = append(room.Students, access.Actor{UserID: created.User.ID, Role: access.RoleStudent, IP: "10.0.0.3", UserAgent: "test"})
	}
	assigned, err := s.env.Classrooms.Create(ctx, classroom.AssignmentInput{
		SemesterID: s.SemesterID, ClassID: class.ID, SubjectID: s.SubjectID, TeacherID: teacher.UserID,
	})
	if err != nil {
		t.Fatal(err)
	}
	room.ID = assigned.ID
	return room
}
