package apptest

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/riverqueue/river"

	"pjj/internal/app"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/testkit"
)

type Jobs struct {
	mu       sync.Mutex
	Inserted []river.JobArgs
}

func (j *Jobs) Enqueue(_ context.Context, args river.JobArgs, _ *river.InsertOpts) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.Inserted = append(j.Inserted, args)
	return nil
}

func (j *Jobs) Take() []river.JobArgs {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := j.Inserted
	j.Inserted = nil
	return out
}

type Env struct {
	*app.Container
	Clock         *clock.Manual
	Queue         *Jobs
	Admin         access.Actor
	AdminPassword string
}

func New(t *testing.T) *Env {
	t.Helper()
	clk := testkit.Clock()
	queue := &Jobs{}
	container := app.Assemble(app.Parts{
		Config: config.Config{PublicHost: "203.0.113.10"},
		Logger: testkit.Logger(), Clock: clk, DB: testkit.DB(t), Cache: testkit.Cache(t),
		Keyring: testkit.Keyring(t), Jobs: queue,
	})
	env := &Env{Container: container, Clock: clk, Queue: queue}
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
