package quiz

import (
	"context"
	crand "crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"pjj/internal/modules/questionbank"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

func newSeed() int64 {
	var buf [8]byte
	_, _ = crand.Read(buf[:])
	return int64(binary.LittleEndian.Uint64(buf[:]) >> 1)
}

func opaqueID() string {
	buf := make([]byte, config.OpaqueOptionBytes)
	_, _ = crand.Read(buf)
	return base64.RawURLEncoding.EncodeToString(buf)
}

func (s *Service) grace(ctx context.Context) time.Duration {
	return time.Duration(s.settings.Int(ctx, setting.KeySubmitGraceSeconds)) * time.Second
}

func (s *Service) checkRate(ctx context.Context, actor access.Actor, scope, key string) error {
	limit := s.settings.Int(ctx, key)
	if limit == 0 {
		return nil
	}
	decision, err := s.limiter.Hit(ctx, "quiz:"+scope+":"+actor.UserID.String(), int64(limit), time.Minute)
	if err != nil {
		return err
	}
	if !decision.Allowed {
		return errTooManyRequests.WithParam("retry_after_seconds", int(decision.RetryAfter.Seconds()))
	}
	return nil
}

func (s *Service) pick(ctx context.Context, q Quiz, subjectID uuid.UUID, rng *rand.Rand) ([]uuid.UUID, error) {
	if q.SelectionMode == SelectionManual {
		ids := slices.Clone(q.QuestionIDs)
		if q.ShuffleQuestions {
			rng.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
		}
		return ids, nil
	}
	var chosen []uuid.UUID
	for _, rule := range q.PackageRules {
		pool, err := s.questions.Pool(ctx, subjectID, rule.Difficulty, rule.Tags)
		if err != nil {
			return nil, err
		}
		pool = slices.DeleteFunc(pool, func(id uuid.UUID) bool { return slices.Contains(chosen, id) })
		if len(pool) < rule.Count {
			return nil, errPoolInsufficient.WithParam("available", len(pool)).WithParam("requested", rule.Count)
		}
		for _, index := range rng.Perm(len(pool))[:rule.Count] {
			chosen = append(chosen, pool[index])
		}
	}
	if q.ShuffleQuestions {
		rng.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })
	}
	return chosen, nil
}

func buildItem(question questionbank.Question, shuffle bool, rng *rand.Rand) newItem {
	options := slices.Clone(question.Options)
	if shuffle {
		rng.Shuffle(len(options), func(i, j int) { options[i], options[j] = options[j], options[i] })
	}
	snapshot := Snapshot{Type: question.Type, Body: question.Body, MediaFileID: question.MediaFileID, Explanation: question.Explanation}
	optionMap := make(map[string]uuid.UUID, len(options))
	for _, option := range options {
		snapshot.Options = append(snapshot.Options, SnapshotOption{ID: option.ID, Body: option.Body, MediaFileID: option.MediaFileID, Correct: option.IsCorrect})
		optionMap[opaqueID()] = option.ID
	}
	return newItem{questionID: question.ID, snapshot: snapshot, optionMap: optionMap, maxPoints: question.Weight, fileIDs: question.FileIDs()}
}

func (s *Service) Start(ctx context.Context, actor access.Actor, quizID uuid.UUID) (Attempt, error) {
	q, membership, err := s.load(ctx, actor, quizID, false)
	if err != nil {
		return Attempt{}, err
	}
	if !membership.IsStudent {
		return Attempt{}, fault.ErrForbidden
	}
	existing, err := s.repo.OpenAttempt(ctx, quizID, actor.UserID)
	if err != nil {
		return Attempt{}, err
	}
	if existing != nil {
		return *existing, s.noteConflict(ctx, existing.ID, s.bind(ctx, actor, existing))
	}
	now := s.clock.Now()
	if !q.OpenAt(now) {
		return Attempt{}, errNotOpen
	}
	used, err := s.repo.StudentAttemptCount(ctx, quizID, actor.UserID)
	if err != nil {
		return Attempt{}, err
	}
	if used >= q.MaxAttempts {
		return Attempt{}, errNoAttemptsLeft
	}
	seed := newSeed()
	rng := rand.New(rand.NewPCG(uint64(seed), uint64(seed)^uint64(quizID.ID())))
	ids, err := s.pick(ctx, q, membership.Classroom.SubjectID, rng)
	if err != nil {
		return Attempt{}, err
	}
	questions, err := s.questions.Select(ctx, membership.Classroom.SubjectID, ids)
	if err != nil {
		return Attempt{}, err
	}
	if len(questions) == 0 {
		return Attempt{}, errNoQuestions
	}
	items := make([]newItem, len(questions))
	for i, question := range questions {
		items[i] = buildItem(question, q.ShuffleOptions, rng)
	}
	deadline := now.Add(time.Duration(q.DurationMinutes) * time.Minute)
	if q.ClosesAt.Before(deadline) {
		deadline = q.ClosesAt
	}
	var created Attempt
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		created, err = s.repo.CreateAttempt(ctx, quizID, actor.UserID, actor.SessionID, seed, now, deadline, items)
		if err != nil {
			return err
		}
		return s.scheduleAutoSubmit(ctx, created)
	})
	if fault.HasCode(err, fault.ErrConflict.Code) {
		if existing, findErr := s.repo.OpenAttempt(ctx, quizID, actor.UserID); findErr == nil && existing != nil {
			return *existing, nil
		}
	}
	return created, err
}

