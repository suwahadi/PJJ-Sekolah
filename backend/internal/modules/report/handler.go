package report

import (
	"bytes"
	"net/http"

	"pjj/internal/platform/fault"
	"pjj/internal/platform/httpx"
	"pjj/internal/platform/i18n"
)

var errFormat = fault.New(fault.Invalid, fault.CodeValidation).WithField("format", fault.CodeInvalidValue)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func scopeInput(r *http.Request) (ScopeInput, error) {
	classID, err := httpx.QueryID(r, "class_id")
	if err != nil {
		return ScopeInput{}, err
	}
	classroomID, err := httpx.QueryID(r, "classroom_id")
	if err != nil {
		return ScopeInput{}, err
	}
	return ScopeInput{ClassID: classID, ClassroomID: classroomID}, nil
}

func reportFormat(r *http.Request) (string, string, error) {
	raw := httpx.QueryString(r, "format")
	switch {
	case raw == nil || *raw == FormatJSON:
		return FormatJSON, "", nil
	case *raw == FormatXLSX:
		return FormatXLSX, httpx.ContentTypeXLSX, nil
	case *raw == FormatPDF:
		return FormatPDF, httpx.ContentTypePDF, nil
	}
	return "", "", errFormat
}

func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request) error {
	board, err := h.service.Dashboard(r.Context())
	if err != nil {
		return err
	}
	return httpx.OK(w, toDashboard(board))
}

func (h *Handler) attendance(w http.ResponseWriter, r *http.Request) error {
	in, err := scopeInput(r)
	if err != nil {
		return err
	}
	format, contentType, err := reportFormat(r)
	if err != nil {
		return err
	}
	month := ""
	if raw := httpx.QueryString(r, "month"); raw != nil {
		month = *raw
	}
	recap, err := h.service.AttendanceRecap(r.Context(), httpx.Actor(r), in, month)
	if err != nil {
		return err
	}
	if format == FormatJSON {
		return httpx.OK(w, toAttendance(recap))
	}
	var buf bytes.Buffer
	if err := h.service.WriteAttendance(r.Context(), &buf, recap, format); err != nil {
		return err
	}
	name := i18n.T("report.export.attendance_file", map[string]any{"class": recap.Scope.ClassName, "month": recap.Month.Format(monthLayout)})
	return httpx.Download(w, contentType, name+"."+format, buf.Bytes())
}

func (h *Handler) activity(w http.ResponseWriter, r *http.Request) error {
	in, err := scopeInput(r)
	if err != nil {
		return err
	}
	report, err := h.service.Activity(r.Context(), httpx.Actor(r), in)
	if err != nil {
		return err
	}
	return httpx.OK(w, toActivity(report))
}

func (h *Handler) atRisk(w http.ResponseWriter, r *http.Request) error {
	classID, err := httpx.QueryID(r, "class_id")
	if err != nil {
		return err
	}
	limits, classes, err := h.service.AtRisk(r.Context(), httpx.Actor(r), classID)
	if err != nil {
		return err
	}
	return httpx.OK(w, toAtRisk(limits, classes))
}

func (h *Handler) loginCards(w http.ResponseWriter, r *http.Request) error {
	classID, err := httpx.QueryID(r, "class_id")
	if err != nil {
		return err
	}
	class, cards, err := h.service.LoginCards(r.Context(), httpx.Actor(r), classID)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := h.service.WriteLoginCards(r.Context(), &buf, class, cards); err != nil {
		return err
	}
	name := i18n.T("report.export.login_cards_file", map[string]any{"class": class.Name})
	return httpx.Download(w, httpx.ContentTypePDF, name+"."+FormatPDF, buf.Bytes())
}
