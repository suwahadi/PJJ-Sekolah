package academic

import (
	"pjj/internal/platform/access"
	"pjj/internal/platform/httpx"
)

func (h *Handler) Routes(r *httpx.Router) {
	admin := httpx.Roles(access.RoleAdmin)
	r.Handle("GET /admin/academic-years", h.listYears, admin)
	r.Handle("POST /admin/academic-years", h.createYear, admin)
	r.Handle("PUT /admin/academic-years/{id}", h.updateYear, admin)
	r.Handle("DELETE /admin/academic-years/{id}", h.deleteYear, admin)
	r.Handle("GET /admin/semesters", h.listSemesters, admin)
	r.Handle("POST /admin/semesters", h.createSemester, admin)
	r.Handle("PUT /admin/semesters/{id}", h.updateSemester, admin)
	r.Handle("DELETE /admin/semesters/{id}", h.deleteSemester, admin)
	r.Handle("POST /admin/semesters/{id}/activate", h.activateSemester, admin)
	r.Handle("GET /semesters/active", h.activeSemester)
	majors := h.majors()
	r.Handle("GET /admin/majors", majors.listHandler, admin)
	r.Handle("POST /admin/majors", majors.createHandler, admin)
	r.Handle("PUT /admin/majors/{id}", majors.updateHandler, admin)
	r.Handle("DELETE /admin/majors/{id}", majors.deleteHandler, admin)
	subjects := h.subjects()
	r.Handle("GET /subjects", subjects.listHandler, httpx.Roles(access.RoleAdmin, access.RoleTeacher))
	r.Handle("POST /admin/subjects", subjects.createHandler, admin)
	r.Handle("PUT /admin/subjects/{id}", subjects.updateHandler, admin)
	r.Handle("DELETE /admin/subjects/{id}", subjects.deleteHandler, admin)
	r.Handle("GET /admin/classes", h.listClasses, admin)
	r.Handle("POST /admin/classes", h.createClass, admin)
	r.Handle("GET /admin/classes/{id}", h.getClass, admin)
	r.Handle("PUT /admin/classes/{id}", h.updateClass, admin)
	r.Handle("DELETE /admin/classes/{id}", h.deleteClass, admin)
	r.Handle("PUT /admin/classes/{id}/homeroom", h.setHomeroom, admin)
}
