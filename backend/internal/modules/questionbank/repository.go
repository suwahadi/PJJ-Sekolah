package questionbank

import (
	"context"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

type Repository struct {
	db *database.DB
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) withOptions(ctx context.Context, rows []query.Question) ([]Question, error) {
	if len(rows) == 0 {
		return []Question{}, nil
	}
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	options, err := r.db.Q(ctx).ListOptionsForQuestions(ctx, ids)
	if err != nil {
		return nil, err
	}
	byQuestion := map[uuid.UUID][]Option{}
	for _, option := range options {
		byQuestion[option.QuestionID] = append(byQuestion[option.QuestionID], optionFromRow(option))
	}
	out := make([]Question, len(rows))
	for i, row := range rows {
		out[i] = questionFromRow(row)
		out[i].Options = byQuestion[row.ID]
	}
	return out, nil
}

func (r *Repository) List(ctx context.Context, subjectID uuid.UUID, filter Filter, page database.Page) ([]Question, error) {
	rows, err := r.db.Q(ctx).ListQuestions(ctx, query.ListQuestionsParams{
		SubjectID: subjectID, Difficulty: filter.Difficulty, Type: filter.Type, Tag: filter.Tag, Search: filter.Search,
		After: page.After, RowLimit: page.FetchLimit(),
	})
	if err != nil {
		return nil, err
	}
	return r.withOptions(ctx, rows)
}

func (r *Repository) All(ctx context.Context, subjectID uuid.UUID, filter Filter, limit int) ([]Question, error) {
	var out []Question
	page := database.Page{Limit: config.ExportPageSize}
	for len(out) <= limit {
		batch, err := r.List(ctx, subjectID, filter, page)
		if err != nil {
			return nil, err
		}
		if len(batch) > page.Limit {
			batch = batch[:page.Limit]
			out = append(out, batch...)
			last := batch[len(batch)-1].ID
			page.After = &last
			continue
		}
		return append(out, batch...), nil
	}
	return out, nil
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (Question, error) {
	row, err := r.db.Q(ctx).GetQuestion(ctx, id)
	if err != nil {
		return Question{}, database.MapError(err)
	}
	out, err := r.withOptions(ctx, []query.Question{row})
	if err != nil {
		return Question{}, err
	}
	return out[0], nil
}

func (r *Repository) ByIDs(ctx context.Context, subjectID uuid.UUID, ids []uuid.UUID) ([]Question, error) {
	rows, err := r.db.Q(ctx).GetQuestionsByIDs(ctx, query.GetQuestionsByIDsParams{Ids: ids, SubjectID: subjectID})
	if err != nil {
		return nil, err
	}
	return r.withOptions(ctx, rows)
}

func (r *Repository) Create(ctx context.Context, subjectID, ownerID uuid.UUID, in Input) (uuid.UUID, error) {
	row, err := r.db.Q(ctx).CreateQuestion(ctx, query.CreateQuestionParams{
		SubjectID: subjectID, OwnerID: ownerID, Type: in.Type, Difficulty: in.Difficulty, Body: in.Body,
		MediaFileID: in.MediaFileID, Explanation: in.Explanation, Weight: int32(in.Weight), Tags: in.Tags,
	})
	if err != nil {
		return uuid.Nil, database.MapError(err)
	}
	return row.ID, r.replaceOptions(ctx, row.ID, in.Options)
}

func (r *Repository) Update(ctx context.Context, id uuid.UUID, in Input, at time.Time) error {
	_, err := r.db.Q(ctx).UpdateQuestion(ctx, query.UpdateQuestionParams{
		ID: id, Type: in.Type, Difficulty: in.Difficulty, Body: in.Body, MediaFileID: in.MediaFileID,
		Explanation: in.Explanation, Weight: int32(in.Weight), Tags: in.Tags, UpdatedAt: at,
	})
	if err != nil {
		return database.MapError(err)
	}
	return r.replaceOptions(ctx, id, in.Options)
}

func (r *Repository) replaceOptions(ctx context.Context, questionID uuid.UUID, options []OptionInput) error {
	q := r.db.Q(ctx)
	if err := q.DeleteQuestionOptions(ctx, questionID); err != nil {
		return err
	}
	for i, option := range options {
		if _, err := q.CreateQuestionOption(ctx, query.CreateQuestionOptionParams{
			QuestionID: questionID, Position: int32(i), Body: option.Body, MediaFileID: option.MediaFileID, IsCorrect: option.IsCorrect,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID, at time.Time) error {
	affected, err := r.db.Q(ctx).SoftDeleteQuestion(ctx, query.SoftDeleteQuestionParams{ID: id, DeletedAt: &at})
	if err != nil {
		return err
	}
	if affected == 0 {
		return fault.ErrNotFound
	}
	return nil
}

func (r *Repository) Pool(ctx context.Context, subjectID uuid.UUID, difficulty string, tags []string) ([]uuid.UUID, error) {
	if tags == nil {
		tags = []string{}
	}
	return r.db.Q(ctx).ListPoolQuestionIDs(ctx, query.ListPoolQuestionIDsParams{SubjectID: subjectID, Difficulty: difficulty, Tags: tags})
}

func (r *Repository) Tags(ctx context.Context, subjectID uuid.UUID) ([]string, error) {
	return r.db.Q(ctx).ListQuestionTags(ctx, subjectID)
}

func (r *Repository) SubjectsForFile(ctx context.Context, fileID uuid.UUID) ([]uuid.UUID, error) {
	return r.db.Q(ctx).SubjectsForQuestionFile(ctx, &fileID)
}
