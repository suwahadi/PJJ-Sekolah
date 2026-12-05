package quiz

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

const (
	StatusDraft     = "draft"
	StatusPublished = "published"

	SelectionManual  = "manual"
	SelectionPackage = "package"

	AttemptInProgress = "in_progress"
	AttemptLocked     = "locked"
	AttemptSubmitted  = "submitted"
	AttemptVoid       = "void"

	ReasonStudent = "student"
	ReasonTimeout = "timeout"

	EventVisibilityHidden = "visibility_hidden"
	EventBlur             = "blur"
	EventPageHide         = "pagehide"
	EventFullscreenExit   = "fullscreen_exit"
	EventCopy             = "copy"
	EventPaste            = "paste"
	EventContextMenu      = "context_menu"
	EventDevtools         = "devtools"
	EventMultipleTabs     = "multiple_tabs"
	EventSessionConflict  = "session_conflict"
	EventUnlocked         = "unlocked"
	EventExtended         = "extended"
	EventReset            = "reset"
	EventAnswerSaved      = "answer_saved"
	TimelineStarted       = "started"
	TimelineSubmitted     = "submitted"

	typeMCQ   = "mcq"
	typeEssay = "essay"

	codeStatus        = "quiz.status_invalid"
	codeSelection     = "quiz.selection_mode_invalid"
	codeWindow        = "quiz.window_invalid"
	codeQuestions     = "quiz.questions_required"
	codeQuestionValue = "quiz.question_invalid"
	codeRule          = "quiz.package_rule_invalid"
	codeEventType     = "quiz.event_type_invalid"
	codeOption        = "quiz.option_invalid"
	codeReason        = "quiz.reason_required"

	auditEntity   = "quiz_attempt"
	auditUnlock   = "quiz.attempt_unlocked"
	auditExtend   = "quiz.attempt_extended"
	auditReset    = "quiz.attempt_reset"
	auditGrade    = "quiz.answer_graded"
	auditAnswerID = "attempt_answer"
)

var (
	errHasAttempts      = fault.New(fault.Conflict, "quiz.has_attempts")
	errPoolInsufficient = fault.New(fault.Conflict, "quiz.pool_insufficient")
	errNotOpen          = fault.New(fault.Conflict, "quiz.not_open")
	errNoAttemptsLeft   = fault.New(fault.Conflict, "quiz.no_attempts_left")
	errNoQuestions      = fault.New(fault.Conflict, "quiz.no_questions")
	errAttemptLocked    = fault.New(fault.Locked, "quiz.attempt_locked")
	errAttemptClosed    = fault.New(fault.Conflict, "quiz.attempt_closed")
	errTimeUp           = fault.New(fault.Conflict, "quiz.time_up")
	errOtherDevice      = fault.New(fault.Forbidden, "quiz.attempt_other_device")
	errTooManyRequests  = fault.New(fault.TooMany, "quiz.too_many_requests")
	errNotEssay         = fault.New(fault.Conflict, "quiz.answer_not_essay")
	errNotSubmitted     = fault.New(fault.Conflict, "quiz.attempt_not_submitted")
)

type AntiCheat struct {
	ViolationLimit    int  `json:"violation_limit"`
	RequireFullscreen bool `json:"require_fullscreen"`
	Watermark         bool `json:"watermark"`
	BlockCopy         bool `json:"block_copy"`
	CountDevtools     bool `json:"count_devtools"`
}

type AntiCheatInput struct {
	ViolationLimit    *int
	RequireFullscreen *bool
	Watermark         *bool
	BlockCopy         *bool
	CountDevtools     *bool
}

type PackageRule struct {
	Difficulty string   `json:"difficulty"`
	Tags       []string `json:"tags"`
	Count      int      `json:"count"`
}

type Quiz struct {
	ID               uuid.UUID
	ClassroomID      uuid.UUID
	Title            string
	Instructions     string
	OpensAt          time.Time
	ClosesAt         time.Time
	DurationMinutes  int
	MaxAttempts      int
	ShuffleQuestions bool
	ShuffleOptions   bool
	ShowScore        bool
	ShowReview       bool
	SelectionMode    string
	PackageRules     []PackageRule
	AntiCheat        AntiCheat
	Status           string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	QuestionIDs      []uuid.UUID
	AttemptCount     int
	MyAttemptCount   int
	MyBestScore      *float64
	OpenAttemptID    *uuid.UUID
}

func (q Quiz) OpenAt(now time.Time) bool {
	return q.Status == StatusPublished && !now.Before(q.OpensAt) && now.Before(q.ClosesAt)
}

func (q Quiz) ClosedAt(now time.Time) bool {
	return !now.Before(q.ClosesAt)
}

type Input struct {
	Title            string
	Instructions     string
	OpensAt          time.Time
	ClosesAt         time.Time
	DurationMinutes  int
	MaxAttempts      int
	ShuffleQuestions bool
	ShuffleOptions   bool
	ShowScore        bool
	ShowReview       bool
	SelectionMode    string
	QuestionIDs      []uuid.UUID
	PackageRules     []PackageRule
	AntiCheat        AntiCheatInput
	Status           string
}

type SnapshotOption struct {
	ID          uuid.UUID  `json:"id"`
	Body        string     `json:"body"`
	MediaFileID *uuid.UUID `json:"media_file_id,omitempty"`
	Correct     bool       `json:"correct"`
}

type Snapshot struct {
	Type        string           `json:"type"`
	Body        string           `json:"body"`
	MediaFileID *uuid.UUID       `json:"media_file_id,omitempty"`
	Explanation string           `json:"explanation"`
	Options     []SnapshotOption `json:"options"`
}

