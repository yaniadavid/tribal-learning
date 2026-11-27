export type QuizMetric = {
  quizId: string
  quizName: string
  attempts: number
  bestScore: number | null
  averageScore: number | null
}

export type DeveloperCourseMetric = {
  courseId: string
  courseTitle: string
  enrolledAt: string
  progressAvailable: boolean
  progress: number | null
  quizAttempts: number
  completedMaterialIds: string[]
  quizzes: QuizMetric[]
}

export type DeveloperMetrics = {
  developerId: string
  enrolledCoursesCount: number
  totalQuizAttempts: number
  courses: DeveloperCourseMetric[]
}

export type CourseQuizMetric = {
  quizId: string
  quizName: string
  attempts: number
  averageScore: number | null
  averageBestScore: number | null
}

export type CourseMetrics = {
  courseId: string
  courseTitle: string
  totalEnrolled: number
  quizCount: number
  totalAttempts: number
  averageBestScore: number | null
  progressAvailable: boolean
  averageProgress: number | null
  quizzes: CourseQuizMetric[]
}

export type DeveloperPerformanceMetric = {
  developerId: string
  progressAvailable: boolean
  progress: number | null
  quizAttempts: number
  averageBestScore: number | null
  quizzes: QuizMetric[]
}

export type CourseDeveloperPerformance = {
  courseId: string
  courseTitle: string
  totalEnrolled: number
  developers: DeveloperPerformanceMetric[]
}
