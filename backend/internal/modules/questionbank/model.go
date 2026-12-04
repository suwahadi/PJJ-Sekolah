package questionbank

import (
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/database/query"
)

const (
	TypeMCQ   = "mcq"
	TypeEssay = "essay"

	DifficultyEasy   = "easy"
	DifficultyMedium = "medium"
	DifficultyHard   = "hard"

	codeType          = "questionbank.type_invalid"
	codeDifficulty    = "questionbank.difficulty_invalid"
	codeOptionCount   = "questionbank.option_count"
	codeCorrectOption = "questionbank.correct_option_count"
	codeOptionBody    = "questionbank.option_body_required"
	codeEssayOptions  = "questionbank.essay_has_options"
	codeTag           = "questionbank.tag_invalid"
)

type Option struct {
	ID          uuid.UUID
	Position    int
	Body        string
	MediaFileID *uuid.UUID
	IsCorrect   bool
}

type Question struct {
	ID          uuid.UUID
	SubjectID   uuid.UUID
	OwnerID     uuid.UUID
	Type        string
	Difficulty  string
	Body        string
	MediaFileID *uuid.UUID
	Explanation string
	Weight      int
	Tags        []string
	Options     []Option
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type OptionInput struct {
	Body        string
	MediaFileID *uuid.UUID
	IsCorrect   bool
}

type Input struct {
	Type        string
	Difficulty  string
	Body        string
	MediaFileID *uuid.UUID
	Explanation string
	Weight      int
	Tags        []string
	Options     []OptionInput
}

type Filter struct {
	Difficulty *string
	Type       *string
	Tag        *string
	Search     *string
}

type ImportIssue struct {
	Number int
	Line   int
	Field  string
	Code   string
	Params map[string]any
}

type ImportResult struct {
	Questions []Input
	Issues    []ImportIssue
	Saved     int
}

func ValidDifficulty(value string) bool {
	return value == DifficultyEasy || value == DifficultyMedium || value == DifficultyHard
}

func questionFromRow(row query.Question) Question {
	return Question{
		ID: row.ID, SubjectID: row.SubjectID, OwnerID: row.OwnerID, Type: row.Type, Difficulty: row.Difficulty,
		Body: row.Body, MediaFileID: row.MediaFileID, Explanation: row.Explanation, Weight: int(row.Weight), Tags: row.Tags,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func optionFromRow(row query.QuestionOption) Option {
	return Option{ID: row.ID, Position: int(row.Position), Body: row.Body, MediaFileID: row.MediaFileID, IsCorrect: row.IsCorrect}
}

func (q Question) FileIDs() []uuid.UUID {
	var ids []uuid.UUID
	if q.MediaFileID != nil {
		ids = append(ids, *q.MediaFileID)
	}
	for _, option := range q.Options {
		if option.MediaFileID != nil {
			ids = append(ids, *option.MediaFileID)
		}
	}
	return ids
}

func (in Input) fileIDs() []uuid.UUID {
	var ids []uuid.UUID
	if in.MediaFileID != nil {
		ids = append(ids, *in.MediaFileID)
	}
	for _, option := range in.Options {
		if option.MediaFileID != nil {
			ids = append(ids, *option.MediaFileID)
		}
	}
	return ids
}
