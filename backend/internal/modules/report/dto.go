package report

import (
	"time"

	"github.com/google/uuid"
)

const dateLayout = "2006-01-02"

type classAttendanceResponse struct {
	ClassID   uuid.UUID `json:"class_id"`
	ClassName string    `json:"class_name"`
	Sessions  int       `json:"sessions"`
	Present   int       `json:"present"`
	Expected  int       `json:"expected"`
	Rate      *float64  `json:"rate"`
}

type classroomRefResponse struct {
	ClassroomID uuid.UUID `json:"classroom_id"`
	ClassName   string    `json:"class_name"`
	SubjectName string    `json:"subject_name"`
	TeacherName string    `json:"teacher_name"`
}

type dashboardResponse struct {
	Date            string                    `json:"date"`
	WeekStart       string                    `json:"week_start"`
	Attendance      []classAttendanceResponse `json:"attendance"`
	MissingMaterial []classroomRefResponse    `json:"missing_material"`
	ActiveQuizzes   int                       `json:"active_quizzes"`
	RunningAttempts int                       `json:"running_attempts"`
}

func toDashboard(d Dashboard) dashboardResponse {
	out := dashboardResponse{
		Date: d.Date.Format(dateLayout), WeekStart: d.WeekStart.Format(dateLayout), ActiveQuizzes: d.ActiveQuizzes,
		RunningAttempts: d.RunningAttempts, Attendance: make([]classAttendanceResponse, len(d.Attendance)),
		MissingMaterial: make([]classroomRefResponse, len(d.MissingMaterial)),
	}
	for i, a := range d.Attendance {
		out.Attendance[i] = classAttendanceResponse{
			ClassID: a.ClassID, ClassName: a.ClassName, Sessions: a.Sessions, Present: a.Present, Expected: a.Expected, Rate: a.Rate(),
		}
	}
	for i, m := range d.MissingMaterial {
		out.MissingMaterial[i] = classroomRefResponse{ClassroomID: m.ID, ClassName: m.ClassName, SubjectName: m.SubjectName, TeacherName: m.TeacherName}
	}
	return out
}

type scopeResponse struct {
	ClassID     *uuid.UUID `json:"class_id"`
	ClassroomID *uuid.UUID `json:"classroom_id"`
	ClassName   string     `json:"class_name"`
	SubjectName *string    `json:"subject_name"`
}

func toScope(s Scope) scopeResponse {
	out := scopeResponse{ClassID: s.ClassID, ClassroomID: s.ClassroomID, ClassName: s.ClassName}
	if s.SubjectName != "" {
		name := s.SubjectName
		out.SubjectName = &name
	}
	return out
}

type attendanceRowResponse struct {
	StudentID uuid.UUID `json:"student_id"`
	FullName  string    `json:"full_name"`
	NISN      *string   `json:"nisn"`
	Present   int       `json:"present"`
	Excused   int       `json:"excused"`
	Sick      int       `json:"sick"`
	Absent    int       `json:"absent"`
	Rate      *float64  `json:"rate"`
}

type attendanceRecapResponse struct {
	scopeResponse
	Month    string                  `json:"month"`
	Sessions int                     `json:"sessions"`
	Students []attendanceRowResponse `json:"students"`
}

func toAttendance(r AttendanceRecap) attendanceRecapResponse {
	out := attendanceRecapResponse{
		scopeResponse: toScope(r.Scope), Month: r.Month.Format(monthLayout), Sessions: r.Sessions,
		Students: make([]attendanceRowResponse, len(r.Rows)),
	}
	for i, row := range r.Rows {
		out.Students[i] = attendanceRowResponse{
			StudentID: row.ID, FullName: row.FullName, NISN: row.NISN, Present: row.Present, Excused: row.Excused,
			Sick: row.Sick, Absent: row.Absent, Rate: r.Rate(row),
		}
	}
	return out
}

type activityTotalsResponse struct {
	Materials   int `json:"materials"`
	Assignments int `json:"assignments"`
	Quizzes     int `json:"quizzes"`
}

type activityRowResponse struct {
	StudentID            uuid.UUID  `json:"student_id"`
	FullName             string     `json:"full_name"`
	NISN                 *string    `json:"nisn"`
	LastLoginAt          *time.Time `json:"last_login_at"`
	MaterialsOpened      int        `json:"materials_opened"`
	AssignmentsSubmitted int        `json:"assignments_submitted"`
	QuizzesTaken         int        `json:"quizzes_taken"`
}

type activityResponse struct {
	scopeResponse
	Totals   activityTotalsResponse `json:"totals"`
	Students []activityRowResponse  `json:"students"`
}

func toActivity(a Activity) activityResponse {
	out := activityResponse{
		scopeResponse: toScope(a.Scope), Totals: activityTotalsResponse(a.Totals), Students: make([]activityRowResponse, len(a.Rows)),
	}
	for i, row := range a.Rows {
		out.Students[i] = activityRowResponse{
			StudentID: row.ID, FullName: row.FullName, NISN: row.NISN, LastLoginAt: row.LastLoginAt,
			MaterialsOpened: row.MaterialsOpened, AssignmentsSubmitted: row.AssignmentsSubmitted, QuizzesTaken: row.QuizzesTaken,
		}
	}
	return out
}

type thresholdsResponse struct {
	AbsentStreak       int `json:"absent_streak"`
	PendingAssignments int `json:"pending_assignments"`
	PassingGrade       int `json:"passing_grade"`
}

type riskStudentResponse struct {
	StudentID          uuid.UUID `json:"student_id"`
	FullName           string    `json:"full_name"`
	NISN               *string   `json:"nisn"`
	AbsentStreak       int       `json:"absent_streak"`
	OverdueAssignments int       `json:"overdue_assignments"`
	LowSubjects        []string  `json:"low_subjects"`
	Reasons            []string  `json:"reasons"`
}

type riskClassResponse struct {
	ClassID   uuid.UUID             `json:"class_id"`
	ClassName string                `json:"class_name"`
	Students  []riskStudentResponse `json:"students"`
}

type atRiskResponse struct {
	Thresholds thresholdsResponse  `json:"thresholds"`
	Classes    []riskClassResponse `json:"classes"`
}

func toAtRisk(limits Thresholds, classes []RiskClass) atRiskResponse {
	out := atRiskResponse{
		Thresholds: thresholdsResponse{AbsentStreak: limits.AbsentStreak, PendingAssignments: limits.Overdue, PassingGrade: limits.Grade},
		Classes:    make([]riskClassResponse, len(classes)),
	}
	for i, class := range classes {
		students := make([]riskStudentResponse, len(class.Students))
		for j, st := range class.Students {
			low := st.LowSubjects
			if low == nil {
				low = []string{}
			}
			students[j] = riskStudentResponse{
				StudentID: st.ID, FullName: st.FullName, NISN: st.NISN, AbsentStreak: st.AbsentStreak,
				OverdueAssignments: st.Overdue, LowSubjects: low, Reasons: st.Reasons,
			}
		}
		out.Classes[i] = riskClassResponse{ClassID: class.ClassID, ClassName: class.ClassName, Students: students}
	}
	return out
}
