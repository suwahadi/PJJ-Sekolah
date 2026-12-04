package grading

import (
	"bytes"
	"net/http"

	"pjj/internal/modules/setting"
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

func exportFormat(r *http.Request) (string, string, error) {
	raw := httpx.QueryString(r, "format")
	switch {
	case raw == nil || *raw == FormatXLSX:
		return FormatXLSX, httpx.ContentTypeXLSX, nil
	case *raw == FormatPDF:
		return FormatPDF, httpx.ContentTypePDF, nil
	}
	return "", "", errFormat
}

func fileName(code string, params map[string]any, format string) string {
	return i18n.T(code, params) + "." + format
}

func (h *Handler) recap(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	recap, err := h.service.Recap(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toRecap(recap))
}

func (h *Handler) exportRecap(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	format, contentType, err := exportFormat(r)
	if err != nil {
		return err
	}
	recap, err := h.service.Recap(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := h.service.WriteRecap(r.Context(), &buf, recap, format); err != nil {
		return err
	}
	name := fileName("grading.export.recap_file", map[string]any{"class": recap.Classroom.ClassName, "subject": recap.Classroom.SubjectCode}, format)
	return httpx.Download(w, contentType, name, buf.Bytes())
}

func (h *Handler) weights(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req setting.Weights
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	updated, err := h.service.SetWeights(r.Context(), httpx.Actor(r), id, req)
	if err != nil {
		return err
	}
	return httpx.OK(w, updated.GradeWeights)
}

func (h *Handler) ledger(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	semesterID, err := httpx.QueryID(r, "semester_id")
	if err != nil {
		return err
	}
	ledger, err := h.service.Ledger(r.Context(), httpx.Actor(r), id, semesterID)
	if err != nil {
		return err
	}
	return httpx.OK(w, toLedger(ledger))
}

func (h *Handler) exportLedger(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	semesterID, err := httpx.QueryID(r, "semester_id")
	if err != nil {
		return err
	}
	format, contentType, err := exportFormat(r)
	if err != nil {
		return err
	}
	ledger, err := h.service.Ledger(r.Context(), httpx.Actor(r), id, semesterID)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := h.service.WriteLedger(r.Context(), &buf, ledger, format); err != nil {
		return err
	}
	return httpx.Download(w, contentType, fileName("grading.export.ledger_file", map[string]any{"class": ledger.ClassName}, format), buf.Bytes())
}

func (h *Handler) lock(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	semester, err := h.service.LockSemester(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toSemester(semester))
}

func (h *Handler) unlock(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req reasonRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	semester, err := h.service.UnlockSemester(r.Context(), httpx.Actor(r), id, req.Reason)
	if err != nil {
		return err
	}
	return httpx.OK(w, toSemester(semester))
}
