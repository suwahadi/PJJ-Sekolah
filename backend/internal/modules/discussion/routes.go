package discussion

import "pjj/internal/platform/httpx"

func (h *Handler) Routes(r *httpx.Router) {
	r.Handle("GET /classrooms/{id}/threads", h.threads)
	r.Handle("POST /classrooms/{id}/threads", h.createThread)
	r.Handle("GET /threads/{id}", h.thread)
	r.Handle("PUT /threads/{id}/pin", h.pinThread)
	r.Handle("DELETE /threads/{id}", h.deleteThread)
	r.Handle("GET /threads/{id}/posts", h.posts)
	r.Handle("POST /threads/{id}/posts", h.createPost)
	r.Handle("PUT /posts/{id}/pin", h.pinPost)
	r.Handle("DELETE /posts/{id}", h.deletePost)
}
