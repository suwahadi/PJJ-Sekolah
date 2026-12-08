package app_test

import (
	"bufio"
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/questionbank"
	"pjj/internal/modules/quiz"
	"pjj/internal/modules/user"
	"pjj/internal/platform/access"
)

func TestQuizOverHTTPHidesKeys(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 0)
	created, err := env.Users.Create(ctx, env.Admin, access.RoleStudent, user.ProfileInput{Gender: user.GenderMale, Identifier: "2026001", FullName: "Ani", ClassID: &room.ClassID})
	if err != nil {
		t.Fatal(err)
	}
	question, err := env.Questions.Create(ctx, teacher, school.SubjectID, questionbank.Input{
		Type: questionbank.TypeMCQ, Difficulty: questionbank.DifficultyEasy, Body: "1 + 1 = ?", Weight: 1, Explanation: "rahasia-pembahasan",
		Options: []questionbank.OptionInput{{Body: "2", IsCorrect: true}, {Body: "3"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	now := env.Clock.Now()
	q, err := env.Quizzes.Create(ctx, teacher, room.ID, quiz.Input{
		Title: "Kuis", OpensAt: now.Add(-time.Minute), ClosesAt: now.Add(time.Hour), DurationMinutes: 20, MaxAttempts: 1,
		SelectionMode: quiz.SelectionManual, QuestionIDs: []uuid.UUID{question.ID}, Status: quiz.StatusPublished, ShowReview: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	server := env.Server(t)
	student := newClient(t, server.URL)
	student.signIn("2026001", created.InitialPassword, "siswa-rahasia-2026")
	started := student.do(http.MethodPost, "/quizzes/"+q.ID.String()+"/attempts", "", nil)
	if started.status != http.StatusCreated {
		t.Fatalf("start failed: %d %s", started.status, started.body)
	}
	body := string(started.body)
	for _, secret := range []string{"is_correct", "correct_option_id", "rahasia-pembahasan", question.Options[0].ID.String(), question.ID.String()} {
		if strings.Contains(body, secret) {
			t.Fatalf("student payload leaks %q: %s", secret, body)
		}
	}
	if !strings.Contains(body, `"server_now"`) || !strings.Contains(body, `"watermark":{"name":"Ani"`) {
		t.Fatalf("view must carry server time and watermark: %s", body)
	}
	if started.header.Get("X-Server-Time") == "" {
		t.Fatal("responses must carry X-Server-Time")
	}

	admin := newClient(t, server.URL)
	admin.signIn("admin", env.AdminPassword, "operator-sekolah-2026")
	streamCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(streamCtx, http.MethodGet, admin.base+"/quizzes/"+q.ID.String()+"/monitor", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("User-Agent", admin.ua)
	resp, err := admin.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("monitor must stream events, got %d %s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		if strings.HasPrefix(scanner.Text(), "data: [") {
			if !strings.Contains(scanner.Text(), `"student_name":"Ani"`) {
				t.Fatalf("monitor must list the running attempt: %s", scanner.Text())
			}
			return
		}
	}
	t.Fatalf("no attempts event received: %v", scanner.Err())
}
