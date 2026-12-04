package auth_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/riverqueue/river"

	"pjj/internal/modules/audit"
	"pjj/internal/modules/auth"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/user"
	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/crypto"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/testkit"
)

type recordingJobs struct {
	inserted []river.JobArgs
}

func (r *recordingJobs) Enqueue(_ context.Context, args river.JobArgs, _ *river.InsertOpts) error {
	r.inserted = append(r.inserted, args)
	return nil
}

type fixture struct {
	auth     *auth.Service
	users    *user.Service
	settings *setting.Service
	clock    *clock.Manual
	jobs     *recordingJobs
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	db := testkit.DB(t)
	redisCache := testkit.Cache(t)
	clk := testkit.Clock()
	auditService := audit.NewService(audit.NewRepository(db), clk)
	settings := setting.NewService(setting.NewRepository(db), db, redisCache, testkit.Keyring(t), clk, auditService, testkit.Logger())
	admin := access.Actor{Role: access.RoleAdmin}
	if err := settings.UpdateGroup(context.Background(), admin, setting.GroupAuth, map[string]json.RawMessage{
		setting.KeyArgonMemoryKiB:  json.RawMessage(`8192`),
		setting.KeyArgonIterations: json.RawMessage(`1`),
	}); err != nil {
		t.Fatal(err)
	}
	jobs := &recordingJobs{}
	authService := auth.NewService(auth.Deps{
		Repo: auth.NewRepository(db), DB: db, Cache: redisCache, Settings: settings, Hasher: crypto.NewHasher(4),
		Clock: clk, Audit: auditService, Jobs: jobs, Logger: testkit.Logger(), PublicOrigin: "https://203.0.113.10",
	})
	return fixture{
		auth: authService, users: user.NewService(user.NewRepository(db), db, authService),
		settings: settings, clock: clk, jobs: jobs,
	}
}

func (f fixture) login(t *testing.T, identifier, password, ua string) (auth.Issued, error) {
	t.Helper()
	return f.auth.Login(context.Background(), auth.LoginInput{Identifier: identifier, Password: password, IP: "10.0.0.1", UserAgent: ua})
}

func TestLoginAuthenticateAndForcedPasswordChange(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	created, password, err := f.users.CreateAdmin(ctx, "operator", "Operator Sekolah")
	if err != nil {
		t.Fatal(err)
	}
	issued, err := f.login(t, "OPERATOR", password, "Mozilla/5.0 (Linux; Android 12) Chrome/120")
	if err != nil {
		t.Fatal(err)
	}
	actor, csrf, err := f.auth.Authenticate(ctx, issued.Token, "10.0.0.1", "ua")
	if err != nil {
		t.Fatal(err)
	}
	if actor.UserID != created.ID || !actor.MustChangePassword || csrf != issued.CSRFToken {
		t.Fatalf("unexpected actor %+v", actor)
	}
	renewed, err := f.auth.ChangePassword(ctx, actor, password, "password-baru-123")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.auth.Authenticate(ctx, issued.Token, "", ""); !fault.HasCode(err, fault.ErrUnauthorized.Code) {
		t.Fatalf("old token still valid: %v", err)
	}
	actor, _, err = f.auth.Authenticate(ctx, renewed.Token, "", "")
	if err != nil || actor.MustChangePassword {
		t.Fatalf("renewed session invalid: %+v %v", actor, err)
	}
}

func TestLockoutAfterRepeatedFailures(t *testing.T) {
	f := newFixture(t)
	_, password, err := f.users.CreateAdmin(context.Background(), "operator", "Operator")
	if err != nil {
		t.Fatal(err)
	}
	for range 4 {
		if _, err := f.login(t, "operator", "salah", "ua"); !fault.HasCode(err, "auth.invalid_credentials") {
			t.Fatalf("expected invalid credentials, got %v", err)
		}
	}
	if _, err := f.login(t, "operator", "salah", "ua"); !fault.HasCode(err, "auth.account_locked") {
		t.Fatalf("expected lock on 5th failure, got %v", err)
	}
	if _, err := f.login(t, "operator", password, "ua"); !fault.HasCode(err, "auth.account_locked") {
		t.Fatalf("expected locked even with right password, got %v", err)
	}
}

func TestDeviceLimitRevokesOldestSession(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	_, password, err := f.users.CreateAdmin(ctx, "operator", "Operator")
	if err != nil {
		t.Fatal(err)
	}
	first, err := f.login(t, "operator", password, "ua-1")
	if err != nil {
		t.Fatal(err)
	}
	f.clock.Advance(time.Second)
	second, err := f.login(t, "operator", password, "ua-2")
	if err != nil {
		t.Fatal(err)
	}
	f.clock.Advance(time.Second)
	if _, err := f.login(t, "operator", password, "ua-3"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.auth.Authenticate(ctx, first.Token, "", ""); err == nil {
		t.Fatal("oldest session should be revoked when admin limit of 2 is exceeded")
	}
	if _, _, err := f.auth.Authenticate(ctx, second.Token, "", ""); err != nil {
		t.Fatalf("second session should survive: %v", err)
	}
}

func TestIdleTimeoutExpiresSession(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	_, password, err := f.users.CreateAdmin(ctx, "operator", "Operator")
	if err != nil {
		t.Fatal(err)
	}
	issued, err := f.login(t, "operator", password, "ua")
	if err != nil {
		t.Fatal(err)
	}
	f.clock.Advance(119 * time.Minute)
	if _, _, err := f.auth.Authenticate(ctx, issued.Token, "", ""); err != nil {
		t.Fatalf("session should still be active: %v", err)
	}
	f.clock.Advance(121 * time.Minute)
	if _, _, err := f.auth.Authenticate(ctx, issued.Token, "", ""); !fault.HasCode(err, "auth.session_expired") && !fault.HasCode(err, fault.ErrUnauthorized.Code) {
		t.Fatalf("expected expiry, got %v", err)
	}
}

func TestTemporaryResetForcesChangeAndRevokes(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	created, password, err := f.users.CreateAdmin(ctx, "operator", "Operator")
	if err != nil {
		t.Fatal(err)
	}
	issued, err := f.login(t, "operator", password, "ua")
	if err != nil {
		t.Fatal(err)
	}
	temporary, err := f.auth.ResetToTemporary(ctx, access.Actor{Role: access.RoleAdmin}, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.auth.Authenticate(ctx, issued.Token, "", ""); err == nil {
		t.Fatal("sessions must be revoked after reset")
	}
	renewed, err := f.login(t, "operator", temporary, "ua")
	if err != nil {
		t.Fatal(err)
	}
	if !renewed.User.MustChangePassword {
		t.Fatal("temporary password must force a change")
	}
}
