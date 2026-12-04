package academic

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

func (h *Handler) listYears(w http.ResponseWriter, r *http.Request) error {
	years, err := h.service.Years(r.Context())
	if err != nil {
		return err
	}
	return httpx.OK(w, mapSlice(years, toYear))
}

func decodeYear(r *http.Request) (YearInput, error) {
	var req yearRequest
	if err := httpx.Decode(r, &req); err != nil {
		return YearInput{}, err
	}
	start, end, err := parseRange(req.StartsOn, req.EndsOn)
	if err != nil {
		return YearInput{}, err
	}
	return YearInput{Name: req.Name, StartsOn: start, EndsOn: end}, nil
}

func (h *Handler) createYear(w http.ResponseWriter, r *http.Request) error {
	in, err := decodeYear(r)
	if err != nil {
		return err
	}
	year, err := h.service.CreateYear(r.Context(), in)
	if err != nil {
		return err
	}
	return httpx.Created(w, toYear(year))
}

func (h *Handler) updateYear(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	in, err := decodeYear(r)
	if err != nil {
		return err
	}
	year, err := h.service.UpdateYear(r.Context(), id, in)
	if err != nil {
		return err
	}
	return httpx.OK(w, toYear(year))
}

func (h *Handler) deleteYear(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	if err := h.service.DeleteYear(r.Context(), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) listSemesters(w http.ResponseWriter, r *http.Request) error {
	yearID, err := httpx.QueryID(r, "academic_year_id")
	if err != nil {
		return err
	}
	semesters, err := h.service.Semesters(r.Context(), yearID)
	if err != nil {
		return err
	}
	return httpx.OK(w, mapSlice(semesters, toSemester))
}

func (h *Handler) activeSemester(w http.ResponseWriter, r *http.Request) error {
	semester, err := h.service.ActiveSemester(r.Context())
	if err != nil {
		return err
	}
	return httpx.OK(w, toSemester(semester))
}

func decodeSemester(r *http.Request) (SemesterInput, error) {
	var req semesterRequest
	if err := httpx.Decode(r, &req); err != nil {
		return SemesterInput{}, err
	}
	start, end, err := parseRange(req.StartsOn, req.EndsOn)
	if err != nil {
		return SemesterInput{}, err
	}
	return SemesterInput{AcademicYearID: req.AcademicYearID, Term: req.Term, StartsOn: start, EndsOn: end}, nil
}

func (h *Handler) createSemester(w http.ResponseWriter, r *http.Request) error {
	in, err := decodeSemester(r)
	if err != nil {
		return err
	}
	semester, err := h.service.CreateSemester(r.Context(), in)
	if err != nil {
		return err
	}
	return httpx.Created(w, toSemester(semester))
}

func (h *Handler) updateSemester(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req struct {
		StartsOn string `json:"starts_on"`
		EndsOn   string `json:"ends_on"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	start, end, err := parseRange(req.StartsOn, req.EndsOn)
	if err != nil {
		return err
	}
	semester, err := h.service.UpdateSemester(r.Context(), id, SemesterInput{StartsOn: start, EndsOn: end})
	if err != nil {
		return err
	}
	return httpx.OK(w, toSemester(semester))
}

func (h *Handler) deleteSemester(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	if err := h.service.DeleteSemester(r.Context(), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) activateSemester(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	semester, err := h.service.ActivateSemester(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toSemester(semester))
}

type catalogOps struct {
	list   func(r *http.Request) ([]Catalog, error)
	create func(r *http.Request, in CatalogInput) (Catalog, error)
	update func(r *http.Request, id uuid.UUID, in CatalogInput) (Catalog, error)
	remove func(r *http.Request, id uuid.UUID) error
}

func (ops catalogOps) listHandler(w http.ResponseWriter, r *http.Request) error {
	items, err := ops.list(r)
	if err != nil {
		return err
	}
	return httpx.OK(w, mapSlice(items, toCatalog))
}

func (ops catalogOps) createHandler(w http.ResponseWriter, r *http.Request) error {
	var req catalogRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	item, err := ops.create(r, CatalogInput(req))
	if err != nil {
		return err
	}
	return httpx.Created(w, toCatalog(item))
}

func (ops catalogOps) updateHandler(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req catalogRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	item, err := ops.update(r, id, CatalogInput(req))
	if err != nil {
		return err
	}
	return httpx.OK(w, toCatalog(item))
}

func (ops catalogOps) deleteHandler(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	if err := ops.remove(r, id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) majors() catalogOps {
	return catalogOps{
		list:   func(r *http.Request) ([]Catalog, error) { return h.service.Majors(r.Context()) },
		create: func(r *http.Request, in CatalogInput) (Catalog, error) { return h.service.CreateMajor(r.Context(), in) },
		update: func(r *http.Request, id uuid.UUID, in CatalogInput) (Catalog, error) {
			return h.service.UpdateMajor(r.Context(), id, in)
		},
		remove: func(r *http.Request, id uuid.UUID) error { return h.service.DeleteMajor(r.Context(), id) },
	}
}

func (h *Handler) subjects() catalogOps {
	return catalogOps{
		list: func(r *http.Request) ([]Catalog, error) { return h.service.Subjects(r.Context()) },
		create: func(r *http.Request, in CatalogInput) (Catalog, error) {
			return h.service.CreateSubject(r.Context(), in)
		},
		update: func(r *http.Request, id uuid.UUID, in CatalogInput) (Catalog, error) {
			return h.service.UpdateSubject(r.Context(), id, in)
		},
		remove: func(r *http.Request, id uuid.UUID) error { return h.service.DeleteSubject(r.Context(), id) },
	}
}

func (h *Handler) listClasses(w http.ResponseWriter, r *http.Request) error {
	yearID, err := httpx.QueryID(r, "academic_year_id")
	if err != nil {
		return err
	}
	classes, err := h.service.Classes(r.Context(), yearID)
	if err != nil {
		return err
	}
	return httpx.OK(w, mapSlice(classes, toClass))
}

func (h *Handler) getClass(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	class, err := h.service.Class(r.Context(), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toClass(class))
}

func (h *Handler) createClass(w http.ResponseWriter, r *http.Request) error {
	var req classRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	class, err := h.service.CreateClass(r.Context(), ClassInput(req))
	if err != nil {
		return err
	}
	return httpx.Created(w, toClass(class))
}

func (h *Handler) updateClass(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req classRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	class, err := h.service.UpdateClass(r.Context(), id, ClassInput(req))
	if err != nil {
		return err
	}
	return httpx.OK(w, toClass(class))
}

func (h *Handler) deleteClass(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	if err := h.service.DeleteClass(r.Context(), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) setHomeroom(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req homeroomRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	class, err := h.service.SetHomeroom(r.Context(), httpx.Actor(r), id, req.TeacherID)
	if err != nil {
		return err
	}
	return httpx.OK(w, toClass(class))
}
