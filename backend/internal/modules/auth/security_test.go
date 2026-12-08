package auth_test

import (
	"context"
	"regexp"
	"testing"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/auth"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/user"
	"pjj/internal/platform/access"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/mailer"
)

func loginFrom(t *testing.T, svc *auth.Service, identifier, password, ip string) (auth.Issued, error) {
	t.Helper()
	return svc.Login(context.Background(), auth.LoginInput{Identifier: identifier, Password: password, IP: ip, UserAgent: "ua"})
}

func TestLockoutIsScopedToTheAttackingNetwork(t *testing.T) {
	env := apptest.New(t)
	_, password, err := env.Users.CreateAdmin(context.Background(), "operator", "Operator")
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		_, _ = loginFrom(t, env.Auth, "operator", "salah", "203.0.113.9")
	}
	if _, err := loginFrom(t, env.Auth, "operator", password, "203.0.113.9"); !fault.HasCode(err, "auth.account_locked") {
		t.Fatalf("attacker network should stay locked, got %v", err)
	}
	if _, err := loginFrom(t, env.Auth, "operator", password, "198.51.100.7"); err != nil {
		t.Fatalf("owner on another network must still log in: %v", err)
	}
}

func TestGlobalCeilingLocksAcrossNetworks(t *testing.T) {
	env := apptest.New(t)
	env.SetSetting(t, setting.GroupAuth, setting.KeyLockoutGlobalPerHour, 5)
	_, password, err := env.Users.CreateAdmin(context.Background(), "operator", "Operator")
	if err != nil {
		t.Fatal(err)
	}
	for i := range 5 {
		_, _ = loginFrom(t, env.Auth, "operator", "salah", "203.0.113."+string(rune('1'+i)))
	}
	if _, err := loginFrom(t, env.Auth, "operator", password, "198.51.100.7"); !fault.HasCode(err, "auth.account_locked") {
		t.Fatalf("global ceiling should lock the account, got %v", err)
	}
}

func TestSuccessfulLoginsDoNotUseTheIPLimit(t *testing.T) {
	env := apptest.New(t)
	env.SetSetting(t, setting.GroupRateLimit, setting.KeyRateLoginPerIP, 2)
	_, password, err := env.Users.CreateAdmin(context.Background(), "operator", "Operator")
	if err != nil {
		t.Fatal(err)
	}
	for range 4 {
		if _, err := loginFrom(t, env.Auth, "operator", password, "10.1.1.1"); err != nil {
			t.Fatalf("shared lab IP must allow successful logins: %v", err)
		}
	}
	for range 2 {
		_, _ = loginFrom(t, env.Auth, "tidak-ada", "salah", "10.1.1.1")
	}
	if _, err := loginFrom(t, env.Auth, "operator", password, "10.1.1.1"); !fault.HasCode(err, "auth.too_many_attempts") {
		t.Fatalf("failed attempts should hit the IP limit, got %v", err)
	}
}

func TestConfirmPasswordIsThrottled(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	_, password, err := env.Users.CreateAdmin(ctx, "operator", "Operator")
	if err != nil {
		t.Fatal(err)
	}
	issued, err := loginFrom(t, env.Auth, "operator", password, "10.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	actor, _, err := env.Auth.Authenticate(ctx, issued.Token, "10.0.0.1", "ua")
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		_ = env.Auth.ConfirmPassword(ctx, actor, "salah")
	}
	if err := env.Auth.ConfirmPassword(ctx, actor, password); !fault.HasCode(err, "auth.account_locked") {
		t.Fatalf("confirm password should lock after repeated failures, got %v", err)
	}
}

var tokenPattern = regexp.MustCompile(`token=([A-Za-z0-9_-]+)`)

func resetTokens(t *testing.T, jobs *apptest.Jobs) []string {
	t.Helper()
	var tokens []string
	for _, job := range jobs.Take() {
		if mail, ok := job.(mailer.SendArgs); ok {
			if match := tokenPattern.FindStringSubmatch(mail.Text); match != nil {
				tokens = append(tokens, match[1])
			}
		}
	}
	return tokens
}

func TestResetIsLimitedPerAccountAndReplacesOldTokens(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	if _, err := env.Users.Create(ctx, env.Admin, access.RoleTeacher, user.ProfileInput{Gender: user.GenderMale,
		Identifier: "198001012005011001", FullName: "Guru Uji", Email: "guru@example.com",
	}); err != nil {
		t.Fatal(err)
	}
	env.Queue.Take()
	for range 2 {
		if err := env.Auth.RequestReset(ctx, "198001012005011001", "10.0.0.1"); err != nil {
			t.Fatal(err)
		}
	}
	tokens := resetTokens(t, env.Queue)
	if len(tokens) != 2 {
		t.Fatalf("tokens = %d, want 2", len(tokens))
	}
	if err := env.Auth.ConfirmReset(ctx, tokens[0], "password-baru-123", "", ""); !fault.HasCode(err, "auth.reset_token_invalid") {
		t.Fatalf("older token must be invalid, got %v", err)
	}
	if err := env.Auth.ConfirmReset(ctx, tokens[1], "password-baru-123", "", ""); err != nil {
		t.Fatalf("latest token must work: %v", err)
	}
	if err := env.Auth.RequestReset(ctx, "198001012005011001", "10.0.0.2"); err != nil {
		t.Fatal(err)
	}
	if err := env.Auth.RequestReset(ctx, "198001012005011001", "10.0.0.3"); !fault.HasCode(err, "auth.too_many_attempts") {
		t.Fatalf("fourth reset in an hour must be limited, got %v", err)
	}
}

func TestRevokedSessionStaysRevoked(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	created, password, err := env.Users.CreateAdmin(ctx, "operator", "Operator")
	if err != nil {
		t.Fatal(err)
	}
	issued, err := loginFrom(t, env.Auth, "operator", password, "10.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	actor, _, err := env.Auth.Authenticate(ctx, issued.Token, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := env.Auth.ForceLogout(ctx, env.Admin, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := env.Auth.Authenticate(ctx, issued.Token, "", ""); !fault.HasCode(err, fault.ErrUnauthorized.Code) {
		t.Fatalf("revoked session must be rejected, got %v", err)
	}
	active, err := env.Auth.SessionActive(ctx, actor.SessionID)
	if err != nil || active {
		t.Fatalf("session should be inactive after force logout: %v %v", active, err)
	}
}