func (s *Service) scheduleAutoSubmit(ctx context.Context, attempt Attempt) error {
	return s.jobs.Enqueue(ctx, AutoSubmitArgs{AttemptID: attempt.ID}, &river.InsertOpts{
		ScheduledAt: attempt.DeadlineAt.Add(s.grace(ctx)),
		UniqueOpts:  river.UniqueOpts{ByArgs: true},
	})
}

func (s *Service) timerPaused(ctx context.Context, attempt Attempt) bool {
	return attempt.Status == AttemptLocked && !s.settings.Bool(ctx, setting.KeyTimerRunsWhenLocked)
}

func (s *Service) dueAt(ctx context.Context, attempt Attempt, q Quiz) time.Time {
	due := attempt.DeadlineAt
	if s.timerPaused(ctx, attempt) && q.ClosesAt.After(due) {
		due = q.ClosesAt
	}
	return due.Add(s.grace(ctx))
}

func (s *Service) reviewOpen(ctx context.Context, q Quiz) (bool, error) {
	cutoff := s.clock.Now().Add(-s.grace(ctx))
	if cutoff.Before(q.ClosesAt) {
		return false, nil
	}
	live, err := s.repo.HasLiveAttempt(ctx, q.ID, cutoff, s.settings.Bool(ctx, setting.KeyTimerRunsWhenLocked))
	return !live, err
}

func (s *Service) bind(ctx context.Context, actor access.Actor, attempt *Attempt) error {
	if attempt.SessionID == actor.SessionID {
		return nil
	}
	if attempt.SessionID == uuid.Nil {
		attempt.SessionID = actor.SessionID
		return s.repo.BindSession(ctx, attempt.ID, actor.SessionID)
	}
	return errOtherDevice
}

func (s *Service) noteConflict(ctx context.Context, attemptID uuid.UUID, err error) error {
	if fault.HasCode(err, errOtherDevice.Code) {
		if insertErr := s.repo.InsertEvent(ctx, attemptID, EventSessionConflict, false, s.clock.Now(), nil); insertErr != nil {
			return insertErr
		}
	}
	return err
}

func (s *Service) ownAttempt(ctx context.Context, actor access.Actor, attempt *Attempt) error {
	if attempt.StudentID != actor.UserID {
		return fault.ErrNotFound
	}
	return s.bind(ctx, actor, attempt)
}

func (s *Service) View(ctx context.Context, actor access.Actor, attemptID uuid.UUID) (View, error) {
	attempt, err := s.repo.Attempt(ctx, attemptID)
	if err != nil {
		return View{}, err
	}
	q, err := s.repo.Settings(ctx, attempt.QuizID)
	if err != nil {
		return View{}, err
	}
	membership, err := s.classrooms.Access(ctx, actor, q.ClassroomID)
	if err != nil {
		return View{}, err
	}
	view := View{Quiz: q, Attempt: attempt}
	switch {
	case membership.CanManage():
		view.ShowScore, view.ShowReview, view.ShowKeys = true, true, true
	case membership.IsStudent:
		if attempt.Open() {
			if err := s.ownAttempt(ctx, actor, &attempt); err != nil {
				return View{}, s.noteConflict(ctx, attempt.ID, err)
			}
		} else if attempt.StudentID != actor.UserID {
			return View{}, fault.ErrNotFound
		}
		submitted := attempt.Status == AttemptSubmitted
		view.ShowScore = submitted && q.ShowScore
		if submitted && q.ShowReview {
			if view.ShowReview, err = s.reviewOpen(ctx, q); err != nil {
				return View{}, err
			}
		}
		view.ShowKeys = view.ShowReview
	default:
		return View{}, fault.ErrNotFound
	}
	view.Attempt = attempt
	if view.Identity, err = s.repo.Student(ctx, attempt.StudentID); err != nil {
		return View{}, err
	}
	if view.Items, err = s.repo.Items(ctx, attemptID); err != nil {
		return View{}, err
	}
	view.Answers, err = s.repo.Answers(ctx, attemptID)
	return view, err
}

