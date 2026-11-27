export type AnswerOption = {
  id: string
  questionId: string
  text: string
  position: number
  isCorrect: boolean
}

export type QuizQuestion = {
  id: string
  quizId: string
  text: string
  position: number
  points: number
  options: AnswerOption[]
}

export type Quiz = {
  id: string
  courseId: string
  moduleId: string
  name: string
  description: string
  maxAttempts: number
  questions: QuizQuestion[]
  createdAt?: string
  updatedAt?: string
}

export type DeveloperAnswerOption = Omit<AnswerOption, 'isCorrect'>

export type DeveloperQuizQuestion = Omit<QuizQuestion, 'options'> & {
  options: DeveloperAnswerOption[]
}

export type DeveloperQuiz = Omit<Quiz, 'questions' | 'createdAt' | 'updatedAt'> & {
  questions: DeveloperQuizQuestion[]
}

export type QuizSummary = {
  id: string
  courseId: string
  moduleId: string
  name: string
  description: string
  maxAttempts: number
  attemptsUsed: number
  remainingAttempts: number
  bestScore: number
  questionCount: number
  availableForAttempt: boolean
}

export type AttemptAnswer = {
  id: string
  attemptId: string
  questionId: string
  answerOptionId: string
  isCorrect: boolean
  pointsAwarded: number
}

export type QuizAttempt = {
  id: string
  quizId: string
  developerId: string
  attemptNumber: number
  score: number
  earnedPoints: number
  totalPoints: number
  answers: AttemptAnswer[]
  submittedAt: string
}

export type CreateQuizRequest = {
  name: string
  description: string
  maxAttempts: number
}

export type UpdateQuizRequest = Partial<CreateQuizRequest>
export type CreateQuestionRequest = { text: string; position: number; points: number }
export type UpdateQuestionRequest = Partial<CreateQuestionRequest>
export type CreateAnswerOptionRequest = { text: string; position: number; isCorrect: boolean }
export type UpdateAnswerOptionRequest = Partial<CreateAnswerOptionRequest>

export type SubmitQuizRequest = {
  answers: { questionId: string; answerOptionId: string }[]
}
