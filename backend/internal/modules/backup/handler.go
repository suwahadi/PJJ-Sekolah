package backup

import (
	"io"
	"net/http"

	"github.com/google/uuid"

	"pjj/internal/platform/httpx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.PageParams(r)
	if err != nil {
		return err
	}
	items, err := h.service.List(r.Context(), page)
	if err != nil {
		return err
	}
	out := make([]backupResponse, len(items))
	for i, item := range items {
		out[i] = toBackup(item)
	}
	return httpx.Paginate(w, out, page, func(b backupResponse) uuid.UUID { return b.ID })
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	created, err := h.service.Create(r.Context(), httpx.Actor(r))
	if err != nil {
		return err
	}
	return httpx.Accepted(w, toBackup(created))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	b, err := h.service.Get(r.Context(), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toBackup(b))
}

func (h *Handler) download(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	export, err := h.service.Open(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	defer export.Close()
	b := export.Backup
	if export.Incremental {
		return httpx.StreamBody(w, *b.FileName, func(out io.Writer) error {
			return h.service.WriteFull(r.Context(), export, out)
		})
	}
	modified := b.CreatedAt
	if b.FinishedAt != nil {
		modified = *b.FinishedAt
	}
	return httpx.StreamFile(w, r, *b.FileName, modified, export.File)
}

func (h *Handler) restore(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req restoreRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	b, err := h.service.RequestRestore(r.Context(), httpx.Actor(r), id, req.Password)
	if err != nil {
		return err
	}
	return httpx.Accepted(w, toBackup(b))
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request) error {
	status, err := h.service.Status(r.Context())
	if err != nil {
		return err
	}
	return httpx.OK(w, toStatus(status))
}