func (s *Service) writable(ctx context.Context, actor access.Actor, attemptID uuid.UUID) (Attempt, error) {
	attempt, err := s.repo.LockAttempt(ctx, attemptID)
	if err != nil {
		return Attempt{}, err
	}
	if err := s.ownAttempt(ctx, actor, &attempt); err != nil {
		return Attempt{}, err
	}
	switch attempt.Status {
	case AttemptLocked:
		return Attempt{}, errAttemptLocked
	case AttemptInProgress:
	default:
		return Attempt{}, errAttemptClosed
	}
	if s.clock.Now().After(attempt.DeadlineAt.Add(s.grace(ctx))) {
		return Attempt{}, errTimeUp
	}
	return attempt, nil
}

func (s *Service) Answer(ctx context.Context, actor access.Actor, attemptID, itemID uuid.UUID, in AnswerInput) (Answer, Item, error) {
	if err := s.checkRate(ctx, actor, "answers", setting.KeyRateAnswersPerMinute); err != nil {
		return Answer{}, Item{}, err
	}
	var saved Answer
	var item Item
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.writable(ctx, actor, attemptID); err != nil {
			return err
		}
		var err error
		item, err = s.repo.Item(ctx, attemptID, itemID)
		if err != nil {
			return err
		}
		var fields fault.Fields
		var optionID *uuid.UUID
		var essay *string
		switch item.Snapshot.Type {
		case typeMCQ:
			fields.Check(in.EssayText == nil, "essay_text", fault.CodeInvalidValue)
			if in.OptionID != nil {
				id, ok := item.OptionMap[*in.OptionID]
				fields.Check(ok, "option_id", codeOption)
				optionID = &id
			}
		case typeEssay:
			fields.Check(in.OptionID == nil, "option_id", fault.CodeInvalidValue)
			if in.EssayText != nil {
				fields.Text("essay_text", *in.EssayText, false, config.MaxRichTextLen)
				essay = in.EssayText
			}
		}
		if in.Revision < 1 {
			fields.Add("revision", fault.CodeInvalidValue)
		}
		if err := fields.Err(); err != nil {
			return err
		}
		now := s.clock.Now()
		if saved, err = s.repo.SaveAnswer(ctx, item, optionID, essay, in, now); err != nil || saved.Revision != in.Revision || !saved.AnsweredAt.Equal(now) {
			return err
		}
		meta, err := json.Marshal(map[string]int{"position": item.Position, "revision": saved.Revision})
		if err != nil {
			return err
		}
		return s.repo.InsertEvent(ctx, attemptID, EventAnswerSaved, false, now, meta)
	})
	return saved, item, s.noteConflict(ctx, attemptID, err)
}

func (s *Service) counts(eventType string, anti AntiCheat) (known, counted bool) {
	switch eventType {
	case EventVisibilityHidden, EventBlur, EventPageHide, EventMultipleTabs:
		return true, true
	case EventFullscreenExit:
		return true, anti.RequireFullscreen
	case EventDevtools:
		return true, anti.CountDevtools
	case EventCopy, EventPaste, EventContextMenu:
		return true, false
	}
	return false, false
}

func (s *Service) Event(ctx context.Context, actor access.Actor, attemptID uuid.UUID, in EventInput) (EventResult, error) {
	if err := s.checkRate(ctx, actor, "events", setting.KeyRateEventsPerMinute); err != nil {
		return EventResult{}, err
	}
	var result EventResult
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		attempt, err := s.repo.LockAttempt(ctx, attemptID)
		if err != nil {
			return err
		}
		if err := s.ownAttempt(ctx, actor, &attempt); err != nil {
			return err
		}
		if !attempt.Open() {
			return errAttemptClosed
		}
		q, err := s.repo.Settings(ctx, attempt.QuizID)
		if err != nil {
			return err
		}
		known, countable := s.counts(in.Type, q.AntiCheat)
		var fields fault.Fields
		fields.Check(known, "type", codeEventType)
		fields.Check(len(in.Meta) <= config.MaxEventMetaBytes, "meta", fault.CodeTooLong)
		if err := fields.Err(); err != nil {
			return err
		}
		now := s.clock.Now()
		counted := countable && attempt.Status == AttemptInProgress &&
			(attempt.LastViolation == nil || now.Sub(*attempt.LastViolation) >= config.ViolationDebounce)
		if counted {
			attempt.ViolationCount++
			attempt.Strikes++
			attempt.LastViolation = &now
			if attempt.Strikes >= q.AntiCheat.ViolationLimit {
				attempt.Status, attempt.LockedAt = AttemptLocked, &now
			}
			if attempt, err = s.repo.UpdateViolations(ctx, attempt); err != nil {
				return err
			}
		}
		result = EventResult{Counted: counted, Attempt: attempt, Limit: q.AntiCheat.ViolationLimit}
		return s.repo.InsertEvent(ctx, attempt.ID, in.Type, counted, now, in.Meta)
	})
	return result, s.noteConflict(ctx, attemptID, err)
}

