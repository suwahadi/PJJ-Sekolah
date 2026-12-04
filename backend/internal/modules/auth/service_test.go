package auth_test

import (
	"context"
	"testing"
	"time"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/auth"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/user"
	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/fault"
)

type fixture struct {
	auth     *auth.Service
	users    *user.Service
	settings *setting.Service
	clock    *clock.Manual
	jobs     *apptest.Jobs
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	env := apptest.New(t)
	return fixture{auth: env.Auth, users: env.Users, settings: env.Settings, clock: env.Clock, jobs: env.Queue}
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
