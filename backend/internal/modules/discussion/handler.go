package discussion

import (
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

func (h *Handler) threads(w http.ResponseWriter, r *http.Request) error {
	classroomID, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	page, err := httpx.PageParams(r)
	if err != nil {
		return err
	}
	pinned, err := httpx.QueryOptionalBool(r, "pinned")
	if err != nil {
		return err
	}
	threads, err := h.service.Threads(r.Context(), httpx.Actor(r), classroomID, pinned, page)
	if err != nil {
		return err
	}
	out := make([]threadResponse, len(threads))
	for i, thread := range threads {
		out[i] = toThread(thread)
	}
	return httpx.Paginate(w, out, page, func(item threadResponse) uuid.UUID { return item.ID })
}

func (h *Handler) createThread(w http.ResponseWriter, r *http.Request) error {
	classroomID, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req threadRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	thread, err := h.service.CreateThread(r.Context(), httpx.Actor(r), classroomID, ThreadInput(req))
	if err != nil {
		return err
	}
	return httpx.Created(w, toThread(thread))
}

func (h *Handler) thread(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	thread, err := h.service.Thread(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toThread(thread))
}

func (h *Handler) pinThread(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req pinRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	thread, err := h.service.PinThread(r.Context(), httpx.Actor(r), id, req.Pinned)
	if err != nil {
		return err
	}
	return httpx.OK(w, toThread(thread))
}

func (h *Handler) deleteThread(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	if err := h.service.DeleteThread(r.Context(), httpx.Actor(r), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) posts(w http.ResponseWriter, r *http.Request) error {
	threadID, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	page, err := httpx.PageParams(r)
	if err != nil {
		return err
	}
	pinned, err := httpx.QueryOptionalBool(r, "pinned")
	if err != nil {
		return err
	}
	posts, err := h.service.Posts(r.Context(), httpx.Actor(r), threadID, pinned, page)
	if err != nil {
		return err
	}
	out := make([]postResponse, len(posts))
	for i, post := range posts {
		out[i] = toPost(post)
	}
	return httpx.Paginate(w, out, page, func(item postResponse) uuid.UUID { return item.ID })
}

func (h *Handler) createPost(w http.ResponseWriter, r *http.Request) error {
	threadID, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req postRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	post, err := h.service.CreatePost(r.Context(), httpx.Actor(r), threadID, req.Body)
	if err != nil {
		return err
	}
	return httpx.Created(w, toPost(post))
}

func (h *Handler) pinPost(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req pinRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	post, err := h.service.PinPost(r.Context(), httpx.Actor(r), id, req.Pinned)
	if err != nil {
		return err
	}
	return httpx.OK(w, toPost(post))
}

func (h *Handler) deletePost(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	if err := h.service.DeletePost(r.Context(), httpx.Actor(r), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}
