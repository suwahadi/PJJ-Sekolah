package questionbank

import (
	"net/http"

	"github.com/google/uuid"

	"pjj/internal/platform/config"
	"pjj/internal/platform/httpx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func filterFrom(r *http.Request) Filter {
	return Filter{
		Difficulty: httpx.QueryString(r, "difficulty"), Type: httpx.QueryString(r, "type"),
		Tag: httpx.QueryString(r, "tag"), Search: httpx.QueryString(r, "search"),
	}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	subjectID, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	page, err := httpx.PageParams(r)
	if err != nil {
		return err
	}
	questions, err := h.service.List(r.Context(), httpx.Actor(r), subjectID, filterFrom(r), page)
	if err != nil {
		return err
	}
	out := make([]questionResponse, len(questions))
	for i, question := range questions {
		out[i] = toQuestion(question)
	}
	return httpx.Paginate(w, out, page, func(item questionResponse) uuid.UUID { return *item.ID })
}

func (h *Handler) tags(w http.ResponseWriter, r *http.Request) error {
	subjectID, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	tags, err := h.service.Tags(r.Context(), httpx.Actor(r), subjectID)
	if err != nil {
		return err
	}
	return httpx.OK(w, tagsOrEmpty(tags))
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	subjectID, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req questionRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	created, err := h.service.Create(r.Context(), httpx.Actor(r), subjectID, req.input())
	if err != nil {
		return err
	}
	return httpx.Created(w, toQuestion(created))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	question, err := h.service.Get(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toQuestion(question))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req questionRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	updated, err := h.service.Update(r.Context(), httpx.Actor(r), id, req.input())
	if err != nil {
		return err
	}
	return httpx.OK(w, toQuestion(updated))
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	if err := h.service.Delete(r.Context(), httpx.Actor(r), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) importText(w http.ResponseWriter, r *http.Request) error {
	subjectID, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req importRequest
	if err := httpx.DecodeLimited(r, &req, config.MaxImportTextBytes); err != nil {
		return err
	}
	result, err := h.service.Import(r.Context(), httpx.Actor(r), subjectID, req.Text, req.Commit)
	if err != nil {
		return err
	}
	return httpx.OK(w, toImport(result))
}

const importFileField = "file"

func sheetFormat(r *http.Request) string {
	if raw := httpx.QueryString(r, "format"); raw != nil && *raw == FormatCSV {
		return FormatCSV
	}
	return FormatXLSX
}

func (h *Handler) template(w http.ResponseWriter, r *http.Request) error {
	subjectID, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	file, err := h.service.Template(r.Context(), httpx.Actor(r), subjectID, sheetFormat(r))
	if err != nil {
		return err
	}
	return httpx.Download(w, file.ContentType, file.FileName, file.Body)
}

func (h *Handler) importFile(w http.ResponseWriter, r *http.Request) error {
	subjectID, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	commit := false
	if raw := httpx.QueryString(r, "commit"); raw != nil {
		commit = *raw == "true"
	}
	_, data, err := httpx.ReadFormFile(r, importFileField, config.MaxImportBodyBytes)
	if err != nil {
		return err
	}
	result, err := h.service.ImportSheet(r.Context(), httpx.Actor(r), subjectID, data, commit)
	if err != nil {
		return err
	}
	return httpx.OK(w, toImport(result))
}

func (h *Handler) export(w http.ResponseWriter, r *http.Request) error {
	subjectID, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	file, err := h.service.Export(r.Context(), httpx.Actor(r), subjectID, filterFrom(r), sheetFormat(r))
	if err != nil {
		return err
	}
	return httpx.Download(w, file.ContentType, file.FileName, file.Body)
}
