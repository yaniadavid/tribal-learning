package httpapi

import (
	"errors"
	"net/http"

	"tribal-learning/backend/internal/domain/metrics"
	"tribal-learning/backend/internal/domain/shared"
	"tribal-learning/backend/internal/ports/inbound"
)

type metricsHandler struct{ metrics inbound.MetricsUseCase }

func newMetricsHandler(metrics inbound.MetricsUseCase) *metricsHandler {
	return &metricsHandler{metrics: metrics}
}

func (h *metricsHandler) developerMe(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	result, err := h.metrics.DeveloperMetrics(r.Context(), claims.Subject, claims.Roles, claims.Subject)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *metricsHandler) developer(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	result, err := h.metrics.DeveloperMetrics(r.Context(), claims.Subject, claims.Roles, r.PathValue("developerID"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *metricsHandler) developerCourse(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	result, err := h.metrics.DeveloperCourseMetrics(r.Context(), claims.Subject, claims.Roles, r.PathValue("developerID"), r.PathValue("courseID"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *metricsHandler) course(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	result, err := h.metrics.CourseMetrics(r.Context(), claims.Subject, claims.Roles, r.PathValue("courseID"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *metricsHandler) courseDevelopers(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	result, err := h.metrics.CourseDeveloperPerformance(r.Context(), claims.Subject, claims.Roles, r.PathValue("courseID"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *metricsHandler) completeMaterial(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	if err := h.metrics.CompleteMaterial(r.Context(), claims.Subject, claims.Roles, r.PathValue("courseID"), r.PathValue("materialID")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func metricsErrorKind(err error) shared.ErrorKind {
	switch {
	case errors.Is(err, metrics.ErrForbidden), errors.Is(err, metrics.ErrNotEnrolled):
		return shared.ErrorKindForbidden
	case errors.Is(err, metrics.ErrNotFound):
		return shared.ErrorKindNotFound
	default:
		return shared.ErrorKindInternal
	}
}
