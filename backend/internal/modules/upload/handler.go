package upload

import (
	"errors"
	"io"
	"net/http"
	"time"

	"pjj/internal/platform/config"
	"pjj/internal/platform/httpx"
)

const fileField = "file"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func extendUploadDeadline(w http.ResponseWriter) {
	controller := http.NewResponseController(w)
	deadline := time.Now().Add(config.UploadReadTimeout)
	_ = controller.SetReadDeadline(deadline)
	_ = controller.SetWriteDeadline(deadline)
}

func (h *Handler) upload(w http.ResponseWriter, r *http.Request) error {
	extendUploadDeadline(w)
	r.Body = http.MaxBytesReader(w, r.Body, config.MaxUploadBodyBytes)
	reader, err := r.MultipartReader()
	if err != nil {
		return errFileRequired
	}
	purpose := r.URL.Query().Get("purpose")
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return errFileRequired
		}
		if err != nil {
			return errFileRequired
		}
		if part.FormName() != fileField {
			_ = part.Close()
			continue
		}
		file, err := h.service.Upload(r.Context(), httpx.Actor(r), purpose, part.FileName(), part)
		_ = part.Close()
		if err != nil {
			return err
		}
		return httpx.Created(w, ToResponse(file))
	}
}

func (h *Handler) download(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	url, err := h.service.DownloadURL(r.Context(), httpx.Actor(r), id, httpx.QueryBool(r, "inline"))
	if err != nil {
		return err
	}
	http.Redirect(w, r, url, http.StatusFound)
	return nil
}
