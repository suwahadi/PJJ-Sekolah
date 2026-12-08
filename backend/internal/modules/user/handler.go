package user

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"pjj/internal/platform/access"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/httpx"
)

const importFileField = "file"

var (
	errImportFileRequired = fault.New(fault.Invalid, "import.file_required")
	errImportTooLarge     = fault.New(fault.Invalid, "request.body_too_large")
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func filterFrom(r *http.Request) (Filter, error) {
	classID, err := httpx.QueryID(r, "class_id")
	if err != nil {
		return Filter{}, err
	}
	filter := Filter{Search: httpx.QueryString(r, "q"), ClassID: classID}
	if raw := httpx.QueryString(r, "is_active"); raw != nil {
		active, err := strconv.ParseBool(*raw)
		if err != nil {
			return Filter{}, fault.New(fault.Invalid, "request.invalid_query")
		}
		filter.IsActive = &active
	}
	return filter, nil
}

func (h *Handler) paginate(w http.ResponseWriter, r *http.Request, list func(Filter, database.Page) ([]User, error)) error {
	filter, err := filterFrom(r)
	if err != nil {
		return err
	}
	page, err := httpx.PageParams(r)
	if err != nil {
		return err
	}
	users, err := list(filter, page)
	if err != nil {
		return err
	}
	out := make([]userResponse, len(users))
	for i, u := range users {
		out[i] = toUser(u)
	}
	return httpx.Paginate(w, out, page, func(item userResponse) uuid.UUID { return item.ID })
}

func (h *Handler) list(role access.Role) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		return h.paginate(w, r, func(filter Filter, page database.Page) ([]User, error) {
			return h.service.List(r.Context(), role, filter, page)
		})
	}
}

func (h *Handler) get(role access.Role) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		id, err := httpx.PathID(r, "id")
		if err != nil {
			return err
		}
		found, err := h.service.Get(r.Context(), role, id)
		if err != nil {
			return err
		}
		return httpx.OK(w, toUser(found))
	}
}

func decodeProfile(r *http.Request, role access.Role) (ProfileInput, error) {
	if role == access.RoleStudent {
		var req studentRequest
		if err := httpx.Decode(r, &req); err != nil {
			return ProfileInput{}, err
		}
		return ProfileInput{Identifier: req.NISN, FullName: req.FullName, Gender: req.Gender, Email: req.Email, ClassID: req.ClassID}, nil
	}
	var req teacherRequest
	if err := httpx.Decode(r, &req); err != nil {
		return ProfileInput{}, err
	}
	return ProfileInput{Identifier: req.NIP, FullName: req.FullName, Gender: req.Gender, Email: req.Email}, nil
}

func (h *Handler) create(role access.Role) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		in, err := decodeProfile(r, role)
		if err != nil {
			return err
		}
		created, err := h.service.Create(r.Context(), httpx.Actor(r), role, in)
		if err != nil {
			return err
		}
		return httpx.Created(w, createdResponse{User: toUser(created.User), InitialPassword: created.InitialPassword})
	}
}

func (h *Handler) update(role access.Role) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		id, err := httpx.PathID(r, "id")
		if err != nil {
			return err
		}
		in, err := decodeProfile(r, role)
		if err != nil {
			return err
		}
		updated, err := h.service.Update(r.Context(), httpx.Actor(r), role, id, in)
		if err != nil {
			return err
		}
		return httpx.OK(w, toUser(updated))
	}
}

func (h *Handler) setStatus(role access.Role) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		id, err := httpx.PathID(r, "id")
		if err != nil {
			return err
		}
		var req statusRequest
		if err := httpx.Decode(r, &req); err != nil {
			return err
		}
		updated, err := h.service.SetActive(r.Context(), httpx.Actor(r), role, id, req.IsActive)
		if err != nil {
			return err
		}
		return httpx.OK(w, toUser(updated))
	}
}

func (h *Handler) moveStudent(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req classRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	updated, err := h.service.MoveStudent(r.Context(), httpx.Actor(r), id, req.ClassID)
	if err != nil {
		return err
	}
	return httpx.OK(w, toUser(updated))
}

func (h *Handler) resetPassword(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	password, err := h.service.ResetPassword(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, passwordResponse{TemporaryPassword: password})
}

func (h *Handler) homeroomStudents(w http.ResponseWriter, r *http.Request) error {
	return h.paginate(w, r, func(filter Filter, page database.Page) ([]User, error) {
		return h.service.HomeroomStudents(r.Context(), httpx.Actor(r), filter, page)
	})
}

func (h *Handler) homeroomResetPassword(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	password, err := h.service.HomeroomResetPassword(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, passwordResponse{TemporaryPassword: password})
}

func readImportFile(r *http.Request) (string, []byte, error) {
	r.Body = http.MaxBytesReader(nil, r.Body, config.MaxImportBodyBytes)
	reader, err := r.MultipartReader()
	if err != nil {
		return "", nil, errImportFileRequired
	}
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return "", nil, errImportFileRequired
		}
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				return "", nil, errImportTooLarge
			}
			return "", nil, errImportFileRequired
		}
		if part.FormName() != importFileField {
			_ = part.Close()
			continue
		}
		data, err := io.ReadAll(part)
		_ = part.Close()
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				return "", nil, errImportTooLarge
			}
			return "", nil, errImportFileRequired
		}
		return part.FileName(), data, nil
	}
}

func (h *Handler) previewImport(w http.ResponseWriter, r *http.Request) error {
	fileName, data, err := readImportFile(r)
	if err != nil {
		return err
	}
	job, err := h.service.PreviewImport(r.Context(), httpx.Actor(r), r.PathValue("entity"), fileName, data)
	if err != nil {
		return err
	}
	return httpx.Created(w, toImport(job))
}

func (h *Handler) getImport(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	job, err := h.service.Import(r.Context(), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toImport(job))
}

func (h *Handler) commitImport(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	job, err := h.service.CommitImport(r.Context(), id)
	if err != nil {
		return err
	}
	return httpx.Accepted(w, toImport(job))
}

func (h *Handler) importTemplate(w http.ResponseWriter, r *http.Request) error {
	format := FormatXLSX
	if raw := httpx.QueryString(r, "format"); raw != nil && *raw == FormatCSV {
		format = FormatCSV
	}
	template, err := h.service.ImportTemplate(r.PathValue("entity"), format)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", template.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+template.FileName+`"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(template.Body)))
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(template.Body)
	return err
}
