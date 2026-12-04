package upload

import "pjj/internal/platform/httpx"

func (h *Handler) Routes(r *httpx.Router) {
	r.Handle("POST /uploads", h.upload, httpx.Multipart())
	r.Handle("GET /files/{id}/download", h.download)
}
