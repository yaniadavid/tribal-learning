package inbound

import (
	"context"

	"tribal-learning/backend/internal/domain/metrics"
)

type MetricsUseCase interface {
	DeveloperMetrics(context.Context, string, []string, string) (metrics.DeveloperMetrics, error)
	DeveloperCourseMetrics(context.Context, string, []string, string, string) (metrics.DeveloperCourseMetric, error)
	CourseMetrics(context.Context, string, []string, string) (metrics.CourseMetrics, error)
	CourseDeveloperPerformance(context.Context, string, []string, string) (metrics.CourseDeveloperPerformance, error)
	CompleteMaterial(context.Context, string, []string, string, string) error
}
