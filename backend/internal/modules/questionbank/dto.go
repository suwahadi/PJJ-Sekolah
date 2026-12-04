package questionbank

import (
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/i18n"
)

type optionRequest struct {
	Body        string     `json:"body"`
	MediaFileID *uuid.UUID `json:"media_file_id"`
	IsCorrect   bool       `json:"is_correct"`
}

type questionRequest struct {
	Type        string          `json:"type"`
	Difficulty  string          `json:"difficulty"`
	Body        string          `json:"body"`
	MediaFileID *uuid.UUID      `json:"media_file_id"`
	Explanation string          `json:"explanation"`
	Weight      int             `json:"weight"`
	Tags        []string        `json:"tags"`
	Options     []optionRequest `json:"options"`
}

type importRequest struct {
	Text   string `json:"text"`
	Commit bool   `json:"commit"`
}

type optionResponse struct {
	ID          *uuid.UUID `json:"id,omitempty"`
	Body        string     `json:"body"`
	MediaFileID *uuid.UUID `json:"media_file_id"`
	IsCorrect   bool       `json:"is_correct"`
}

type questionResponse struct {
	ID          *uuid.UUID       `json:"id,omitempty"`
	SubjectID   *uuid.UUID       `json:"subject_id,omitempty"`
	OwnerID     *uuid.UUID       `json:"owner_id,omitempty"`
	Type        string           `json:"type"`
	Difficulty  string           `json:"difficulty"`
	Body        string           `json:"body"`
	MediaFileID *uuid.UUID       `json:"media_file_id"`
	Explanation string           `json:"explanation"`
	Weight      int              `json:"weight"`
	Tags        []string         `json:"tags"`
	Options     []optionResponse `json:"options"`
	CreatedAt   *time.Time       `json:"created_at,omitempty"`
	UpdatedAt   *time.Time       `json:"updated_at,omitempty"`
}

type issueResponse struct {
	Number  int    `json:"number"`
	Line    int    `json:"line"`
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type importResponse struct {
	Questions []questionResponse `json:"questions"`
	Issues    []issueResponse    `json:"issues"`
	Saved     int                `json:"saved"`
}

func (r questionRequest) input() Input {
	options := make([]OptionInput, len(r.Options))
	for i, option := range r.Options {
		options[i] = OptionInput(option)
	}
	return Input{
		Type: r.Type, Difficulty: r.Difficulty, Body: r.Body, MediaFileID: r.MediaFileID, Explanation: r.Explanation,
		Weight: r.Weight, Tags: r.Tags, Options: options,
	}
}

func tagsOrEmpty(tags []string) []string {
	if tags == nil {
		return []string{}
	}
	return tags
}

func toQuestion(q Question) questionResponse {
	options := make([]optionResponse, len(q.Options))
	for i, option := range q.Options {
		id := option.ID
		options[i] = optionResponse{ID: &id, Body: option.Body, MediaFileID: option.MediaFileID, IsCorrect: option.IsCorrect}
	}
	id, subjectID, ownerID, created, updated := q.ID, q.SubjectID, q.OwnerID, q.CreatedAt, q.UpdatedAt
	return questionResponse{
		ID: &id, SubjectID: &subjectID, OwnerID: &ownerID, Type: q.Type, Difficulty: q.Difficulty, Body: q.Body,
		MediaFileID: q.MediaFileID, Explanation: q.Explanation, Weight: q.Weight, Tags: tagsOrEmpty(q.Tags), Options: options,
		CreatedAt: &created, UpdatedAt: &updated,
	}
}

func toDraft(in Input) questionResponse {
	options := make([]optionResponse, len(in.Options))
	for i, option := range in.Options {
		options[i] = optionResponse{Body: option.Body, MediaFileID: option.MediaFileID, IsCorrect: option.IsCorrect}
	}
	return questionResponse{
		Type: in.Type, Difficulty: in.Difficulty, Body: in.Body, Explanation: in.Explanation, Weight: in.Weight,
		Tags: tagsOrEmpty(in.Tags), Options: options,
	}
}

func toImport(result ImportResult) importResponse {
	out := importResponse{Questions: make([]questionResponse, len(result.Questions)), Issues: make([]issueResponse, len(result.Issues)), Saved: result.Saved}
	for i, in := range result.Questions {
		out.Questions[i] = toDraft(in)
	}
	for i, issue := range result.Issues {
		out.Issues[i] = issueResponse{Number: issue.Number, Line: issue.Line, Field: issue.Field, Code: issue.Code, Message: i18n.T(issue.Code, issue.Params)}
	}
	return out
}
