import { request } from '@/features/courses/api/client'
import type {
  AnswerOption,
  CreateAnswerOptionRequest,
  CreateQuestionRequest,
  CreateQuizRequest,
  DeveloperQuiz,
  Quiz,
  QuizAttempt,
  QuizQuestion,
  QuizSummary,
  SubmitQuizRequest,
  UpdateAnswerOptionRequest,
  UpdateQuestionRequest,
  UpdateQuizRequest,
} from '../types'

const listOrEmpty = <T>(value: T[] | null | undefined) => value ?? []

function normalizeQuiz<T extends Quiz | DeveloperQuiz>(quiz: T): T {
  return {
    ...quiz,
    questions: (quiz.questions ?? []).map(question => ({
      ...question,
      options: question.options ?? [],
    })),
  } as T
}

export const evaluationsApi = {
  createQuiz: (courseId: string, moduleId: string, payload: CreateQuizRequest, token: string) =>
    request<Quiz>(`/api/v1/courses/${courseId}/modules/${moduleId}/quizzes`, { method: 'POST', body: JSON.stringify(payload) }, token).then(normalizeQuiz),
  listAvailable: (courseId: string, token: string) => request<QuizSummary[] | null>(`/api/v1/courses/${courseId}/quizzes`, {}, token).then(listOrEmpty),
  listManaged: (courseId: string, token: string) => request<Quiz[] | null>(`/api/v1/courses/${courseId}/managed-quizzes`, {}, token).then(quizzes => listOrEmpty(quizzes).map(normalizeQuiz)),
  getAdmin: (quizId: string, token: string) => request<Quiz>(`/api/v1/quizzes/${quizId}`, {}, token).then(normalizeQuiz),
  updateQuiz: (quizId: string, payload: UpdateQuizRequest, token: string) =>
    request<Quiz>(`/api/v1/quizzes/${quizId}`, { method: 'PATCH', body: JSON.stringify(payload) }, token),
  deleteQuiz: (quizId: string, token: string) => request<void>(`/api/v1/quizzes/${quizId}`, { method: 'DELETE' }, token),
  createQuestion: (quizId: string, payload: CreateQuestionRequest, token: string) =>
    request<QuizQuestion>(`/api/v1/quizzes/${quizId}/questions`, { method: 'POST', body: JSON.stringify(payload) }, token),
  updateQuestion: (quizId: string, questionId: string, payload: UpdateQuestionRequest, token: string) =>
    request<QuizQuestion>(`/api/v1/quizzes/${quizId}/questions/${questionId}`, { method: 'PATCH', body: JSON.stringify(payload) }, token),
  deleteQuestion: (quizId: string, questionId: string, token: string) =>
    request<void>(`/api/v1/quizzes/${quizId}/questions/${questionId}`, { method: 'DELETE' }, token),
  createOption: (quizId: string, questionId: string, payload: CreateAnswerOptionRequest, token: string) =>
    request<AnswerOption>(`/api/v1/quizzes/${quizId}/questions/${questionId}/options`, { method: 'POST', body: JSON.stringify(payload) }, token),
  updateOption: (quizId: string, questionId: string, optionId: string, payload: UpdateAnswerOptionRequest, token: string) =>
    request<AnswerOption>(`/api/v1/quizzes/${quizId}/questions/${questionId}/options/${optionId}`, { method: 'PATCH', body: JSON.stringify(payload) }, token),
  deleteOption: (quizId: string, questionId: string, optionId: string, token: string) =>
    request<void>(`/api/v1/quizzes/${quizId}/questions/${questionId}/options/${optionId}`, { method: 'DELETE' }, token),
  getForDeveloper: (quizId: string, token: string) => request<DeveloperQuiz>(`/api/v1/quizzes/${quizId}/resolve`, {}, token).then(normalizeQuiz),
  submitAttempt: (quizId: string, payload: SubmitQuizRequest, token: string) =>
    request<QuizAttempt>(`/api/v1/quizzes/${quizId}/attempts`, { method: 'POST', body: JSON.stringify(payload) }, token),
  listAttempts: (quizId: string, token: string) => request<QuizAttempt[] | null>(`/api/v1/quizzes/${quizId}/attempts`, {}, token).then(listOrEmpty),
  bestScore: (quizId: string, token: string) => request<{ bestScore: number }>(`/api/v1/quizzes/${quizId}/best-score`, {}, token),
  remainingAttempts: (quizId: string, token: string) => request<{ remainingAttempts: number }>(`/api/v1/quizzes/${quizId}/remaining-attempts`, {}, token),
}
