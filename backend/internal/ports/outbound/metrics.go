package outbound

import (
	"context"

	"tribal-learning/backend/internal/domain/metrics"
)

type MetricsRepository interface {
	DeveloperMetrics(context.Context, string) (metrics.DeveloperMetrics, error)
	DeveloperCourseMetrics(context.Context, string, string) (metrics.DeveloperCourseMetric, error)
	CourseMetrics(context.Context, string) (metrics.CourseMetrics, error)
	CourseDeveloperPerformance(context.Context, string) (metrics.CourseDeveloperPerformance, error)
	CompleteMaterial(context.Context, string, string, string) error
}