func (s *Service) Submit(ctx context.Context, actor access.Actor, attemptID uuid.UUID) (Attempt, error) {
	var submitted Attempt
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		attempt, err := s.repo.LockAttempt(ctx, attemptID)
		if err != nil {
			return err
		}
		if attempt.StudentID != actor.UserID {
			return fault.ErrNotFound
		}
		if attempt.Status == AttemptSubmitted {
			submitted = attempt
			return nil
		}
		if _, err := s.writable(ctx, actor, attemptID); err != nil {
			if fault.HasCode(err, errTimeUp.Code) {
				submitted, err = s.finish(ctx, attempt, ReasonTimeout)
			}
			return err
		}
		submitted, err = s.finish(ctx, attempt, ReasonStudent)
		return err
	})
	return submitted, s.noteConflict(ctx, attemptID, err)
}

func score(items []Item, answers map[uuid.UUID]Answer) (total float64, needsReview bool) {
	earned, possible := 0.0, 0
	for _, item := range items {
		possible += item.MaxPoints
		answer, ok := answers[item.ID]
		if !ok {
			continue
		}
		if answer.Score != nil {
			earned += *answer.Score
		} else if item.Snapshot.Type == typeEssay && answer.EssayText != nil && *answer.EssayText != "" {
			needsReview = true
		}
	}
	if possible == 0 {
		return 0, needsReview
	}
	return database.RoundScore(earned / float64(possible) * 100), needsReview
}

func (s *Service) finish(ctx context.Context, attempt Attempt, reason string) (Attempt, error) {
	items, err := s.repo.Items(ctx, attempt.ID)
	if err != nil {
		return Attempt{}, err
	}
	answers, err := s.repo.Answers(ctx, attempt.ID)
	if err != nil {
		return Attempt{}, err
	}
	scores := make(map[uuid.UUID]float64, len(items))
	for _, item := range items {
		answer, ok := answers[item.ID]
		if !ok || item.Snapshot.Type != typeMCQ {
			continue
		}
		points := 0.0
		if correct := item.Snapshot.correctOption(); correct != nil && answer.OptionID != nil && *answer.OptionID == *correct {
			points = float64(item.MaxPoints)
		}
		scores[answer.ID] = points
		answer.Score = &points
		answers[item.ID] = answer
	}
	if err := s.repo.SetAnswerScores(ctx, scores); err != nil {
		return Attempt{}, err
	}
	total, needsReview := score(items, answers)
	return s.repo.Submit(ctx, attempt.ID, s.clock.Now(), reason, total, needsReview)
}

func (s *Service) AutoSubmit(ctx context.Context, attemptID uuid.UUID) (time.Duration, error) {
	var wait time.Duration
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		attempt, err := s.repo.LockAttempt(ctx, attemptID)
		if database.IsNotFound(err) || fault.HasCode(err, fault.ErrNotFound.Code) {
			return nil
		}
		if err != nil || !attempt.Open() {
			return err
		}
		q, err := s.repo.Settings(ctx, attempt.QuizID)
		if err != nil {
			return err
		}
		if remaining := s.dueAt(ctx, attempt, q).Sub(s.clock.Now()); remaining > 0 {
			wait = remaining
			return nil
		}
		_, err = s.finish(ctx, attempt, ReasonTimeout)
		return err
	})
	return wait, err
}

func (s *Service) SweepOverdue(ctx context.Context) (int, error) {
	timerRuns := s.settings.Bool(ctx, setting.KeyTimerRunsWhenLocked)
	ids, err := s.repo.Overdue(ctx, s.clock.Now().Add(-s.grace(ctx)), timerRuns, config.AttemptSweepBatch)
	if err != nil {
		return 0, err
	}
	submitted := 0
	var failures []error
	for _, id := range ids {
		wait, err := s.AutoSubmit(ctx, id)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if wait == 0 {
			submitted++
		}
	}
	return submitted, errors.Join(failures...)
}
