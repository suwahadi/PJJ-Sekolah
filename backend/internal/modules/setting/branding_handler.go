package setting

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"pjj/internal/platform/config"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/httpx"
)

type BrandingHandler struct {
	branding *Branding
}

func NewBrandingHandler(branding *Branding) *BrandingHandler {
	return &BrandingHandler{branding: branding}
}

func (h *BrandingHandler) Routes(r *httpx.Router) {
	r.Handle("GET /manifest.webmanifest", h.manifest, httpx.Public())
	r.Handle("GET /branding/icons/{file}", h.icon, httpx.Public())
}

func (h *BrandingHandler) manifest(w http.ResponseWriter, r *http.Request) error {
	body, err := json.Marshal(h.branding.Manifest(r.Context()))
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", config.ManifestContentType)
	w.Header().Set("Cache-Control", "no-cache")
	_, err = w.Write(body)
	return err
}

func (h *BrandingHandler) icon(w http.ResponseWriter, r *http.Request) error {
	raw, ok := strings.CutSuffix(r.PathValue("file"), config.BrandingIconSuffix)
	size, err := strconv.Atoi(raw)
	if !ok || err != nil {
		return fault.ErrNotFound
	}
	icon, err := h.branding.Icon(r.Context(), size)
	if err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", icon.ETag)
	if r.Header.Get("If-None-Match") == icon.ETag {
		w.WriteHeader(http.StatusNotModified)
		return nil
	}
	w.Header().Set("Content-Type", config.IconContentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(icon.Data)))
	_, err = w.Write(icon.Data)
	return err
}
