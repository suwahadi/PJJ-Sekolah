package report

import (
	"context"
	"io"
	"strconv"

	"pjj/internal/modules/academic"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/user"
	"pjj/internal/platform/i18n"
	"pjj/internal/platform/pdf"
	"pjj/internal/platform/printout"
	"pjj/internal/platform/sheet"
)

const (
	tableFontSize = 8.5
	cardColumns   = 2
	cardRows      = 5
	cardGap       = 10.0
	cardPadding   = 10.0
)

func label(code string) string {
	return i18n.T(labelPrefix+code, nil)
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func genderCode(gender *string) string {
	if gender == nil {
		return ""
	}
	return label("gender_" + *gender)
}

func percent(value *float64) any {
	if value == nil {
		return ""
	}
	return *value
}

func (r AttendanceRecap) title() string {
	if r.Scope.SubjectName != "" {
		return i18n.T("report.export.attendance_subject_title", map[string]any{"class": r.Scope.ClassName, "subject": r.Scope.SubjectName})
	}
	return i18n.T("report.export.attendance_title", map[string]any{"class": r.Scope.ClassName})
}

func (s *Service) WriteAttendance(ctx context.Context, w io.Writer, recap AttendanceRecap, format string) error {
	header := []string{label("number"), label("nisn"), label("name"), label("gender"), label("present"), label("excused"), label("sick"), label("absent"), label("rate")}
	if format == FormatXLSX {
		rows := [][]any{{recap.title()}, {printout.Month(recap.Month), label("sessions"), recap.Sessions}, {}, toAny(header)}
		for i, row := range recap.Rows {
			rows = append(rows, []any{i + 1, deref(row.NISN), row.FullName, genderCode(row.Gender), row.Present, row.Excused, row.Sick, row.Absent, percent(recap.Rate(row))})
		}
		return sheet.WriteValues(w, rows)
	}
	branding := s.printouts.Branding(ctx)
	now := s.clock.Now()
	doc := printout.Start(branding, pdf.Portrait, now)
	doc.Paragraph(12, true, pdf.Center, recap.title())
	doc.Paragraph(9, false, pdf.Center, printout.Month(recap.Month))
	doc.Move(4)
	doc.KeyValues(9, 110, [][2]string{{label("sessions"), strconv.Itoa(recap.Sessions)}})
	doc.Move(6)
	rows := make([][]string, len(recap.Rows))
	for i, row := range recap.Rows {
		rows[i] = []string{strconv.Itoa(i + 1), deref(row.NISN), row.FullName, genderCode(row.Gender), strconv.Itoa(row.Present), strconv.Itoa(row.Excused),
			strconv.Itoa(row.Sick), strconv.Itoa(row.Absent), printout.Number(recap.Rate(row))}
	}
	doc.Table([]pdf.Column{
		{Title: header[0], Width: 3, Align: pdf.Right}, {Title: header[1], Width: 9}, {Title: header[2], Width: 21},
		{Title: header[3], Width: 3, Align: pdf.Center}, {Title: header[4], Width: 6, Align: pdf.Right},
		{Title: header[5], Width: 6, Align: pdf.Right}, {Title: header[6], Width: 6, Align: pdf.Right},
		{Title: header[7], Width: 6, Align: pdf.Right}, {Title: header[8], Width: 8, Align: pdf.Right},
	}, rows, tableFontSize)
	printout.Sign(doc, branding, now, tableFontSize)
	return doc.Write(w)
}

func (s *Service) WriteLoginCards(ctx context.Context, w io.Writer, class academic.Class, cards []user.Credential) error {
	doc := pdf.New(pdf.Portrait)
	app := s.settings.String(ctx, setting.KeyAppName)
	school := s.settings.String(ctx, setting.KeySchoolName)
	origin := s.loginOrigin(ctx)
	width := (doc.ContentWidth() - cardGap*(cardColumns-1)) / cardColumns
	height := (doc.Bottom() - doc.Margin() - cardGap*(cardRows-1)) / cardRows
	perPage := cardColumns * cardRows
	for i, card := range cards {
		if i > 0 && i%perPage == 0 {
			doc.AddPage()
		}
		slot := i % perPage
		x := doc.Margin() + float64(slot%cardColumns)*(width+cardGap)
		y := doc.Margin() + float64(slot/cardColumns)*(height+cardGap)
		drawCard(doc, x, y, width, height, cardLines(app, school, class.Name, origin, card))
	}
	return doc.Write(w)
}

type cardLine struct {
	text string
	size float64
	bold bool
}

func cardLines(app, school, className, origin string, card user.Credential) []cardLine {
	password := label("password_changed")
	if card.InitialPassword != nil {
		password = *card.InitialPassword
	}
	return []cardLine{
		{text: app, size: 11, bold: true},
		{text: school, size: 8},
		{text: card.FullName, size: 10, bold: true},
		{text: label("class") + ": " + className, size: 9},
		{text: label("username") + ": " + deref(card.NISN), size: 9},
		{text: label("password") + ": " + password, size: 9, bold: card.InitialPassword != nil},
		{text: origin, size: 8},
	}
}

func drawCard(doc *pdf.Document, x, y, width, height float64, lines []cardLine) {
	doc.Rect(x, y, width, height, 0.75)
	inner := width - 2*cardPadding
	cursor := y + cardPadding
	for _, line := range lines {
		if line.text == "" {
			continue
		}
		doc.Text(x+cardPadding, cursor, line.size, line.bold, doc.Fit(line.text, line.size, line.bold, inner))
		cursor += line.size * 1.6
	}
}

func toAny(values []string) []any {
	out := make([]any, len(values))
	for i, value := range values {
		out[i] = value
	}
	return out
}
