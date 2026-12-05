package quiz

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type antiCheatRequest struct {
	ViolationLimit    *int  `json:"violation_limit"`
	RequireFullscreen *bool `json:"require_fullscreen"`
	Watermark         *bool `json:"watermark"`
	BlockCopy         *bool `json:"block_copy"`
	CountDevtools     *bool `json:"count_devtools"`
}

type quizRequest struct {
	Title            string           `json:"title"`
	Instructions     string           `json:"instructions"`
	OpensAt          time.Time        `json:"opens_at"`
	ClosesAt         time.Time        `json:"closes_at"`
	DurationMinutes  int              `json:"duration_minutes"`
	MaxAttempts      int              `json:"max_attempts"`
	ShuffleQuestions bool             `json:"shuffle_questions"`
	ShuffleOptions   bool             `json:"shuffle_options"`
	ShowScore        bool             `json:"show_score"`
	ShowReview       bool             `json:"show_review"`
	SelectionMode    string           `json:"selection_mode"`
	QuestionIDs      []uuid.UUID      `json:"question_ids"`
	PackageRules     []PackageRule    `json:"package_rules"`
	AntiCheat        antiCheatRequest `json:"anti_cheat"`
	Status           string           `json:"status"`
}

type answerRequest struct {
	OptionID  *string `json:"option_id"`
	EssayText *string `json:"essay_text"`
	Revision  int     `json:"revision"`
}

type eventRequest struct {
	Type string          `json:"type"`
	Meta json.RawMessage `json:"meta"`
}

type reasonRequest struct {
	Reason  string `json:"reason"`
	Minutes int    `json:"minutes"`
}

type scoreRequest struct {
	Score float64 `json:"score"`
}

