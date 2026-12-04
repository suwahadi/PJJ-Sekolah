package setting_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"pjj/internal/modules/audit"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/testkit"
)

func newService(t *testing.T) (*setting.Service, *audit.Service) {
	t.Helper()
	db := testkit.DB(t)
	clk := testkit.Clock()
	auditService := audit.NewService(audit.NewRepository(db), clk)
	service := setting.NewService(setting.NewRepository(db), db, testkit.Cache(t), testkit.Keyring(t), clk, auditService, testkit.Logger())
	return service, auditService
}

func TestDefaultsWithoutStoredValues(t *testing.T) {
	service, _ := newService(t)
	ctx := context.Background()
	if got := service.Int(ctx, setting.KeyViolationLimit); got != 3 {
		t.Fatalf("violation limit = %d", got)
	}
	if got := service.Weights(ctx, setting.KeyDefaultWeights); got != (setting.Weights{Assignment: 40, Quiz: 40, Attendance: 20}) {
		t.Fatalf("weights = %+v", got)
	}
	if got := service.Int(ctx, setting.KeyMaxDevicesStudent); got != 1 {
		t.Fatalf("student devices = %d", got)
	}
}

func TestUpdateGroupPersistsAuditsAndMasksSecrets(t *testing.T) {
	service, auditService := newService(t)
	ctx := context.Background()
	admin := access.Actor{Role: access.RoleAdmin, IP: "127.0.0.1", UserAgent: "test"}
	err := service.UpdateGroup(ctx, admin, setting.GroupMail, map[string]json.RawMessage{
		setting.KeyMailSMTPPassword: json.RawMessage(`"super-secret"`),
		setting.KeyMailSMTPPort:     json.RawMessage(`465`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := service.Int(ctx, setting.KeyMailSMTPPort); got != 465 {
		t.Fatalf("port = %d", got)
	}
	secret, err := service.Secret(ctx, setting.KeyMailSMTPPassword)
	if err != nil || secret != "super-secret" {
		t.Fatalf("secret = %q, %v", secret, err)
	}
	for _, view := range service.Groups(ctx)[setting.GroupMail] {
		if view.Definition.Key == setting.KeyMailSMTPPassword && (view.Value != nil || !view.IsSet) {
			t.Fatalf("secret leaked or not flagged: %+v", view)
		}
	}
	logs, err := auditService.List(ctx, audit.Filter{}, database.Page{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 2 {
		t.Fatalf("audit entries = %d", len(logs))
	}
	for _, log := range logs {
		if string(log.After) == `{"value":"super-secret"}` {
			t.Fatal("secret written to audit log")
		}
	}
}

func TestUpdateGroupRejectsInvalidAndForeignKeys(t *testing.T) {
	service, _ := newService(t)
	ctx := context.Background()
	admin := access.Actor{Role: access.RoleAdmin}
	err := service.UpdateGroup(ctx, admin, setting.GroupExam, map[string]json.RawMessage{
		setting.KeyViolationLimit: json.RawMessage(`999`),
	})
	appErr, ok := fault.As(err)
	if !ok || appErr.Fields[setting.KeyViolationLimit] != fault.CodeOutOfRange {
		t.Fatalf("expected out of range, got %v", err)
	}
	err = service.UpdateGroup(ctx, admin, setting.GroupExam, map[string]json.RawMessage{
		setting.KeyAppName: json.RawMessage(`"Lain"`),
	})
	if !fault.HasCode(err, "setting.unknown_key") {
		t.Fatalf("expected unknown key, got %v", err)
	}
	err = service.UpdateGroup(ctx, admin, setting.GroupNotify, map[string]json.RawMessage{
		setting.KeyVAPIDPublicKey: json.RawMessage(`"x"`),
	})
	if !fault.HasCode(err, "setting.read_only") {
		t.Fatalf("expected read only, got %v", err)
	}
}

func TestGroupCheckBlocksSave(t *testing.T) {
	service, _ := newService(t)
	ctx := context.Background()
	blocked := errors.New("blocked")
	service.RegisterCheck(setting.GroupStorage, func(ctx context.Context, proposed setting.Reader) error {
		if proposed.String(ctx, setting.KeyStorageDriver) == setting.StorageExternal {
			return blocked
		}
		return nil
	})
	err := service.UpdateGroup(ctx, access.Actor{Role: access.RoleAdmin}, setting.GroupStorage, map[string]json.RawMessage{
		setting.KeyStorageDriver: json.RawMessage(`"external"`),
	})
	if !errors.Is(err, blocked) {
		t.Fatalf("expected check failure, got %v", err)
	}
	if got := service.String(ctx, setting.KeyStorageDriver); got != setting.StorageGarage {
		t.Fatalf("driver changed despite failed check: %s", got)
	}
}
