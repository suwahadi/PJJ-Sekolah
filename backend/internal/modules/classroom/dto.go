package classroom

import (
	"github.com/google/uuid"

	"pjj/internal/modules/setting"
)

type assignmentRequest struct {
	SemesterID uuid.UUID `json:"semester_id"`
	ClassID    uuid.UUID `json:"class_id"`
	SubjectID  uuid.UUID `json:"subject_id"`
	TeacherID  uuid.UUID `json:"teacher_id"`
}

type teacherRequest struct {
	TeacherID uuid.UUID `json:"teacher_id"`
}

type classMappingRequest struct {
	FromClassID uuid.UUID `json:"from_class_id"`
	ToClassID   uuid.UUID `json:"to_class_id"`
}

type copyRequest struct {
	SourceSemesterID uuid.UUID             `json:"source_semester_id"`
	ClassMap         []classMappingRequest `json:"class_map"`
	PromoteStudents  bool                  `json:"promote_students"`
}

type assignmentResponse struct {
	ID           uuid.UUID       `json:"id"`
	SemesterID   uuid.UUID       `json:"semester_id"`
	ClassID      uuid.UUID       `json:"class_id"`
	ClassName    string          `json:"class_name"`
	GradeLevel   int             `json:"grade_level"`
	SubjectID    uuid.UUID       `json:"subject_id"`
	SubjectCode  string          `json:"subject_code"`
	SubjectName  string          `json:"subject_name"`
	TeacherID    uuid.UUID       `json:"teacher_id"`
	TeacherName  string          `json:"teacher_name"`
	GradeWeights setting.Weights `json:"grade_weights"`
}

type copyResponse struct {
	Created  int `json:"created"`
	Skipped  int `json:"skipped"`
	Promoted int `json:"promoted"`
}

func toAssignment(a Assignment) assignmentResponse {
	return assignmentResponse(a)
}

type classroomResponse struct {
	ID             uuid.UUID       `json:"id"`
	SemesterID     uuid.UUID       `json:"semester_id"`
	SemesterActive bool            `json:"semester_active"`
	ClassID        uuid.UUID       `json:"class_id"`
	ClassName      string          `json:"class_name"`
	GradeLevel     int             `json:"grade_level"`
	SubjectID      uuid.UUID       `json:"subject_id"`
	SubjectCode    string          `json:"subject_code"`
	SubjectName    string          `json:"subject_name"`
	TeacherID      uuid.UUID       `json:"teacher_id"`
	TeacherName    string          `json:"teacher_name"`
	GradeWeights   setting.Weights `json:"grade_weights"`
	CanManage      bool            `json:"can_manage"`
}

type memberResponse struct {
	ID       uuid.UUID `json:"id"`
	FullName string    `json:"full_name"`
	NISN     *string   `json:"nisn,omitempty"`
}

type membersResponse struct {
	Teacher  memberResponse   `json:"teacher"`
	Students []memberResponse `json:"students"`
}

func toClassroom(m Membership) classroomResponse {
	c := m.Classroom
	return classroomResponse{
		ID: c.ID, SemesterID: c.SemesterID, SemesterActive: c.SemesterActive, ClassID: c.ClassID, ClassName: c.ClassName,
		GradeLevel: c.GradeLevel, SubjectID: c.SubjectID, SubjectCode: c.SubjectCode, SubjectName: c.SubjectName,
		TeacherID: c.TeacherID, TeacherName: c.TeacherName, GradeWeights: c.GradeWeights, CanManage: m.CanManage(),
	}
}
