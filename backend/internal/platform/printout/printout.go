package printout

import (
	"context"
	"strconv"
	"strings"
	"time"

	"pjj/internal/platform/i18n"
	"pjj/internal/platform/pdf"
)

type Branding struct {
	Letterhead    pdf.Letterhead
	PrincipalName string
	PrincipalNIP  string
	Location      *time.Location
}

type Source interface {
	Branding(ctx context.Context) Branding
}

func (b Branding) local(t time.Time) time.Time {
	if b.Location == nil {
		return t
	}
	return t.In(b.Location)
}

func Date(t time.Time) string {
	months := strings.Split(i18n.T("common.month_names", nil), "|")
	month := t.Month().String()
	if len(months) == 12 {
		month = months[t.Month()-1]
	}
	return strconv.Itoa(t.Day()) + " " + month + " " + strconv.Itoa(t.Year())
}

func Month(t time.Time) string {
	months := strings.Split(i18n.T("common.month_names", nil), "|")
	month := t.Month().String()
	if len(months) == 12 {
		month = months[t.Month()-1]
	}
	return month + " " + strconv.Itoa(t.Year())
}

func Number(value *float64) string {
	if value == nil {
		return "-"
	}
	return strings.Replace(strconv.FormatFloat(*value, 'f', 2, 64), ".", ",", 1)
}

func Start(b Branding, orientation pdf.Orientation, now time.Time) *pdf.Document {
	doc := pdf.New(orientation)
	doc.SetFooter(i18n.T("printout.printed", map[string]any{"date": Date(b.local(now))}))
	doc.DrawLetterhead(b.Letterhead)
	return doc
}

func Sign(doc *pdf.Document, b Branding, now time.Time, size float64) {
	if b.PrincipalName == "" {
		return
	}
	lines := []string{b.PrincipalName}
	if b.PrincipalNIP != "" {
		lines = append(lines, i18n.T("printout.nip", map[string]any{"nip": b.PrincipalNIP}))
	}
	doc.Signature(Date(b.local(now)), i18n.T("printout.principal", nil), lines, size)
}
