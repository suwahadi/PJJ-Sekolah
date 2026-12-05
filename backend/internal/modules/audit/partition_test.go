package audit_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/audit"
	"pjj/internal/platform/access"
	"pjj/internal/platform/database"
	"pjj/internal/platform/testkit"
)

func tableExists(t *testing.T, db *database.DB, name string) bool {
	t.Helper()
	var exists bool
	if err := db.Pool().QueryRow(context.Background(), "SELECT to_regclass($1) IS NOT NULL", name).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	return exists
}

func auditRows(t *testing.T, db *database.DB) int {
	t.Helper()
	var count int
	if err := db.Pool().QueryRow(context.Background(), "SELECT count(*) FROM audit_logs").Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func record(t *testing.T, service *audit.Service) {
	t.Helper()
	actor := access.Actor{UserID: uuid.New(), Role: access.RoleAdmin, IP: "10.0.0.1", UserAgent: "ua"}
	if err := service.Record(context.Background(), audit.Entry{Actor: actor, Action: "setting.update", Entity: "setting", EntityID: "x"}); err != nil {
		t.Fatal(err)
	}
}

func TestExpiredMonthlyPartitionsAreDropped(t *testing.T) {
	db := testkit.DB(t)
	clk := testkit.Clock()
	service := audit.NewService(audit.NewRepository(db), clk)
	ctx := context.Background()
	if _, err := service.Maintain(ctx, 30); err != nil {
		t.Fatal(err)
	}
	record(t, service)
	expired := "audit_logs_" + clk.Now().Format("200601")

	clk.Advance(400 * 24 * time.Hour)
	removed, err := service.Maintain(ctx, 30)
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 || tableExists(t, db, expired) || auditRows(t, db) != 0 {
		t.Fatalf("an expired month must be dropped whole, removed %d", removed)
	}
	if !tableExists(t, db, "audit_logs_"+clk.Now().Format("200601")) {
		t.Fatal("the current month partition must exist")
	}
	record(t, service)
	if auditRows(t, db) != 1 {
		t.Fatal("new entries must still be recorded")
	}
}

func TestRetentionRunsWhenPartitionCreationFails(t *testing.T) {
	db := testkit.DB(t)
	clk := testkit.Clock()
	service := audit.NewService(audit.NewRepository(db), clk)
	ctx := context.Background()
	if _, err := service.Maintain(ctx, 30); err != nil {
		t.Fatal(err)
	}
	record(t, service)
	future := clk.Now().AddDate(0, 6, 0)
	if _, err := db.Pool().Exec(ctx,
		"INSERT INTO audit_logs (created_at, actor_role, action, entity, entity_id, ip, user_agent) VALUES ($1, 'admin', 'x', 'x', 'x', '', '')", future); err != nil {
		t.Fatal(err)
	}

	clk.Advance(6 * 30 * 24 * time.Hour)
	if _, err := service.Maintain(ctx, 30); err == nil {
		t.Fatal("a blocked partition must be reported")
	}
	if auditRows(t, db) != 1 {
		t.Fatalf("expired rows must be removed even when a partition cannot be created, got %d rows", auditRows(t, db))
	}
}
