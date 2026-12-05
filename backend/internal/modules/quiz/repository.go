package quiz

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

var errSnapshotMissing = errors.New("quiz: question snapshot missing after insert")

type Repository struct {
	db *database.DB
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context, classroomID uuid.UUID, viewer *uuid.UUID, publishedOnly bool) ([]Quiz, error) {
	rows, err := r.db.Q(ctx).ListQuizzes(ctx, query.ListQuizzesParams{ViewerID: viewer, ClassroomID: classroomID, PublishedOnly: publishedOnly})
	if err != nil {
		return nil, err
	}
	out := make([]Quiz, len(rows))
	for i, row := range rows {
		item, err := quizFromRow(query.Quiz{
			ID: row.ID, ClassroomID: row.ClassroomID, Title: row.Title, Instructions: row.Instructions, OpensAt: row.OpensAt,
			ClosesAt: row.ClosesAt, DurationMinutes: row.DurationMinutes, MaxAttempts: row.MaxAttempts,
			ShuffleQuestions: row.ShuffleQuestions, ShuffleOptions: row.ShuffleOptions, ShowScore: row.ShowScore,
			ShowReview: row.ShowReview, SelectionMode: row.SelectionMode, PackageRules: row.PackageRules,
			AntiCheat: row.AntiCheat, Status: row.Status, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
		if err != nil {
			return nil, err
		}
		item.AttemptCount, item.MyAttemptCount = int(row.AttemptCount), int(row.MyAttemptCount)
		item.MyBestScore = database.FloatFromNumeric(row.MyBestScore)
		if row.OpenAttemptID != uuid.Nil {
			id := row.OpenAttemptID
			item.OpenAttemptID = &id
		}
		out[i] = item
	}
	return out, nil
}

func (r *Repository) Settings(ctx context.Context, id uuid.UUID) (Quiz, error) {
	row, err := r.db.Q(ctx).GetQuiz(ctx, id)
	if err != nil {
		return Quiz{}, database.MapError(err)
	}
	return quizFromRow(row)
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (Quiz, error) {
	out, err := r.Settings(ctx, id)
	if err != nil {
		return Quiz{}, err
	}
	out.QuestionIDs, err = r.db.Q(ctx).ListQuizQuestionIDs(ctx, id)
	return out, err
}

func (r *Repository) HasLiveAttempt(ctx context.Context, quizID uuid.UUID, cutoff time.Time, timerRunsWhenLocked bool) (bool, error) {
	return r.db.Q(ctx).QuizHasLiveAttempt(ctx, query.QuizHasLiveAttemptParams{QuizID: quizID, Cutoff: cutoff, TimerRunsWhenLocked: timerRunsWhenLocked})
}

func (r *Repository) Student(ctx context.Context, id uuid.UUID) (Identity, error) {
	row, err := r.db.Q(ctx).GetAttemptStudent(ctx, id)
	if err != nil {
		return Identity{}, database.MapError(err)
	}
	out := Identity{Name: row.FullName}
	if row.Nisn != nil {
		out.Identifier = *row.Nisn
	}
	return out, nil
}

type quizRow struct {
	rules     json.RawMessage
	antiCheat json.RawMessage
}

func encode(in Input, anti AntiCheat) (quizRow, error) {
	rules := in.PackageRules
	if rules == nil {
		rules = []PackageRule{}
	}
	rawRules, err := json.Marshal(rules)
	if err != nil {
		return quizRow{}, err
	}
	rawAnti, err := json.Marshal(anti)
	if err != nil {
		return quizRow{}, err
	}
	return quizRow{rules: rawRules, antiCheat: rawAnti}, nil
}

func (r *Repository) Create(ctx context.Context, classroomID, createdBy uuid.UUID, in Input, anti AntiCheat) (uuid.UUID, error) {
	encoded, err := encode(in, anti)
	if err != nil {
		return uuid.Nil, err
	}
	row, err := r.db.Q(ctx).CreateQuiz(ctx, query.CreateQuizParams{
		ClassroomID: classroomID, Title: in.Title, Instructions: in.Instructions, OpensAt: in.OpensAt, ClosesAt: in.ClosesAt,
		DurationMinutes: int32(in.DurationMinutes), MaxAttempts: int32(in.MaxAttempts), ShuffleQuestions: in.ShuffleQuestions,
		ShuffleOptions: in.ShuffleOptions, ShowScore: in.ShowScore, ShowReview: in.ShowReview, SelectionMode: in.SelectionMode,
		PackageRules: encoded.rules, AntiCheat: encoded.antiCheat, Status: in.Status, CreatedBy: createdBy,
	})
	if err != nil {
		return uuid.Nil, database.MapError(err)
	}
	return row.ID, r.replaceQuestions(ctx, row.ID, in.QuestionIDs)
}

func (r *Repository) Update(ctx context.Context, id uuid.UUID, in Input, anti AntiCheat, at time.Time, replaceQuestions bool) error {
	encoded, err := encode(in, anti)
	if err != nil {
		return err
	}
	if _, err := r.db.Q(ctx).UpdateQuiz(ctx, query.UpdateQuizParams{
		ID: id, Title: in.Title, Instructions: in.Instructions, OpensAt: in.OpensAt, ClosesAt: in.ClosesAt,
		DurationMinutes: int32(in.DurationMinutes), MaxAttempts: int32(in.MaxAttempts), ShuffleQuestions: in.ShuffleQuestions,
		ShuffleOptions: in.ShuffleOptions, ShowScore: in.ShowScore, ShowReview: in.ShowReview, SelectionMode: in.SelectionMode,
		PackageRules: encoded.rules, AntiCheat: encoded.antiCheat, Status: in.Status, UpdatedAt: at,
	}); err != nil {
		return database.MapError(err)
	}
	if !replaceQuestions {
		return nil
	}
	return r.replaceQuestions(ctx, id, in.QuestionIDs)
}

func (r *Repository) replaceQuestions(ctx context.Context, quizID uuid.UUID, ids []uuid.UUID) error {
	q := r.db.Q(ctx)
	if err := q.ClearQuizQuestions(ctx, quizID); err != nil {
		return err
	}
	for i, id := range ids {
		if err := q.AddQuizQuestion(ctx, query.AddQuizQuestionParams{QuizID: quizID, QuestionID: id, Position: int32(i)}); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) (bool, error) {
	affected, err := r.db.Q(ctx).DeleteQuiz(ctx, id)
	return affected > 0, err
}

func (r *Repository) AttemptCount(ctx context.Context, quizID uuid.UUID) (int, error) {
	count, err := r.db.Q(ctx).CountQuizAttempts(ctx, quizID)
	return int(count), err
}

func (r *Repository) StudentAttemptCount(ctx context.Context, quizID, studentID uuid.UUID) (int, error) {
	count, err := r.db.Q(ctx).CountStudentAttempts(ctx, query.CountStudentAttemptsParams{QuizID: quizID, StudentID: studentID})
	return int(count), err
}

func (r *Repository) OpenAttempt(ctx context.Context, quizID, studentID uuid.UUID) (*Attempt, error) {
	row, err := r.db.Q(ctx).GetOpenAttempt(ctx, query.GetOpenAttemptParams{QuizID: quizID, StudentID: studentID})
	if database.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	attempt := attemptFromRow(row)
	return &attempt, nil
}

type newItem struct {
	questionID uuid.UUID
	snapshot   Snapshot
	optionMap  map[string]uuid.UUID
	maxPoints  int
	fileIDs    []uuid.UUID
}

func (r *Repository) CreateAttempt(ctx context.Context, quizID, studentID, sessionID uuid.UUID, seed int64, startedAt, deadline time.Time, items []newItem) (Attempt, error) {
	q := r.db.Q(ctx)
	number, err := q.NextAttemptNumber(ctx, query.NextAttemptNumberParams{QuizID: quizID, StudentID: studentID})
	if err != nil {
		return Attempt{}, err
	}
	row, err := q.CreateAttempt(ctx, query.CreateAttemptParams{
		QuizID: quizID, StudentID: studentID, AttemptNo: number, Seed: seed, SessionID: sessionID, StartedAt: startedAt, DeadlineAt: deadline,
	})
	if err != nil {
		return Attempt{}, database.MapError(err)
	}
	snapshotIDs, err := r.storeSnapshots(ctx, items)
	if err != nil {
		return Attempt{}, err
	}
	params := make([]query.CreateAttemptItemsParams, len(items))
	for i, item := range items {
		optionMap, err := json.Marshal(item.optionMap)
		if err != nil {
			return Attempt{}, err
		}
		fileIDs := item.fileIDs
		if fileIDs == nil {
			fileIDs = []uuid.UUID{}
		}
		params[i] = query.CreateAttemptItemsParams{
			AttemptID: row.ID, Position: int32(i), QuestionID: item.questionID, SnapshotID: &snapshotIDs[i], OptionMap: optionMap,
			MaxPoints: int32(item.maxPoints), FileIds: fileIDs,
		}
	}
	if _, err := q.CreateAttemptItems(ctx, params); err != nil {
		return Attempt{}, database.MapError(err)
	}
	return attemptFromRow(row), nil
}

func (r *Repository) storeSnapshots(ctx context.Context, items []newItem) ([]uuid.UUID, error) {
	snapshots := make([]json.RawMessage, len(items))
	for i, item := range items {
		encoded, err := json.Marshal(item.snapshot)
		if err != nil {
			return nil, err
		}
		snapshots[i] = encoded
	}
	ids := make([]uuid.UUID, len(items))
	if len(items) == 0 {
		return ids, nil
	}
	q := r.db.Q(ctx)
	if err := q.InsertQuestionSnapshots(ctx, snapshots); err != nil {
		return nil, database.MapError(err)
	}
	rows, err := q.QuestionSnapshotIDs(ctx, snapshots)
	if err != nil {
		return nil, err
	}
	if len(rows) != len(items) {
		return nil, errSnapshotMissing
	}
	for _, row := range rows {
		ids[row.Ord-1] = row.ID
	}
	return ids, nil
}

func (r *Repository) Attempt(ctx context.Context, id uuid.UUID) (Attempt, error) {
	row, err := r.db.Q(ctx).GetAttempt(ctx, id)
	if err != nil {
		return Attempt{}, database.MapError(err)
	}
	return attemptFromRow(row), nil
}

func (r *Repository) LockAttempt(ctx context.Context, id uuid.UUID) (Attempt, error) {
	row, err := r.db.Q(ctx).LockAttempt(ctx, id)
	if err != nil {
		return Attempt{}, database.MapError(err)
	}
	return attemptFromRow(row), nil
}

func (r *Repository) BindSession(ctx context.Context, id, sessionID uuid.UUID) error {
	return r.db.Q(ctx).BindAttemptSession(ctx, query.BindAttemptSessionParams{ID: id, SessionID: sessionID})
}

func (r *Repository) Items(ctx context.Context, attemptID uuid.UUID) ([]Item, error) {
	rows, err := r.db.Q(ctx).ListAttemptItems(ctx, attemptID)
	if err != nil {
		return nil, err
	}
	out := make([]Item, len(rows))
	for i, row := range rows {
		if out[i], err = itemFromRow(row); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *Repository) Item(ctx context.Context, attemptID, itemID uuid.UUID) (Item, error) {
	row, err := r.db.Q(ctx).GetAttemptItem(ctx, query.GetAttemptItemParams{ID: itemID, AttemptID: attemptID})
	if err != nil {
		return Item{}, database.MapError(err)
	}
	return itemFromRow(query.ListAttemptItemsRow(row))
}

func (r *Repository) Answers(ctx context.Context, attemptID uuid.UUID) (map[uuid.UUID]Answer, error) {
	rows, err := r.db.Q(ctx).ListAttemptAnswers(ctx, attemptID)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]Answer, len(rows))
	for _, row := range rows {
		out[row.ItemID] = answerFromRow(row)
	}
	return out, nil
}

func (r *Repository) SaveAnswer(ctx context.Context, item Item, optionID *uuid.UUID, essay *string, in AnswerInput, at time.Time) (Answer, error) {
	q := r.db.Q(ctx)
	row, err := q.UpsertAttemptAnswer(ctx, query.UpsertAttemptAnswerParams{
		AttemptID: item.AttemptID, ItemID: item.ID, QuestionID: item.QuestionID, OptionID: optionID, EssayText: essay,
		Revision: int32(in.Revision), IdempotencyKey: in.IdempotencyKey, AnsweredAt: at,
	})
	if database.IsNotFound(err) {
		row, err = q.GetAnswerByItem(ctx, item.ID)
	}
	if err != nil {
		return Answer{}, database.MapError(err)
	}
	return answerFromRow(row), nil
}

func (r *Repository) Answer(ctx context.Context, id uuid.UUID) (Answer, error) {
	row, err := r.db.Q(ctx).GetAnswer(ctx, id)
	if err != nil {
		return Answer{}, database.MapError(err)
	}
	return answerFromRow(row), nil
}

func (r *Repository) SetAnswerScores(ctx context.Context, scores map[uuid.UUID]float64) error {
	if len(scores) == 0 {
		return nil
	}
	params := query.SetAnswerScoresParams{Ids: make([]uuid.UUID, 0, len(scores)), Scores: make([]pgtype.Numeric, 0, len(scores))}
	for id, score := range scores {
		params.Ids = append(params.Ids, id)
		params.Scores = append(params.Scores, database.NumericFromFloat(score))
	}
	return r.db.Q(ctx).SetAnswerScores(ctx, params)
}

func (r *Repository) GradeAnswer(ctx context.Context, id uuid.UUID, score float64, by uuid.UUID, at time.Time) (Answer, error) {
	row, err := r.db.Q(ctx).GradeAnswer(ctx, query.GradeAnswerParams{ID: id, Score: database.NumericFromFloat(score), GradedBy: &by, GradedAt: &at})
	if err != nil {
		return Answer{}, database.MapError(err)
	}
	return answerFromRow(row), nil
}

func (r *Repository) UpdateViolations(ctx context.Context, a Attempt) (Attempt, error) {
	row, err := r.db.Q(ctx).UpdateAttemptViolations(ctx, query.UpdateAttemptViolationsParams{
		ID: a.ID, ViolationCount: int32(a.ViolationCount), Strikes: int32(a.Strikes), LastViolationAt: a.LastViolation,
		Status: a.Status, LockedAt: a.LockedAt,
	})
	if err != nil {
		return Attempt{}, err
	}
	return attemptFromRow(row), nil
}

func (r *Repository) InsertEvent(ctx context.Context, attemptID uuid.UUID, eventType string, counted bool, at time.Time, meta json.RawMessage) error {
	if len(meta) == 0 {
		meta = json.RawMessage(`{}`)
	}
	_, err := r.db.Q(ctx).InsertExamEvent(ctx, query.InsertExamEventParams{AttemptID: attemptID, Type: eventType, Counted: counted, ServerTime: at, ClientMeta: meta})
	return err
}

func (r *Repository) Events(ctx context.Context, attemptID uuid.UUID) ([]Event, error) {
	rows, err := r.db.Q(ctx).ListAttemptEvents(ctx, attemptID)
	if err != nil {
		return nil, err
	}
	out := make([]Event, len(rows))
	for i, row := range rows {
		out[i] = Event{ID: row.ID, Type: row.Type, Counted: row.Counted, ServerTime: row.ServerTime, Meta: row.ClientMeta}
	}
	return out, nil
}

func (r *Repository) Submit(ctx context.Context, id uuid.UUID, at time.Time, reason string, score float64, needsReview bool) (Attempt, error) {
	row, err := r.db.Q(ctx).SubmitAttempt(ctx, query.SubmitAttemptParams{
		ID: id, SubmittedAt: &at, SubmitReason: &reason, Score: database.NumericFromFloat(score), NeedsReview: needsReview,
	})
	if err != nil {
		return Attempt{}, database.MapError(err)
	}
	return attemptFromRow(row), nil
}

func (r *Repository) UpdateScore(ctx context.Context, id uuid.UUID, score float64, needsReview bool) error {
	return r.db.Q(ctx).UpdateAttemptScore(ctx, query.UpdateAttemptScoreParams{ID: id, Score: database.NumericFromFloat(score), NeedsReview: needsReview})
}

func (r *Repository) Unlock(ctx context.Context, id uuid.UUID, deadline time.Time) (Attempt, error) {
	row, err := r.db.Q(ctx).UnlockAttempt(ctx, query.UnlockAttemptParams{ID: id, DeadlineAt: deadline})
	if database.IsNotFound(err) {
		return Attempt{}, errAttemptClosed
	}
	if err != nil {
		return Attempt{}, err
	}
	return attemptFromRow(row), nil
}

func (r *Repository) Extend(ctx context.Context, id uuid.UUID, deadline time.Time) (Attempt, error) {
	row, err := r.db.Q(ctx).ExtendAttempt(ctx, query.ExtendAttemptParams{ID: id, DeadlineAt: deadline})
	if database.IsNotFound(err) {
		return Attempt{}, errAttemptClosed
	}
	if err != nil {
		return Attempt{}, err
	}
	return attemptFromRow(row), nil
}

func (r *Repository) Void(ctx context.Context, id uuid.UUID) (Attempt, error) {
	row, err := r.db.Q(ctx).VoidAttempt(ctx, id)
	if database.IsNotFound(err) {
		return Attempt{}, fault.ErrNotFound
	}
	if err != nil {
		return Attempt{}, err
	}
	return attemptFromRow(row), nil
}

func (r *Repository) QuizAttempts(ctx context.Context, quizID uuid.UUID) ([]Attempt, error) {
	rows, err := r.db.Q(ctx).ListQuizAttempts(ctx, quizID)
	if err != nil {
		return nil, err
	}
	out := make([]Attempt, len(rows))
	for i, row := range rows {
		out[i] = attemptFromRow(query.QuizAttempt{
			ID: row.ID, QuizID: row.QuizID, StudentID: row.StudentID, AttemptNo: row.AttemptNo, Seed: row.Seed,
			SessionID: row.SessionID, Status: row.Status, StartedAt: row.StartedAt, DeadlineAt: row.DeadlineAt,
			LockedAt: row.LockedAt, SubmittedAt: row.SubmittedAt, SubmitReason: row.SubmitReason,
			ViolationCount: row.ViolationCount, Strikes: row.Strikes, LastViolationAt: row.LastViolationAt, Score: row.Score,
			NeedsReview: row.NeedsReview,
		})
		out[i].StudentName, out[i].ItemCount, out[i].AnsweredCount = row.StudentName, int(row.ItemCount), int(row.AnsweredCount)
	}
	return out, nil
}

func (r *Repository) Overdue(ctx context.Context, cutoff time.Time, timerRunsWhenLocked bool, limit int) ([]uuid.UUID, error) {
	return r.db.Q(ctx).ListOverdueAttempts(ctx, query.ListOverdueAttemptsParams{Cutoff: cutoff, TimerRunsWhenLocked: timerRunsWhenLocked, Batch: int32(limit)})
}

func (r *Repository) UngradedEssays(ctx context.Context, quizID uuid.UUID) ([]Essay, error) {
	rows, err := r.db.Q(ctx).ListUngradedEssays(ctx, quizID)
	if err != nil {
		return nil, err
	}
	out := make([]Essay, len(rows))
	for i, row := range rows {
		var snapshot Snapshot
		if err := json.Unmarshal(row.Snapshot, &snapshot); err != nil {
			return nil, err
		}
		out[i] = Essay{
			Answer: answerFromRow(query.AttemptAnswer{
				ID: row.ID, AttemptID: row.AttemptID, ItemID: row.ItemID, QuestionID: row.QuestionID, OptionID: row.OptionID,
				EssayText: row.EssayText, Revision: row.Revision, IdempotencyKey: row.IdempotencyKey, AnsweredAt: row.AnsweredAt,
				Score: row.Score, GradedBy: row.GradedBy, GradedAt: row.GradedAt,
			}),
			StudentID: row.StudentID, StudentName: row.StudentName, Question: snapshot.Body, MaxPoints: int(row.MaxPoints),
		}
	}
	return out, nil
}

type analysisRow struct {
	attemptID    uuid.UUID
	attemptScore float64
	questionID   uuid.UUID
	snapshot     Snapshot
	maxPoints    int
	optionID     *uuid.UUID
	answerScore  *float64
}

func (r *Repository) AnalysisRows(ctx context.Context, quizID uuid.UUID) ([]analysisRow, error) {
	rows, err := r.db.Q(ctx).ListAnalysisRows(ctx, quizID)
	if err != nil {
		return nil, err
	}
	out := make([]analysisRow, len(rows))
	for i, row := range rows {
		var snapshot Snapshot
		if err := json.Unmarshal(row.Snapshot, &snapshot); err != nil {
			return nil, err
		}
		score := 0.0
		if value := database.FloatFromNumeric(row.AttemptScore); value != nil {
			score = *value
		}
		out[i] = analysisRow{
			attemptID: row.AttemptID, attemptScore: score, questionID: row.QuestionID, snapshot: snapshot,
			maxPoints: int(row.MaxPoints), optionID: row.OptionID, answerScore: database.FloatFromNumeric(row.AnswerScore),
		}
	}
	return out, nil
}

func (r *Repository) StudentHasFile(ctx context.Context, studentID, fileID uuid.UUID) (bool, error) {
	return r.db.Q(ctx).StudentHasAttemptFile(ctx, query.StudentHasAttemptFileParams{StudentID: studentID, FileID: fileID})
}

func (r *Repository) PurgeEvents(ctx context.Context, before time.Time) (int64, error) {
	return r.db.Q(ctx).DeleteExamEventsBefore(ctx, before)
}
