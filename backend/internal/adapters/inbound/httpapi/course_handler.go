package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"tribal-learning/backend/internal/domain/course"
	"tribal-learning/backend/internal/domain/shared"
	"tribal-learning/backend/internal/platform/auth"
	"tribal-learning/backend/internal/ports/inbound"
)

type courseHandler struct{ courses inbound.CourseUseCase }

func newCourseHandler(courses inbound.CourseUseCase) *courseHandler {
	return &courseHandler{courses: courses}
}
func (h *courseHandler) list(w http.ResponseWriter, r *http.Request) {
	result, err := h.courses.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
func (h *courseHandler) listEnrolled(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	result, err := h.courses.ListEnrolled(r.Context(), claims.Roles, claims.Subject)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
func (h *courseHandler) get(w http.ResponseWriter, r *http.Request) {
	result, err := h.courses.Get(r.Context(), r.PathValue("courseID"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
func (h *courseHandler) create(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	var input course.CreateCourse
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, shared.NewError(shared.ErrorKindValidation, "invalid request body", err))
		return
	}
	result, err := h.courses.Create(r.Context(), claims.Subject, claims.Roles, input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}
func (h *courseHandler) update(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	var input course.UpdateCourse
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, shared.NewError(shared.ErrorKindValidation, "invalid request body", err))
		return
	}
	result, err := h.courses.Update(r.Context(), claims.Subject, claims.Roles, r.PathValue("courseID"), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
func (h *courseHandler) addEditor(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	var input course.Editor
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, shared.NewError(shared.ErrorKindValidation, "invalid request body", err))
		return
	}
	err := h.courses.AddEditor(r.Context(), claims.Subject, claims.Roles, r.PathValue("courseID"), input)
	if err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *courseHandler) removeEditor(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	err := h.courses.RemoveEditor(r.Context(), claims.Subject, claims.Roles, r.PathValue("courseID"), r.PathValue("userID"))
	if err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *courseHandler) createModule(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	var input course.CreateModule
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, shared.NewError(shared.ErrorKindValidation, "invalid request body", err))
		return
	}
	result, err := h.courses.CreateModule(r.Context(), claims.Subject, claims.Roles, r.PathValue("courseID"), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}
func (h *courseHandler) updateModule(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	var input course.UpdateModule
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, shared.NewError(shared.ErrorKindValidation, "invalid request body", err))
		return
	}
	result, err := h.courses.UpdateModule(r.Context(), claims.Subject, claims.Roles, r.PathValue("courseID"), r.PathValue("moduleID"), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
func (h *courseHandler) createMaterial(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	var input course.CreateMaterial
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, shared.NewError(shared.ErrorKindValidation, "invalid request body", err))
		return
	}
	result, err := h.courses.CreateMaterial(r.Context(), claims.Subject, claims.Roles, r.PathValue("moduleID"), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *courseHandler) deleteModule(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	if err := h.courses.DeleteModule(r.Context(), claims.Subject, claims.Roles, r.PathValue("courseID"), r.PathValue("moduleID")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *courseHandler) deleteMaterial(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	if err := h.courses.DeleteMaterial(r.Context(), claims.Subject, claims.Roles, r.PathValue("moduleID"), r.PathValue("materialID")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *courseHandler) updateMaterial(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	var input course.UpdateMaterial
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, shared.NewError(shared.ErrorKindValidation, "invalid request body", err))
		return
	}
	result, err := h.courses.UpdateMaterial(r.Context(), claims.Subject, claims.Roles, r.PathValue("moduleID"), r.PathValue("materialID"), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
func (h *courseHandler) enroll(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	var input struct {
		DeveloperID string `json:"developerId"`
	}
	if err := decodeJSON(r, &input); err != nil || strings.TrimSpace(input.DeveloperID) == "" {
		writeError(w, shared.NewError(shared.ErrorKindValidation, "developerId is required", nil))
		return
	}
	err := h.courses.EnrollDeveloper(r.Context(), claims.Subject, claims.Roles, r.PathValue("courseID"), input.DeveloperID)
	if err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *courseHandler) selfEnroll(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	if err := h.courses.SelfEnroll(r.Context(), claims.Roles, r.PathValue("courseID"), claims.Subject); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func requestClaims(r *http.Request) auth.Claims {
	claims, _ := auth.ClaimsFromRequest(r)
	return claims
}
func decodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}
func courseErrorKind(err error) shared.ErrorKind {
	switch {
	case errors.Is(err, course.ErrInvalidCourse), errors.Is(err, course.ErrInvalidModule), errors.Is(err, course.ErrInvalidMaterial):
		return shared.ErrorKindValidation
	case errors.Is(err, course.ErrForbidden), errors.Is(err, course.ErrOwnerCannotEnroll):
		return shared.ErrorKindForbidden
	case errors.Is(err, course.ErrNotFound):
		return shared.ErrorKindNotFound
	case errors.Is(err, course.ErrAlreadyEnrolled):
		return shared.ErrorKindConflict
	case errors.Is(err, course.ErrNotAvailable):
		return shared.ErrorKindValidation
	default:
		return shared.ErrorKindInternal
	}
}
