package grading

import (
	"context"
	"io"
	"strconv"
	"strings"

	"pjj/internal/modules/setting"
	"pjj/internal/platform/i18n"
	"pjj/internal/platform/pdf"
	"pjj/internal/platform/printout"
	"pjj/internal/platform/sheet"
)

const (
	FormatXLSX = "xlsx"
	FormatPDF  = "pdf"

	tableFontSize = 8.5
	labelPrefix   = "grading.export."
)

func label(code string) string {
	return i18n.T(labelPrefix+code, nil)
}

func cell(value *float64) any {
	if value == nil {
		return ""
	}
	return *value
}

func status(passed bool) string {
	if passed {
		return label("passed")
	}
	return label("failed")
}

func genderCode(gender *string) string {
	if gender == nil {
		return ""
	}
	return label("gender_" + *gender)
}

func weightsText(w setting.Weights) string {
	return i18n.T("grading.export.weights_value", map[string]any{"assignment": w.Assignment, "quiz": w.Quiz, "attendance": w.Attendance})
}

func (s *Service) WriteRecap(ctx context.Context, w io.Writer, recap Recap, format string) error {
	header := []string{label("number"), label("nisn"), label("name"), label("gender"), label("assignment"), label("quiz"), label("attendance"), label("final"), recap.ThresholdLabel}
	if format == FormatXLSX {
		rows := [][]any{toAny(header)}
		for i, student := range recap.Students {
			final := student.FinalScore
			rows = append(rows, []any{i + 1, deref(student.NISN), student.FullName, genderCode(student.Gender), cell(student.AssignmentAvg), cell(student.QuizAvg),
				cell(student.AttendancePct), final, status(student.Passed)})
		}
		return sheet.WriteValues(w, rows)
	}
	branding := s.printouts.Branding(ctx)
	now := s.clock.Now()
	doc := printout.Start(branding, pdf.Portrait, now)
	doc.Paragraph(12, true, pdf.Center, i18n.T("grading.export.recap_title", nil))
	doc.Move(4)
	doc.KeyValues(9, 110, [][2]string{
		{label("class"), recap.Classroom.ClassName},
		{label("subject"), recap.Classroom.SubjectName},
		{label("teacher"), recap.Classroom.TeacherName},
		{label("weights"), weightsText(recap.Weights)},
		{recap.ThresholdLabel, strconv.Itoa(recap.Threshold)},
	})
	doc.Move(6)
	rows := make([][]string, len(recap.Students))
	for i, student := range recap.Students {
		final := student.FinalScore
		rows[i] = []string{strconv.Itoa(i + 1), deref(student.NISN), student.FullName, genderCode(student.Gender), printout.Number(student.AssignmentAvg),
			printout.Number(student.QuizAvg), printout.Number(student.AttendancePct), printout.Number(&final), status(student.Passed)}
	}
	doc.Table([]pdf.Column{
		{Title: header[0], Width: 3, Align: pdf.Right}, {Title: header[1], Width: 9}, {Title: header[2], Width: 19},
		{Title: header[3], Width: 3, Align: pdf.Center}, {Title: header[4], Width: 7, Align: pdf.Right},
		{Title: header[5], Width: 7, Align: pdf.Right}, {Title: header[6], Width: 8, Align: pdf.Right},
		{Title: header[7], Width: 8, Align: pdf.Right}, {Title: header[8], Width: 10},
	}, rows, tableFontSize)
	printout.Sign(doc, branding, now, tableFontSize)
	return doc.Write(w)
}

func (s *Service) WriteLedger(ctx context.Context, w io.Writer, ledger Ledger, format string) error {
	header := []string{label("number"), label("nisn"), label("name"), label("gender")}
	for _, subject := range ledger.Subjects {
		header = append(header, subject.Code)
	}
	header = append(header, label("average"))
	if format == FormatXLSX {
		rows := [][]any{toAny(header)}
		for i, row := range ledger.Rows {
			values := []any{i + 1, deref(row.NISN), row.FullName, genderCode(row.Gender)}
			for _, score := range row.Scores {
				values = append(values, cell(score))
			}
			rows = append(rows, append(values, cell(row.Average)))
		}
		return sheet.WriteValues(w, rows)
	}
	branding := s.printouts.Branding(ctx)
	now := s.clock.Now()
	doc := printout.Start(branding, pdf.Landscape, now)
	doc.Paragraph(12, true, pdf.Center, i18n.T("grading.export.ledger_title", map[string]any{"class": ledger.ClassName}))
	doc.Paragraph(9, false, pdf.Center, ledger.SemesterLabel)
	doc.Move(6)
	columns := []pdf.Column{
		{Title: header[0], Width: 3, Align: pdf.Right}, {Title: header[1], Width: 9}, {Title: header[2], Width: 22},
		{Title: header[3], Width: 3, Align: pdf.Center},
	}
	for _, subject := range ledger.Subjects {
		columns = append(columns, pdf.Column{Title: subject.Code, Width: 6, Align: pdf.Right})
	}
	columns = append(columns, pdf.Column{Title: label("average"), Width: 7, Align: pdf.Right})
	rows := make([][]string, len(ledger.Rows))
	for i, row := range ledger.Rows {
		cells := []string{strconv.Itoa(i + 1), deref(row.NISN), row.FullName, genderCode(row.Gender)}
		for _, score := range row.Scores {
			cells = append(cells, printout.Number(score))
		}
		rows[i] = append(cells, printout.Number(row.Average))
	}
	doc.Table(columns, rows, tableFontSize)
	legend := make([]string, len(ledger.Subjects))
	for i, subject := range ledger.Subjects {
		legend[i] = subject.Code + " = " + subject.Name
	}
	if len(legend) > 0 {
		doc.Paragraph(8, false, pdf.Left, strings.Join(legend, " · "))
	}
	printout.Sign(doc, branding, now, tableFontSize)
	return doc.Write(w)
}

func toAny(values []string) []any {
	out := make([]any, len(values))
	for i, value := range values {
		out[i] = value
	}
	return out
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
