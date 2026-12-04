package classroom

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/setting"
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

func (r *Repository) List(ctx context.Context, semesterID uuid.UUID, filter Filter) ([]Assignment, error) {
	rows, err := r.db.Q(ctx).ListTeachingAssignments(ctx, query.ListTeachingAssignmentsParams{
		SemesterID: semesterID, ClassID: filter.ClassID, TeacherID: filter.TeacherID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Assignment, len(rows))
	for i, row := range rows {
		out[i] = assignmentFromRow(row)
	}
	return out, nil
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (Assignment, error) {
	row, err := r.db.Q(ctx).GetTeachingAssignment(ctx, id)
	if err != nil {
		return Assignment{}, database.MapError(err)
	}
	return assignmentFromRow(query.ListTeachingAssignmentsRow(row)), nil
}

func (r *Repository) Create(ctx context.Context, in AssignmentInput, weights setting.Weights) (uuid.UUID, error) {
	raw, err := json.Marshal(weights)
	if err != nil {
		return uuid.Nil, err
	}
	row, err := r.db.Q(ctx).CreateTeachingAssignment(ctx, query.CreateTeachingAssignmentParams{
		SemesterID: in.SemesterID, ClassID: in.ClassID, SubjectID: in.SubjectID, TeacherID: in.TeacherID, GradeWeights: raw,
	})
	if _, unique := database.UniqueConstraint(err); unique {
		return uuid.Nil, errAssignmentTaken
	}
	if err != nil {
		return uuid.Nil, database.MapError(err)
	}
	return row.ID, nil
}

func (r *Repository) InsertIfAbsent(ctx context.Context, semesterID, classID uuid.UUID, source query.Classroom) (bool, error) {
	affected, err := r.db.Q(ctx).InsertTeachingAssignmentIfAbsent(ctx, query.InsertTeachingAssignmentIfAbsentParams{
		SemesterID: semesterID, ClassID: classID, SubjectID: source.SubjectID, TeacherID: source.TeacherID,
		GradeWeights: source.GradeWeights,
	})
	return affected > 0, err
}

func (r *Repository) SemesterRows(ctx context.Context, semesterID uuid.UUID) ([]query.Classroom, error) {
	return r.db.Q(ctx).ListSemesterAssignmentsRaw(ctx, semesterID)
}

func (r *Repository) SetTeacher(ctx context.Context, id, teacherID uuid.UUID, at time.Time) error {
	_, err := r.db.Q(ctx).UpdateTeachingAssignmentTeacher(ctx, query.UpdateTeachingAssignmentTeacherParams{
		ID: id, TeacherID: teacherID, UpdatedAt: at,
	})
	return database.MapError(err)
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	affected, err := r.db.Q(ctx).DeleteTeachingAssignment(ctx, id)
	if err != nil {
		return database.MapError(err)
	}
	if affected == 0 {
		return fault.ErrNotFound
	}
	return nil
}
