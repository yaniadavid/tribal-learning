package inbound

import "context"

type HealthStatus struct {
	Status   string
	Checks   map[string]string
	Revision string
}

type HealthUseCase interface {
	Check(ctx context.Context) HealthStatus
}
