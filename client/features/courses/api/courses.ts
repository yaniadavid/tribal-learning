import { request } from './client'
import type { Course, CreateCourseRequest, CreateMaterialRequest, CreateModuleRequest, UpdateCourseRequest, UpdateMaterialRequest, UpdateModuleRequest } from '../types'

function normalizeCourse(course: Course): Course {
  return {
    ...course,
    editors: course.editors ?? [],
    modules: (course.modules ?? []).map(module => ({
      ...module,
      materials: module.materials ?? [],
    })),
  }
}

async function courseList(path: string, token: string) {
  const courses = await request<Course[] | null>(path, {}, token)
  return (courses ?? []).map(normalizeCourse)
}

export const coursesApi = {
  list: (token: string) => courseList('/api/v1/courses', token),
  listEnrolled: (token: string) => courseList('/api/v1/courses/enrolled', token),
  get: async (id: string, token: string) => normalizeCourse(await request<Course>(`/api/v1/courses/${id}`, {}, token)),
  create: (payload: CreateCourseRequest, token: string) => request<Course>('/api/v1/courses', { method: 'POST', body: JSON.stringify(payload) }, token),
  update: (id: string, payload: UpdateCourseRequest, token: string) => request<Course>(`/api/v1/courses/${id}`, { method: 'PATCH', body: JSON.stringify(payload) }, token),
  createModule: (courseId: string, payload: CreateModuleRequest, token: string) => request<Course['modules'][number]>(`/api/v1/courses/${courseId}/modules`, { method: 'POST', body: JSON.stringify(payload) }, token),
  updateModule: (courseId: string, moduleId: string, payload: UpdateModuleRequest, token: string) => request<Course['modules'][number]>(`/api/v1/courses/${courseId}/modules/${moduleId}`, { method: 'PATCH', body: JSON.stringify(payload) }, token),
  deleteModule: (courseId: string, moduleId: string, token: string) => request<void>(`/api/v1/courses/${courseId}/modules/${moduleId}`, { method: 'DELETE' }, token),
  createMaterial: (courseId: string, moduleId: string, payload: CreateMaterialRequest, token: string) => request<Course['modules'][number]['materials'][number]>(`/api/v1/courses/${courseId}/modules/${moduleId}/materials`, { method: 'POST', body: JSON.stringify(payload) }, token),
  updateMaterial: (courseId: string, moduleId: string, materialId: string, payload: UpdateMaterialRequest, token: string) => request<Course['modules'][number]['materials'][number]>(`/api/v1/courses/${courseId}/modules/${moduleId}/materials/${materialId}`, { method: 'PATCH', body: JSON.stringify(payload) }, token),
  deleteMaterial: (courseId: string, moduleId: string, materialId: string, token: string) => request<void>(`/api/v1/courses/${courseId}/modules/${moduleId}/materials/${materialId}`, { method: 'DELETE' }, token),
  selfEnroll: (courseId: string, token: string) => request<void>(`/api/v1/courses/${courseId}/self-enrollment`, { method: 'POST' }, token),
}
