export type CourseEditor = {
  userId: string
  role: 'administrator' | 'engineer_manager'
}

export type CourseMaterial = {
  id: string
  moduleId: string
  title: string
  kind: string
  url: string
  position: number
}

export type CourseModule = {
  id: string
  courseId: string
  title: string
  position: number
  materials: CourseMaterial[]
}

export type Course = {
  id: string
  title: string
  description: string
  ownerId: string
  availableForEnrollment: boolean
  editors: CourseEditor[]
  modules: CourseModule[]
  createdAt: string
  updatedAt: string
}

export type CreateCourseRequest = {
  title: string
  description: string
  ownerId?: string
  availableForEnrollment: boolean
}

export type UpdateCourseRequest = Partial<Pick<CreateCourseRequest, 'title' | 'description' | 'availableForEnrollment'>>

export type CreateModuleRequest = { title: string; position: number }
export type UpdateModuleRequest = Partial<CreateModuleRequest>
export type CreateMaterialRequest = { title: string; kind: string; url: string; position: number }
export type UpdateMaterialRequest = Partial<CreateMaterialRequest>