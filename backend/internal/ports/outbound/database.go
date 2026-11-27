package outbound

import "context"

type HealthDatabase interface {
	Ping(ctx context.Context) error
	Close()
}
