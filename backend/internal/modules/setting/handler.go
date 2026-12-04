package setting

import (
	"net/http"

	"pjj/internal/platform/fault"
	"pjj/internal/platform/httpx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) public(w http.ResponseWriter, r *http.Request) error {
	return httpx.OK(w, h.service.Public(r.Context()))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	groups := h.service.Groups(r.Context())
	out := make([]settingGroupResponse, 0, len(groups))
	for _, group := range GroupOrder() {
		out = append(out, toGroup(group, groups[group]))
	}
	return httpx.OK(w, out)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) error {
	var req updateGroupRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	if len(req.Values) == 0 {
		return fault.New(fault.Invalid, fault.CodeValidation).WithField("values", fault.CodeRequired)
	}
	group := r.PathValue("group")
	if err := h.service.UpdateGroup(r.Context(), httpx.Actor(r), group, req.Values); err != nil {
		return err
	}
	return httpx.OK(w, toGroup(group, h.service.Groups(r.Context())[group]))
}
