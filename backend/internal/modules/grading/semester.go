package grading

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/classroom"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
)

type ClassroomScores struct {
	ClassroomID uuid.UUID
	ClassID     uuid.UUID
	SubjectCode string
	Scores      map[uuid.UUID]float64
}

type rosterKey struct {
	classroomID uuid.UUID
	studentID   uuid.UUID
}

func (r *Repository) semesterClassrooms(ctx context.Context, semesterID uuid.UUID, classIDs []uuid.UUID) ([]query.SemesterClassroomsRow, error) {
	return r.db.Q(ctx).SemesterClassrooms(ctx, query.SemesterClassroomsParams{SemesterID: semesterID, ClassIds: classIDs})
}

func (r *Repository) semesterRosters(ctx context.Context, semesterID uuid.UUID, classIDs []uuid.UUID) (map[uuid.UUID][]uuid.UUID, error) {
	rows, err := r.db.Q(ctx).SemesterRosters(ctx, query.SemesterRostersParams{SemesterID: semesterID, ClassIds: classIDs})
	if err != nil {
		return nil, err
	}
	out := map[uuid.UUID][]uuid.UUID{}
	for _, row := range rows {
		out[row.ClassroomID] = append(out[row.ClassroomID], row.StudentID)
	}
	return out, nil
}

func (r *Repository) semesterTotals(ctx context.Context, semesterID uuid.UUID, classIDs []uuid.UUID, now time.Time) (map[rosterKey]totals, error) {
	q := r.db.Q(ctx)
	out := map[rosterKey]totals{}
	assignments, err := q.SemesterAssignmentTotals(ctx, query.SemesterAssignmentTotalsParams{Now: now, SemesterID: semesterID, ClassIds: classIDs})
	if err != nil {
		return nil, err
	}
	for _, row := range assignments {
		key := rosterKey{row.ClassroomID, row.StudentID}
		t := out[key]
		t.assignmentCount, t.assignmentSum = int(row.Counted), row.Total
		out[key] = t
	}
	quizzes, err := q.SemesterQuizTotals(ctx, query.SemesterQuizTotalsParams{Now: now, SemesterID: semesterID, ClassIds: classIDs})
	if err != nil {
		return nil, err
	}
	for _, row := range quizzes {
		key := rosterKey{row.ClassroomID, row.StudentID}
		t := out[key]
		t.quizCount, t.quizSum = int(row.Counted), row.Total
		out[key] = t
	}
	attendance, err := q.SemesterAttendanceTotals(ctx, query.SemesterAttendanceTotalsParams{SemesterID: semesterID, ClassIds: classIDs})
	if err != nil {
		return nil, err
	}
	for _, row := range attendance {
		key := rosterKey{row.ClassroomID, row.StudentID}
		t := out[key]
		t.sessions, t.present = int(row.Counted), int(row.Present)
		out[key] = t
	}
	return out, nil
}

func (r *Repository) semesterFinalScores(ctx context.Context, semesterID uuid.UUID, classIDs []uuid.UUID) (map[rosterKey]float64, error) {
	rows, err := r.db.Q(ctx).SemesterFinalScores(ctx, query.SemesterFinalScoresParams{SemesterID: semesterID, ClassIds: classIDs})
	if err != nil {
		return nil, err
	}
	out := make(map[rosterKey]float64, len(rows))
	for _, row := range rows {
		final := 0.0
		if value := database.FloatFromNumeric(row.FinalScore); value != nil {
			final = *value
		}
		out[rosterKey{row.ClassroomID, row.StudentID}] = final
	}
	return out, nil
}

func (s *Service) SemesterScores(ctx context.Context, semesterID uuid.UUID, classIDs []uuid.UUID) ([]ClassroomScores, error) {
	if len(classIDs) == 0 {
		return nil, nil
	}
	locked, err := s.lockedAt(ctx, semesterID)
	if err != nil {
		return nil, err
	}
	rooms, err := s.repo.semesterClassrooms(ctx, semesterID, classIDs)
	if err != nil {
		return nil, err
	}
	rosters, err := s.repo.semesterRosters(ctx, semesterID, classIDs)
	if err != nil {
		return nil, err
	}
	snapshotted := func(at *time.Time) bool { return locked != nil && at != nil && at.Equal(*locked) }
	needsLive := false
	for _, room := range rooms {
		needsLive = needsLive || !snapshotted(room.GradesSnapshotAt)
	}
	var finals map[rosterKey]float64
	var sums map[rosterKey]totals
	if locked != nil {
		if finals, err = s.repo.semesterFinalScores(ctx, semesterID, classIDs); err != nil {
			return nil, err
		}
	}
	if needsLive {
		if sums, err = s.repo.semesterTotals(ctx, semesterID, classIDs, s.clock.Now()); err != nil {
			return nil, err
		}
	}
	threshold := s.settings.Int(ctx, setting.KeyThresholdValue)
	out := make([]ClassroomScores, len(rooms))
	for i, room := range rooms {
		var weights setting.Weights
		_ = json.Unmarshal(room.GradeWeights, &weights)
		scores := map[uuid.UUID]float64{}
		for _, studentID := range rosters[room.ID] {
			key := rosterKey{room.ID, studentID}
			if snapshotted(room.GradesSnapshotAt) {
				if final, ok := finals[key]; ok {
					scores[studentID] = final
				}
				continue
			}
			scores[studentID] = grade(classroom.Member{ID: studentID}, sums[key], weights, threshold).FinalScore
		}
		out[i] = ClassroomScores{ClassroomID: room.ID, ClassID: room.ClassID, SubjectCode: room.SubjectCode, Scores: scores}
	}
	return out, nil
}
