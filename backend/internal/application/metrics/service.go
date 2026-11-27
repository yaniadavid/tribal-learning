package metrics

import (
	"context"
	"errors"

	"tribal-learning/backend/internal/domain/course"
	metricsdomain "tribal-learning/backend/internal/domain/metrics"
	"tribal-learning/backend/internal/ports/outbound"
)

type Service struct {
	courses outbound.CourseRepository
	metrics outbound.MetricsRepository
}

func NewService(courses outbound.CourseRepository, metrics outbound.MetricsRepository) *Service {
	return &Service{courses: courses, metrics: metrics}
}

func (s *Service) canViewCourse(ctx context.Context, actorID string, roles []string, courseID string) error {
	item, err := s.courses.Get(ctx, courseID)
	if err != nil {
		if errors.Is(err, course.ErrNotFound) {
			return metricsdomain.ErrNotFound
		}
		return err
	}
	if !course.HasRole(roles, "administrator") && !item.IsAssociated(actorID) {
		return metricsdomain.ErrForbidden
	}
	return nil
}

func (s *Service) DeveloperMetrics(ctx context.Context, actorID string, roles []string, developerID string) (metricsdomain.DeveloperMetrics, error) {
	if actorID != developerID && !course.HasRole(roles, "administrator") {
		return metricsdomain.DeveloperMetrics{}, metricsdomain.ErrForbidden
	}
	if actorID == developerID && !course.HasRole(roles, "developer") && !course.HasRole(roles, "administrator") {
		return metricsdomain.DeveloperMetrics{}, metricsdomain.ErrForbidden
	}
	return s.metrics.DeveloperMetrics(ctx, developerID)
}

func (s *Service) DeveloperCourseMetrics(ctx context.Context, actorID string, roles []string, developerID, courseID string) (metricsdomain.DeveloperCourseMetric, error) {
	if actorID != developerID {
		if err := s.canViewCourse(ctx, actorID, roles, courseID); err != nil {
			return metricsdomain.DeveloperCourseMetric{}, err
		}
	} else if !course.HasRole(roles, "developer") && !course.HasRole(roles, "administrator") {
		return metricsdomain.DeveloperCourseMetric{}, metricsdomain.ErrForbidden
	}
	return s.metrics.DeveloperCourseMetrics(ctx, developerID, courseID)
}

func (s *Service) CourseMetrics(ctx context.Context, actorID string, roles []string, courseID string) (metricsdomain.CourseMetrics, error) {
	if err := s.canViewCourse(ctx, actorID, roles, courseID); err != nil {
		return metricsdomain.CourseMetrics{}, err
	}
	return s.metrics.CourseMetrics(ctx, courseID)
}

func (s *Service) CourseDeveloperPerformance(ctx context.Context, actorID string, roles []string, courseID string) (metricsdomain.CourseDeveloperPerformance, error) {
	if err := s.canViewCourse(ctx, actorID, roles, courseID); err != nil {
		return metricsdomain.CourseDeveloperPerformance{}, err
	}
	return s.metrics.CourseDeveloperPerformance(ctx, courseID)
}

func (s *Service) CompleteMaterial(ctx context.Context, actorID string, roles []string, courseID, materialID string) error {
	if !course.HasRole(roles, "developer") && !course.HasRole(roles, "administrator") {
		return metricsdomain.ErrForbidden
	}
	if _, err := s.metrics.DeveloperCourseMetrics(ctx, actorID, courseID); err != nil {
		return err
	}
	return s.metrics.CompleteMaterial(ctx, actorID, courseID, materialID)
}
