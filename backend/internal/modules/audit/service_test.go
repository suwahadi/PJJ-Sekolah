package audit_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/audit"
	"pjj/internal/platform/access"
	"pjj/internal/platform/database"
	"pjj/internal/platform/testkit"
)

func TestRecordListAndRetention(t *testing.T) {
	db := testkit.DB(t)
	clk := testkit.Clock()
	service := audit.NewService(audit.NewRepository(db), clk)
	ctx := context.Background()
	actor := access.Actor{UserID: uuid.New(), Role: access.RoleTeacher, IP: "10.0.0.2", UserAgent: "ua"}
	if _, err := service.Maintain(ctx, 30); err != nil {
		t.Fatal(err)
	}
	if err := service.Record(ctx, audit.Entry{Actor: actor, Action: "attendance.update", Entity: "attendance_record", EntityID: "1", Before: map[string]string{"status": "absent"}, After: map[string]string{"status": "sick"}}); err != nil {
		t.Fatal(err)
	}
	clk.Advance(40 * 24 * time.Hour)
	if _, err := service.Maintain(ctx, 365); err != nil {
		t.Fatal(err)
	}
	if err := service.Record(ctx, audit.Entry{Actor: actor, Action: "grade.update", Entity: "final_grade", EntityID: "2"}); err != nil {
		t.Fatal(err)
	}
	entity := "attendance_record"
	logs, err := service.List(ctx, audit.Filter{Entity: &entity}, database.Page{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 || !strings.Contains(string(logs[0].After), `"sick"`) || logs[0].IP != "10.0.0.2" || logs[0].ActorName != nil {
		t.Fatalf("unexpected logs %+v", logs)
	}
	deleted, err := service.Maintain(ctx, 30)
	if err != nil {
		t.Fatal(err)
	}
	if deleted != 1 {
		t.Fatalf("retention deleted %d rows, want 1", deleted)
	}
	if _, err := db.Pool().Exec(ctx, "UPDATE audit_logs SET action = 'tampered'"); err == nil {
		t.Fatal("audit rows must be immutable")
	}
}
