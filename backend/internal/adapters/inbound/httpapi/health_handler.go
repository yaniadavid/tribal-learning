package httpapi

import (
	"net/http"

	"tribal-learning/backend/internal/ports/inbound"
)

type healthHandler struct {
	health inbound.HealthUseCase
}

func newHealthHandler(health inbound.HealthUseCase) *healthHandler {
	return &healthHandler{health: health}
}

func (h *healthHandler) check(w http.ResponseWriter, r *http.Request) {
	status := h.health.Check(r.Context())
	statusCode := http.StatusOK
	if status.Status != "ok" {
		statusCode = http.StatusServiceUnavailable
	}

	writeJSON(w, statusCode, status)
}
