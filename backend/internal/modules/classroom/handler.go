package classroom

import (
	"net/http"

	"pjj/internal/platform/httpx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	var filter Filter
	var err error
	if filter.SemesterID, err = httpx.QueryID(r, "semester_id"); err != nil {
		return err
	}
	if filter.ClassID, err = httpx.QueryID(r, "class_id"); err != nil {
		return err
	}
	if filter.TeacherID, err = httpx.QueryID(r, "teacher_id"); err != nil {
		return err
	}
	items, err := h.service.List(r.Context(), filter)
	if err != nil {
		return err
	}
	out := make([]assignmentResponse, len(items))
	for i, item := range items {
		out[i] = toAssignment(item)
	}
	return httpx.OK(w, out)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	var req assignmentRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	created, err := h.service.Create(r.Context(), AssignmentInput(req))
	if err != nil {
		return err
	}
	return httpx.Created(w, toAssignment(created))
}

func (h *Handler) changeTeacher(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req teacherRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	updated, err := h.service.ChangeTeacher(r.Context(), id, req.TeacherID)
	if err != nil {
		return err
	}
	return httpx.OK(w, toAssignment(updated))
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	if err := h.service.Delete(r.Context(), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) copyAssignments(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req copyRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	in := CopyInput{SourceSemesterID: req.SourceSemesterID, PromoteStudents: req.PromoteStudents}
	for _, entry := range req.ClassMap {
		in.ClassMap = append(in.ClassMap, ClassMapping(entry))
	}
	result, err := h.service.CopyAssignments(r.Context(), id, in)
	if err != nil {
		return err
	}
	return httpx.OK(w, copyResponse(result))
}

func (h *Handler) mine(w http.ResponseWriter, r *http.Request) error {
	semesterID, err := httpx.QueryID(r, "semester_id")
	if err != nil {
		return err
	}
	items, err := h.service.Classrooms(r.Context(), httpx.Actor(r), semesterID)
	if err != nil {
		return err
	}
	out := make([]assignmentResponse, len(items))
	for i, item := range items {
		out[i] = toAssignment(item)
	}
	return httpx.OK(w, out)
}

func (h *Handler) detail(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	membership, err := h.service.Access(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	return httpx.OK(w, toClassroom(membership))
}

func (h *Handler) members(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	membership, students, err := h.service.Members(r.Context(), httpx.Actor(r), id)
	if err != nil {
		return err
	}
	out := membersResponse{
		Teacher:  memberResponse{ID: membership.Classroom.TeacherID, FullName: membership.Classroom.TeacherName},
		Students: make([]memberResponse, len(students)),
	}
	for i, student := range students {
		out.Students[i] = memberResponse{ID: student.ID, FullName: student.FullName}
		if membership.CanManage() {
			out.Students[i].NISN = student.NISN
		}
	}
	return httpx.OK(w, out)
}
