package classroom

import (
	"encoding/json"

	"github.com/google/uuid"

	"pjj/internal/modules/setting"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

const (
	codeTeacherInvalid  = "classroom.teacher_invalid"
	codeClassMismatch   = "classroom.class_not_in_semester_year"
	codeClassMapMissing = "classroom.class_map_required"
	codeSameSemester    = "classroom.same_semester"
	codeWeights         = "classroom.weights_invalid"
)

var errAssignmentTaken = fault.New(fault.Conflict, "classroom.assignment_taken")

type Assignment struct {
	ID           uuid.UUID
	SemesterID   uuid.UUID
	ClassID      uuid.UUID
	ClassName    string
	GradeLevel   int
	SubjectID    uuid.UUID
	SubjectCode  string
	SubjectName  string
	TeacherID    uuid.UUID
	TeacherName  string
	GradeWeights setting.Weights
}

type AssignmentInput struct {
	SemesterID uuid.UUID
	ClassID    uuid.UUID
	SubjectID  uuid.UUID
	TeacherID  uuid.UUID
}

type Filter struct {
	SemesterID *uuid.UUID
	ClassID    *uuid.UUID
	TeacherID  *uuid.UUID
}

type ClassMapping struct {
	FromClassID uuid.UUID
	ToClassID   uuid.UUID
}

type CopyInput struct {
	SourceSemesterID uuid.UUID
	ClassMap         []ClassMapping
	PromoteStudents  bool
}

type CopyResult struct {
	Created  int
	Skipped  int
	Promoted int
}

func assignmentFromRow(row query.ListTeachingAssignmentsRow) Assignment {
	var weights setting.Weights
	_ = json.Unmarshal(row.GradeWeights, &weights)
	return Assignment{
		ID: row.ID, SemesterID: row.SemesterID, ClassID: row.ClassID, ClassName: row.ClassName,
		GradeLevel: int(row.GradeLevel), SubjectID: row.SubjectID, SubjectCode: row.SubjectCode,
		SubjectName: row.SubjectName, TeacherID: row.TeacherID, TeacherName: row.TeacherName, GradeWeights: weights,
	}
}

var errNotMember = fault.New(fault.NotFound, "common.not_found")

type Classroom struct {
	ID             uuid.UUID
	SemesterID     uuid.UUID
	SemesterActive bool
	ClassID        uuid.UUID
	ClassName      string
	GradeLevel     int
	SubjectID      uuid.UUID
	SubjectCode    string
	SubjectName    string
	TeacherID      uuid.UUID
	TeacherName    string
	GradeWeights   setting.Weights
}

func classroomFromAssignment(a Assignment, semesterActive bool) Classroom {
	return Classroom{
		ID: a.ID, SemesterID: a.SemesterID, SemesterActive: semesterActive, ClassID: a.ClassID, ClassName: a.ClassName,
		GradeLevel: a.GradeLevel, SubjectID: a.SubjectID, SubjectCode: a.SubjectCode, SubjectName: a.SubjectName,
		TeacherID: a.TeacherID, TeacherName: a.TeacherName, GradeWeights: a.GradeWeights,
	}
}

type Membership struct {
	Classroom Classroom
	IsAdmin   bool
	IsTeacher bool
	IsStudent bool
}

func (m Membership) CanManage() bool {
	return m.IsAdmin || m.IsTeacher
}

type Member struct {
	ID       uuid.UUID
	FullName string
	NISN     *string
	Gender   *string
}