func (s Snapshot) correctOption() *uuid.UUID {
	for _, option := range s.Options {
		if option.Correct {
			id := option.ID
			return &id
		}
	}
	return nil
}

type Attempt struct {
	ID             uuid.UUID
	QuizID         uuid.UUID
	StudentID      uuid.UUID
	AttemptNo      int
	SessionID      uuid.UUID
	Status         string
	StartedAt      time.Time
	DeadlineAt     time.Time
	LockedAt       *time.Time
	SubmittedAt    *time.Time
	SubmitReason   *string
	ViolationCount int
	Strikes        int
	LastViolation  *time.Time
	Score          *float64
	NeedsReview    bool
	StudentName    string
	ItemCount      int
	AnsweredCount  int
}

func (a Attempt) Open() bool {
	return a.Status == AttemptInProgress || a.Status == AttemptLocked
}

type Item struct {
	ID         uuid.UUID
	AttemptID  uuid.UUID
	Position   int
	QuestionID uuid.UUID
	Snapshot   Snapshot
	OptionMap  map[string]uuid.UUID
	MaxPoints  int
}

func (i Item) opaqueFor(optionID uuid.UUID) string {
	for opaque, id := range i.OptionMap {
		if id == optionID {
			return opaque
		}
	}
	return ""
}

type Answer struct {
	ID         uuid.UUID
	AttemptID  uuid.UUID
	ItemID     uuid.UUID
	QuestionID uuid.UUID
	OptionID   *uuid.UUID
	EssayText  *string
	Revision   int
	AnsweredAt time.Time
	Score      *float64
	GradedAt   *time.Time
}

type AnswerInput struct {
	OptionID       *string
	EssayText      *string
	Revision       int
	IdempotencyKey string
}

type EventInput struct {
	Type string
	Meta json.RawMessage
}

type EventResult struct {
	Counted bool
	Attempt Attempt
	Limit   int
}

type Event struct {
	ID         uuid.UUID
	Type       string
	Counted    bool
	ServerTime time.Time
	Meta       json.RawMessage
}

type Identity struct {
	Name       string
	Identifier string
}

type View struct {
	Quiz       Quiz
	Attempt    Attempt
	Items      []Item
	Answers    map[uuid.UUID]Answer
	ShowScore  bool
	ShowReview bool
	ShowKeys   bool
	Identity   Identity
}

type Essay struct {
	Answer      Answer
	StudentID   uuid.UUID
	StudentName string
	Question    string
	MaxPoints   int
}

type OptionStat struct {
	OptionID uuid.UUID
	Body     string
	Correct  bool
	Count    int
}

type QuestionStat struct {
	QuestionID     uuid.UUID
	Type           string
	Body           string
	Responses      int
	CorrectPercent *float64
	AveragePoints  float64
	MaxPoints      int
	Discrimination *float64
	Options        []OptionStat
}

func quizFromRow(row query.Quiz) (Quiz, error) {
	out := Quiz{
		ID: row.ID, ClassroomID: row.ClassroomID, Title: row.Title, Instructions: row.Instructions, OpensAt: row.OpensAt,
		ClosesAt: row.ClosesAt, DurationMinutes: int(row.DurationMinutes), MaxAttempts: int(row.MaxAttempts),
		ShuffleQuestions: row.ShuffleQuestions, ShuffleOptions: row.ShuffleOptions, ShowScore: row.ShowScore,
		ShowReview: row.ShowReview, SelectionMode: row.SelectionMode, Status: row.Status, CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
	if err := json.Unmarshal(row.PackageRules, &out.PackageRules); err != nil {
		return Quiz{}, err
	}
	if err := json.Unmarshal(row.AntiCheat, &out.AntiCheat); err != nil {
		return Quiz{}, err
	}
	return out, nil
}

func attemptFromRow(row query.QuizAttempt) Attempt {
	return Attempt{
		ID: row.ID, QuizID: row.QuizID, StudentID: row.StudentID, AttemptNo: int(row.AttemptNo), SessionID: row.SessionID,
		Status: row.Status, StartedAt: row.StartedAt, DeadlineAt: row.DeadlineAt, LockedAt: row.LockedAt,
		SubmittedAt: row.SubmittedAt, SubmitReason: row.SubmitReason, ViolationCount: int(row.ViolationCount),
		Strikes: int(row.Strikes), LastViolation: row.LastViolationAt, Score: database.FloatFromNumeric(row.Score),
		NeedsReview: row.NeedsReview,
	}
}

func itemFromRow(row query.ListAttemptItemsRow) (Item, error) {
	out := Item{ID: row.ID, AttemptID: row.AttemptID, Position: int(row.Position), QuestionID: row.QuestionID, MaxPoints: int(row.MaxPoints)}
	if err := json.Unmarshal(row.Snapshot, &out.Snapshot); err != nil {
		return Item{}, err
	}
	if err := json.Unmarshal(row.OptionMap, &out.OptionMap); err != nil {
		return Item{}, err
	}
	return out, nil
}

func answerFromRow(row query.AttemptAnswer) Answer {
	return Answer{
		ID: row.ID, AttemptID: row.AttemptID, ItemID: row.ItemID, QuestionID: row.QuestionID, OptionID: row.OptionID,
		EssayText: row.EssayText, Revision: int(row.Revision), AnsweredAt: row.AnsweredAt,
		Score: database.FloatFromNumeric(row.Score), GradedAt: row.GradedAt,
	}
}

type TimelineEntry struct {
	At      time.Time
	Type    string
	Counted bool
	Meta    json.RawMessage
}
