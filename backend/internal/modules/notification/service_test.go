package notification_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/announcement"
	"pjj/internal/modules/assignment"
	"pjj/internal/modules/attendance"
	"pjj/internal/modules/material"
	"pjj/internal/modules/notification"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/user"
	"pjj/internal/platform/access"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/i18n"
	"pjj/internal/platform/mailer"
	"pjj/internal/platform/push"
)

func fanouts(t *testing.T, env *apptest.Env) []apptest.Scheduled {
	t.Helper()
	var out []apptest.Scheduled
	for _, job := range env.Queue.TakeScheduled() {
		if _, ok := job.Args.(notification.FanoutArgs); ok {
			out = append(out, job)
		}
	}
	return out
}

func run(t *testing.T, env *apptest.Env, job river.JobArgs) int {
	t.Helper()
	args := job.(notification.FanoutArgs)
	created, err := env.Notifications.Fanout(context.Background(), args.Topic, args.EntityID)
	if err != nil {
		t.Fatal(err)
	}
	return created
}

func inbox(t *testing.T, env *apptest.Env, actor access.Actor) []notification.Notification {
	t.Helper()
	items, err := env.Notifications.List(context.Background(), actor, false, database.Page{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	return items
}

func TestEveryEventHasMessages(t *testing.T) {
	for _, event := range setting.NotifyEvents {
		for _, part := range []string{".title", ".body"} {
			if !i18n.Has("notification." + event + part) {
				t.Errorf("missing message notification.%s%s", event, part)
			}
		}
	}
}

func TestLearningEventsReachTheClassroom(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 2)
	alice, bob := room.Students[0], room.Students[1]
	outsider := school.Room(t, school.Teacher(t), 1).Students[0]
	env.Queue.Take()
	now := env.Clock.Now()

	later := now.Add(time.Hour)
	meeting, err := env.Materials.Create(ctx, teacher, room.ID, material.MeetingInput{Title: "Pecahan", Status: material.StatusPublished, PublishAt: &later})
	if err != nil {
		t.Fatal(err)
	}
	jobs := fanouts(t, env)
	if len(jobs) != 1 || jobs[0].At == nil || !jobs[0].At.Equal(later) {
		t.Fatalf("scheduled material must fan out at publish time: %+v", jobs)
	}
	if created := run(t, env, jobs[0].Args); created != 0 {
		t.Fatal("material must not be announced before it is visible")
	}
	env.Clock.Advance(time.Hour)
	if created := run(t, env, jobs[0].Args); created != 2 {
		t.Fatalf("expected two students notified, got %d", created)
	}
	if created := run(t, env, jobs[0].Args); created != 0 {
		t.Fatal("retries must not duplicate notifications")
	}
	items := inbox(t, env, alice)
	if len(items) != 1 || items[0].Title() != "Materi baru: Pecahan" || !strings.Contains(items[0].Body(), "Matematika") || items[0].EntityID != meeting.ID {
		t.Fatalf("unexpected inbox %+v", items)
	}
	if len(inbox(t, env, outsider)) != 0 || len(inbox(t, env, teacher)) != 0 {
		t.Fatal("only classroom students receive material notices")
	}

	now = env.Clock.Now()
	task, err := env.Assignments.Create(ctx, teacher, room.ID, assignment.Input{
		Title: "Latihan", DueAt: now.Add(30 * time.Hour), MaxScore: 100, SubmissionType: assignment.TypeText, Status: assignment.StatusPublished,
	})
	if err != nil {
		t.Fatal(err)
	}
	jobs = fanouts(t, env)
	if len(jobs) != 2 || jobs[1].At == nil || !jobs[1].At.Equal(task.DueAt.Add(-24*time.Hour)) {
		t.Fatalf("expected publish and H-1 reminder jobs: %+v", jobs)
	}
	if created := run(t, env, jobs[0].Args); created != 2 {
		t.Fatalf("assignment notice expected for two students, got %d", created)
	}
	alice.SessionID = uuid.New()
	submission, err := env.Assignments.Submit(ctx, alice, task.ID, assignment.SubmitInput{IdempotencyKey: "a1", Text: "jawaban"})
	if err != nil {
		t.Fatal(err)
	}
	if created := run(t, env, jobs[1].Args); created != 0 {
		t.Fatal("reminder must wait until one day before the deadline")
	}
	env.Clock.Advance(6 * time.Hour)
	if created := run(t, env, jobs[1].Args); created != 1 {
		t.Fatalf("only students without a submission get the reminder, got %d", created)
	}
	if items := inbox(t, env, bob); items[0].Type != setting.EventAssignmentDue {
		t.Fatalf("bob must see the reminder first: %+v", items[0])
	}

	env.Queue.Take()
	if _, err := env.Assignments.Grade(ctx, teacher, submission.ID, assignment.GradeInput{Score: 88}); err != nil {
		t.Fatal(err)
	}
	jobs = fanouts(t, env)
	if len(jobs) != 1 || run(t, env, jobs[0].Args) != 1 {
		t.Fatalf("grading must notify the student once: %+v", jobs)
	}
	if items := inbox(t, env, alice); items[0].Type != setting.EventGradeReleased || items[0].Title() != "Nilai keluar: Latihan" {
		t.Fatalf("unexpected grade notice %+v", items[0])
	}

	env.SetSetting(t, setting.GroupNotify, setting.KeyNotifyEvents, []string{setting.EventGradeReleased})
	session, err := env.Attendance.Open(ctx, teacher, meeting.ID, attendance.OpenInput{})
	if err != nil {
		t.Fatal(err)
	}
	jobs = fanouts(t, env)
	if len(jobs) != 1 || jobs[0].Args.(notification.FanoutArgs).EntityID != session.ID {
		t.Fatalf("attendance must enqueue a notice: %+v", jobs)
	}
	if created := run(t, env, jobs[0].Args); created != 0 {
		t.Fatal("events disabled by the admin must not notify")
	}
	env.SetSetting(t, setting.GroupNotify, setting.KeyNotifyEvents, setting.NotifyEvents)
	if created := run(t, env, jobs[0].Args); created != 2 {
		t.Fatalf("attendance notice expected for two students, got %d", created)
	}

	unread, err := env.Notifications.UnreadCount(ctx, alice)
	if err != nil || unread != 4 {
		t.Fatalf("alice should have four unread notices, got %d %v", unread, err)
	}
	first := inbox(t, env, alice)[0]
	if left, err := env.Notifications.MarkRead(ctx, alice, []uuid.UUID{first.ID}, false); err != nil || left != 3 {
		t.Fatalf("mark one read failed: %d %v", left, err)
	}
	if left, err := env.Notifications.MarkRead(ctx, bob, []uuid.UUID{first.ID}, false); err != nil || left != 4 {
		t.Fatalf("users cannot mark others' notices: %d %v", left, err)
	}
	if left, err := env.Notifications.MarkRead(ctx, alice, nil, true); err != nil || left != 0 {
		t.Fatalf("mark all read failed: %d %v", left, err)
	}
	if _, err := env.Notifications.MarkRead(ctx, alice, nil, false); err == nil {
		t.Fatal("an empty request must be rejected")
	}

	env.Clock.Advance(91 * 24 * time.Hour)
	if purged, err := env.Notifications.Purge(ctx); err != nil || purged != 8 {
		t.Fatalf("expected retention to purge eight notices, got %d %v", purged, err)
	}
}

func TestAnnouncementsPushAndPreferences(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher, colleague := school.Teacher(t), school.Teacher(t)
	room := school.Room(t, teacher, 1)
	student := room.Students[0]
	env.Queue.Take()

	if err := env.Notifications.EnsureKeys(ctx); err != nil {
		t.Fatal(err)
	}
	public := env.Settings.String(ctx, setting.KeyVAPIDPublicKey)
	if err := env.Notifications.EnsureKeys(ctx); err != nil || env.Settings.String(ctx, setting.KeyVAPIDPublicKey) != public || public == "" {
		t.Fatal("VAPID keys must be generated once")
	}

	keys, err := push.GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	bad := push.Subscription{Endpoint: "https://evil.example.com/push", P256dh: keys.Public, Auth: "AAAAAAAAAAAAAAAAAAAAAA"}
	_, err = env.Notifications.Subscribe(ctx, colleague, bad)
	if e, ok := fault.As(err); !ok || e.Fields["endpoint"] != "notification.endpoint_invalid" {
		t.Fatalf("unknown push services must be rejected, got %v", err)
	}
	good := push.Subscription{Endpoint: "https://fcm.googleapis.com/fcm/send/abc", P256dh: keys.Public, Auth: "AAAAAAAAAAAAAAAAAAAAAA"}
	sub, err := env.Notifications.Subscribe(ctx, colleague, good)
	if err != nil {
		t.Fatal(err)
	}

	news, err := env.Announcements.Create(ctx, env.Admin, announcement.Input{Title: "Rapat guru", Body: "Jumat pukul 13.00.", Audience: announcement.AudienceTeachers})
	if err != nil {
		t.Fatal(err)
	}
	jobs := fanouts(t, env)
	if len(jobs) != 1 || run(t, env, jobs[0].Args) != 2 {
		t.Fatalf("both teachers must be notified: %+v", jobs)
	}
	if len(inbox(t, env, student)) != 0 {
		t.Fatal("students must not receive teacher announcements")
	}
	var pushJobs []notification.PushArgs
	for _, job := range env.Queue.Take() {
		if args, ok := job.(notification.PushArgs); ok {
			pushJobs = append(pushJobs, args)
		}
	}
	if len(pushJobs) != 2 {
		t.Fatalf("each new notice must queue a push, got %d", len(pushJobs))
	}
	notice := inbox(t, env, colleague)[0]
	sent, err := env.Notifications.Push(ctx, notice.ID)
	if err != nil || sent != 1 {
		t.Fatalf("expected one push, got %d %v", sent, err)
	}
	var payload map[string]string
	if err := json.Unmarshal(env.Push.Sent[0].Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["title"] != "Pengumuman: Rapat guru" || payload["url"] != "/notifications/"+notice.ID.String() || notice.EntityID != news.ID {
		t.Fatalf("unexpected push payload %v", payload)
	}

	if _, err := env.Notifications.SetPreferences(ctx, colleague, []string{"gossip"}); err == nil {
		t.Fatal("unknown events must be rejected")
	}
	prefs, err := env.Notifications.SetPreferences(ctx, colleague, []string{setting.EventAnnouncement, setting.EventAnnouncement})
	if err != nil || len(prefs.Muted) != 1 || prefs.PublicKey != public || !prefs.PushEnabled {
		t.Fatalf("unexpected preferences %+v %v", prefs, err)
	}
	if sent, err := env.Notifications.Push(ctx, notice.ID); err != nil || sent != 0 {
		t.Fatalf("muted events must not be pushed, got %d %v", sent, err)
	}
	if _, err := env.Notifications.SetPreferences(ctx, colleague, nil); err != nil {
		t.Fatal(err)
	}
	env.Push.Err = push.ErrGone
	if sent, err := env.Notifications.Push(ctx, notice.ID); err != nil || sent != 0 {
		t.Fatalf("gone subscriptions must not count, got %d %v", sent, err)
	}
	if err := env.Notifications.Unsubscribe(ctx, colleague, sub.ID); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("gone subscriptions must be removed, got %v", err)
	}
}

func TestHubDeliversSignals(t *testing.T) {
	env := apptest.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 1)
	student := room.Students[0]
	go env.Hub.Listen(ctx)
	signals, stop := env.Hub.Subscribe(student.UserID)
	defer stop()
	time.Sleep(100 * time.Millisecond)
	env.Queue.Take()
	if _, err := env.Materials.Create(ctx, teacher, room.ID, material.MeetingInput{Title: "Bilangan", Status: material.StatusPublished}); err != nil {
		t.Fatal(err)
	}
	for _, job := range fanouts(t, env) {
		run(t, env, job.Args)
	}
	select {
	case signal := <-signals:
		if signal.Type != setting.EventMaterialPublished {
			t.Fatalf("unexpected signal %+v", signal)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("signal was not delivered")
	}
}

func TestWeeklyDigest(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 0)
	_, err := env.Users.Create(ctx, env.Admin, access.RoleStudent, user.ProfileInput{Gender: user.GenderMale,
		Identifier: "3000001", FullName: "Budi", Email: "budi@contoh.sch.id", ClassID: &room.ClassID,
	})
	if err != nil {
		t.Fatal(err)
	}
	env.Queue.Take()
	if _, err := env.Materials.Create(ctx, teacher, room.ID, material.MeetingInput{Title: "Aljabar", Status: material.StatusPublished}); err != nil {
		t.Fatal(err)
	}
	for _, job := range fanouts(t, env) {
		run(t, env, job.Args)
	}
	if sent, err := env.Notifications.Digest(ctx); err != nil || sent != 0 {
		t.Fatalf("digest is off by default, got %d %v", sent, err)
	}
	env.SetSetting(t, setting.GroupNotify, setting.KeyWeeklyDigest, true)
	if sent, err := env.Notifications.Digest(ctx); err != nil || sent != 0 {
		t.Fatalf("digest waits for its weekly slot, got %d %v", sent, err)
	}
	env.Clock.Advance(7*24*time.Hour - 2*time.Hour)
	env.Queue.Take()
	sent, err := env.Notifications.Digest(ctx)
	if err != nil || sent != 1 {
		t.Fatalf("expected one digest, got %d %v", sent, err)
	}
	mails := env.Queue.Take()
	mail, ok := mails[0].(mailer.SendArgs)
	if !ok || mail.To != "budi@contoh.sch.id" || !strings.Contains(mail.Text, "Materi baru: Aljabar") || !strings.Contains(mail.Text, "Budi") {
		t.Fatalf("unexpected digest mail %+v", mails)
	}
	if sent, err := env.Notifications.Digest(ctx); err != nil || sent != 0 {
		t.Fatalf("digest must be sent once per week, got %d %v", sent, err)
	}
}

func TestGetReturnsOnlyOwnNotification(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 2)
	alice, bob := room.Students[0], room.Students[1]
	env.Queue.Take()
	if _, err := env.Materials.Create(ctx, teacher, room.ID, material.MeetingInput{Title: "Pecahan", Status: material.StatusPublished}); err != nil {
		t.Fatal(err)
	}
	for _, job := range fanouts(t, env) {
		run(t, env, job.Args)
	}
	items := inbox(t, env, alice)
	if len(items) != 1 {
		t.Fatalf("expected one notification, got %d", len(items))
	}
	got, err := env.Notifications.Get(ctx, alice, items[0].ID)
	if err != nil || got.ID != items[0].ID {
		t.Fatalf("owner must read own notification: %v", err)
	}
	if _, err := env.Notifications.Get(ctx, bob, items[0].ID); !isNotFound(err) {
		t.Fatalf("other users must get not found, got %v", err)
	}
	if _, err := env.Notifications.Get(ctx, alice, uuid.New()); !isNotFound(err) {
		t.Fatalf("unknown id must be not found, got %v", err)
	}
}

func isNotFound(err error) bool {
	e, ok := fault.As(err)
	return ok && e.Kind == fault.NotFound
}