type quizResponse struct {
	ID               uuid.UUID     `json:"id"`
	ClassroomID      uuid.UUID     `json:"classroom_id"`
	Title            string        `json:"title"`
	Instructions     string        `json:"instructions"`
	OpensAt          time.Time     `json:"opens_at"`
	ClosesAt         time.Time     `json:"closes_at"`
	DurationMinutes  int           `json:"duration_minutes"`
	MaxAttempts      int           `json:"max_attempts"`
	ShuffleQuestions bool          `json:"shuffle_questions"`
	ShuffleOptions   bool          `json:"shuffle_options"`
	ShowScore        bool          `json:"show_score"`
	ShowReview       bool          `json:"show_review"`
	AntiCheat        AntiCheat     `json:"anti_cheat"`
	Status           string        `json:"status"`
	IsOpen           bool          `json:"is_open"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
	SelectionMode    *string       `json:"selection_mode,omitempty"`
	QuestionIDs      []uuid.UUID   `json:"question_ids,omitempty"`
	PackageRules     []PackageRule `json:"package_rules,omitempty"`
	AttemptCount     *int          `json:"attempt_count,omitempty"`
	MyAttemptCount   *int          `json:"my_attempt_count,omitempty"`
	MyBestScore      *float64      `json:"my_best_score,omitempty"`
	OpenAttemptID    *uuid.UUID    `json:"open_attempt_id,omitempty"`
}

type attemptResponse struct {
	ID             uuid.UUID  `json:"id"`
	QuizID         uuid.UUID  `json:"quiz_id"`
	StudentID      uuid.UUID  `json:"student_id"`
	StudentName    string     `json:"student_name,omitempty"`
	AttemptNo      int        `json:"attempt_no"`
	Status         string     `json:"status"`
	StartedAt      time.Time  `json:"started_at"`
	DeadlineAt     time.Time  `json:"deadline_at"`
	LockedAt       *time.Time `json:"locked_at"`
	SubmittedAt    *time.Time `json:"submitted_at"`
	SubmitReason   *string    `json:"submit_reason"`
	ViolationCount int        `json:"violation_count"`
	Strikes        int        `json:"strikes"`
	Score          *float64   `json:"score"`
	NeedsReview    bool       `json:"needs_review"`
	ItemCount      *int       `json:"item_count,omitempty"`
	AnsweredCount  *int       `json:"answered_count,omitempty"`
}

type optionView struct {
	ID          string     `json:"id"`
	Body        string     `json:"body"`
	MediaFileID *uuid.UUID `json:"media_file_id"`
}

type answerView struct {
	ID         uuid.UUID `json:"id"`
	OptionID   *string   `json:"option_id"`
	EssayText  *string   `json:"essay_text"`
	Revision   int       `json:"revision"`
	AnsweredAt time.Time `json:"answered_at"`
	Score      *float64  `json:"score,omitempty"`
}

type reviewView struct {
	CorrectOptionID *string `json:"correct_option_id"`
	Explanation     string  `json:"explanation"`
}

type itemView struct {
	ID          uuid.UUID    `json:"id"`
	Position    int          `json:"position"`
	Type        string       `json:"type"`
	Body        string       `json:"body"`
	MediaFileID *uuid.UUID   `json:"media_file_id"`
	MaxPoints   int          `json:"max_points"`
	Options     []optionView `json:"options"`
	Answer      *answerView  `json:"answer"`
	Review      *reviewView  `json:"review,omitempty"`
}

type watermarkView struct {
	Name       string `json:"name"`
	Identifier string `json:"identifier"`
}

type attemptViewResponse struct {
	Attempt   attemptResponse `json:"attempt"`
	QuizTitle string          `json:"quiz_title"`
	AntiCheat AntiCheat       `json:"anti_cheat"`
	ServerNow time.Time       `json:"server_now"`
	Watermark *watermarkView  `json:"watermark"`
	Items     []itemView      `json:"items"`
}

type eventResultResponse struct {
	Counted        bool   `json:"counted"`
	Status         string `json:"status"`
	Strikes        int    `json:"strikes"`
	ViolationLimit int    `json:"violation_limit"`
	ViolationCount int    `json:"violation_count"`
}

type eventResponse struct {
	ID         uuid.UUID       `json:"id"`
	Type       string          `json:"type"`
	Counted    bool            `json:"counted"`
	ServerTime time.Time       `json:"server_time"`
	Meta       json.RawMessage `json:"meta"`
}

type essayResponse struct {
	AnswerID    uuid.UUID `json:"answer_id"`
	AttemptID   uuid.UUID `json:"attempt_id"`
	StudentID   uuid.UUID `json:"student_id"`
	StudentName string    `json:"student_name"`
	Question    string    `json:"question"`
	EssayText   string    `json:"essay_text"`
	MaxPoints   int       `json:"max_points"`
	AnsweredAt  time.Time `json:"answered_at"`
}

type optionStatResponse struct {
	OptionID uuid.UUID `json:"option_id"`
	Body     string    `json:"body"`
	Correct  bool      `json:"correct"`
	Count    int       `json:"count"`
}

type questionStatResponse struct {
	QuestionID     uuid.UUID            `json:"question_id"`
	Type           string               `json:"type"`
	Body           string               `json:"body"`
	Responses      int                  `json:"responses"`
	CorrectPercent *float64             `json:"correct_percent"`
	AveragePoints  float64              `json:"average_points"`
	MaxPoints      int                  `json:"max_points"`
	Discrimination *float64             `json:"discrimination"`
	Options        []optionStatResponse `json:"options"`
}

func (r quizRequest) input() Input {
	return Input{
		Title: r.Title, Instructions: r.Instructions, OpensAt: r.OpensAt, ClosesAt: r.ClosesAt,
		DurationMinutes: r.DurationMinutes, MaxAttempts: r.MaxAttempts, ShuffleQuestions: r.ShuffleQuestions,
		ShuffleOptions: r.ShuffleOptions, ShowScore: r.ShowScore, ShowReview: r.ShowReview, SelectionMode: r.SelectionMode,
		QuestionIDs: r.QuestionIDs, PackageRules: r.PackageRules, AntiCheat: AntiCheatInput(r.AntiCheat), Status: r.Status,
	}
}

func toQuiz(q Quiz, now time.Time, manager bool) quizResponse {
	out := quizResponse{
		ID: q.ID, ClassroomID: q.ClassroomID, Title: q.Title, Instructions: q.Instructions, OpensAt: q.OpensAt,
		ClosesAt: q.ClosesAt, DurationMinutes: q.DurationMinutes, MaxAttempts: q.MaxAttempts,
		ShuffleQuestions: q.ShuffleQuestions, ShuffleOptions: q.ShuffleOptions, ShowScore: q.ShowScore,
		ShowReview: q.ShowReview, AntiCheat: q.AntiCheat, Status: q.Status, IsOpen: q.OpenAt(now), CreatedAt: q.CreatedAt,
		UpdatedAt: q.UpdatedAt,
	}
	if manager {
		mode, count := q.SelectionMode, q.AttemptCount
		out.SelectionMode, out.QuestionIDs, out.PackageRules, out.AttemptCount = &mode, q.QuestionIDs, q.PackageRules, &count
		return out
	}
	mine := q.MyAttemptCount
	out.MyAttemptCount, out.MyBestScore, out.OpenAttemptID = &mine, q.MyBestScore, q.OpenAttemptID
	return out
}

func toAttempt(a Attempt, showScore bool) attemptResponse {
	out := attemptResponse{
		ID: a.ID, QuizID: a.QuizID, StudentID: a.StudentID, StudentName: a.StudentName, AttemptNo: a.AttemptNo,
		Status: a.Status, StartedAt: a.StartedAt, DeadlineAt: a.DeadlineAt, LockedAt: a.LockedAt, SubmittedAt: a.SubmittedAt,
		SubmitReason: a.SubmitReason, ViolationCount: a.ViolationCount, Strikes: a.Strikes, NeedsReview: a.NeedsReview,
	}
	if showScore {
		out.Score = a.Score
	}
	if a.StudentName != "" {
		items, answered := a.ItemCount, a.AnsweredCount
		out.ItemCount, out.AnsweredCount = &items, &answered
	}
	return out
}

func toItem(item Item, answer *Answer, v View) itemView {
	out := itemView{
		ID: item.ID, Position: item.Position, Type: item.Snapshot.Type, Body: item.Snapshot.Body,
		MediaFileID: item.Snapshot.MediaFileID, MaxPoints: item.MaxPoints, Options: make([]optionView, len(item.Snapshot.Options)),
	}
	for i, option := range item.Snapshot.Options {
		out.Options[i] = optionView{ID: item.opaqueFor(option.ID), Body: option.Body, MediaFileID: option.MediaFileID}
	}
	if answer != nil {
		view := answerView{ID: answer.ID, EssayText: answer.EssayText, Revision: answer.Revision, AnsweredAt: answer.AnsweredAt}
		if answer.OptionID != nil {
			opaque := item.opaqueFor(*answer.OptionID)
			view.OptionID = &opaque
		}
		if v.ShowScore {
			view.Score = answer.Score
		}
		out.Answer = &view
	}
	if v.ShowKeys {
		review := reviewView{Explanation: item.Snapshot.Explanation}
		if correct := item.Snapshot.correctOption(); correct != nil {
			opaque := item.opaqueFor(*correct)
			review.CorrectOptionID = &opaque
		}
		out.Review = &review
	}
	return out
}

func toView(v View, now time.Time) attemptViewResponse {
	out := attemptViewResponse{
		Attempt: toAttempt(v.Attempt, v.ShowScore), QuizTitle: v.Quiz.Title, AntiCheat: v.Quiz.AntiCheat, ServerNow: now,
		Items: make([]itemView, len(v.Items)),
	}
	if v.Quiz.AntiCheat.Watermark {
		out.Watermark = &watermarkView{Name: v.Identity.Name, Identifier: v.Identity.Identifier}
	}
	for i, item := range v.Items {
		var answer *Answer
		if found, ok := v.Answers[item.ID]; ok {
			answer = &found
		}
		out.Items[i] = toItem(item, answer, v)
	}
	return out
}

func toAnswer(a Answer, item Item) answerView {
	return *toItem(item, &a, View{}).Answer
}

func toAttempts(items []Attempt) []attemptResponse {
	out := make([]attemptResponse, len(items))
	for i, item := range items {
		out[i] = toAttempt(item, true)
	}
	return out
}

func toEvents(items []Event) []eventResponse {
	out := make([]eventResponse, len(items))
	for i, item := range items {
		out[i] = eventResponse(item)
	}
	return out
}

func toEssays(items []Essay) []essayResponse {
	out := make([]essayResponse, len(items))
	for i, item := range items {
		text := ""
		if item.Answer.EssayText != nil {
			text = *item.Answer.EssayText
		}
		out[i] = essayResponse{
			AnswerID: item.Answer.ID, AttemptID: item.Answer.AttemptID, StudentID: item.StudentID, StudentName: item.StudentName,
			Question: item.Question, EssayText: text, MaxPoints: item.MaxPoints, AnsweredAt: item.Answer.AnsweredAt,
		}
	}
	return out
}

func toStats(items []QuestionStat) []questionStatResponse {
	out := make([]questionStatResponse, len(items))
	for i, item := range items {
		options := make([]optionStatResponse, len(item.Options))
		for j, option := range item.Options {
			options[j] = optionStatResponse(option)
		}
		out[i] = questionStatResponse{
			QuestionID: item.QuestionID, Type: item.Type, Body: item.Body, Responses: item.Responses,
			CorrectPercent: item.CorrectPercent, AveragePoints: item.AveragePoints, MaxPoints: item.MaxPoints,
			Discrimination: item.Discrimination, Options: options,
		}
	}
	return out
}

type timelineEntryResponse struct {
	At      time.Time       `json:"at"`
	Type    string          `json:"type"`
	Counted bool            `json:"counted"`
	Meta    json.RawMessage `json:"meta"`
}

type timelineResponse struct {
	AttemptID      uuid.UUID               `json:"attempt_id"`
	StudentID      uuid.UUID               `json:"student_id"`
	AttemptNo      int                     `json:"attempt_no"`
	Status         string                  `json:"status"`
	ViolationCount int                     `json:"violation_count"`
	Score          *float64                `json:"score"`
	Entries        []timelineEntryResponse `json:"entries"`
}

func toTimeline(attempt Attempt, entries []TimelineEntry) timelineResponse {
	out := timelineResponse{
		AttemptID: attempt.ID, StudentID: attempt.StudentID, AttemptNo: attempt.AttemptNo, Status: attempt.Status,
		ViolationCount: attempt.ViolationCount, Score: attempt.Score, Entries: make([]timelineEntryResponse, len(entries)),
	}
	for i, entry := range entries {
		meta := entry.Meta
		if len(meta) == 0 {
			meta = json.RawMessage(`{}`)
		}
		out.Entries[i] = timelineEntryResponse{At: entry.At, Type: entry.Type, Counted: entry.Counted, Meta: meta}
	}
	return out
}
