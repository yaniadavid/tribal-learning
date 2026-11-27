import { request } from '@/features/courses/api/client'
import type { CourseDeveloperPerformance, CourseMetrics, DeveloperCourseMetric, DeveloperMetrics } from '../types'

function normalizeDeveloperCourseMetric(metric: DeveloperCourseMetric): DeveloperCourseMetric {
  return { ...metric, quizzes: metric.quizzes ?? [], completedMaterialIds: metric.completedMaterialIds ?? [] }
}

function normalizeDeveloperMetrics(metrics: DeveloperMetrics): DeveloperMetrics {
  return {
    ...metrics,
    courses: (metrics.courses ?? []).map(normalizeDeveloperCourseMetric),
  }
}

function normalizeCourseMetrics(metrics: CourseMetrics): CourseMetrics {
  return { ...metrics, quizzes: metrics.quizzes ?? [] }
}

function normalizeCourseDeveloperPerformance(performance: CourseDeveloperPerformance): CourseDeveloperPerformance {
  return { ...performance, developers: (performance.developers ?? []).map(developer => ({ ...developer, quizzes: developer.quizzes ?? [] })) }
}

export const metricsApi = {
  developerMe: (token: string) => request<DeveloperMetrics>('/api/v1/metrics/developers/me', {}, token).then(normalizeDeveloperMetrics),
  developer: (developerId: string, token: string) => request<DeveloperMetrics>(`/api/v1/metrics/developers/${developerId}`, {}, token).then(normalizeDeveloperMetrics),
  developerCourse: (developerId: string, courseId: string, token: string) =>
    request<DeveloperCourseMetric>(`/api/v1/metrics/developers/${developerId}/courses/${courseId}`, {}, token).then(normalizeDeveloperCourseMetric),
  course: (courseId: string, token: string) => request<CourseMetrics>(`/api/v1/metrics/courses/${courseId}`, {}, token).then(normalizeCourseMetrics),
  courseDevelopers: (courseId: string, token: string) =>
    request<CourseDeveloperPerformance>(`/api/v1/metrics/courses/${courseId}/developers`, {}, token).then(normalizeCourseDeveloperPerformance),
  completeMaterial: (courseId: string, materialId: string, token: string) =>
    request<void>(`/api/v1/courses/${courseId}/materials/${materialId}/completion`, { method: 'PUT' }, token),
}
