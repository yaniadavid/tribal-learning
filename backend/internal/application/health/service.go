package health

import (
	"context"

	"tribal-learning/backend/internal/ports/inbound"
	"tribal-learning/backend/internal/ports/outbound"
)

type Service struct {
	db outbound.HealthDatabase
}

func NewService(db outbound.HealthDatabase) *Service {
	return &Service{db: db}
}

func (s *Service) Check(ctx context.Context) inbound.HealthStatus {
	checks := map[string]string{
		"database": "ok",
	}

	status := "ok"
	if err := s.db.Ping(ctx); err != nil {
		checks["database"] = "unavailable"
		status = "degraded"
	}

	return inbound.HealthStatus{
		Status:   status,
		Checks:   checks,
		Revision: "local",
	}
}
