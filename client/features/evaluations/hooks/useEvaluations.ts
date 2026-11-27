'use client'

import { useCallback, useEffect, useState } from 'react'
import { evaluationsApi } from '../api/evaluations'
import type { DeveloperQuiz, Quiz, QuizAttempt, QuizSummary } from '../types'

export function useCourseQuizzes(courseId: string | undefined, token: string | null) {
  const [quizzes, setQuizzes] = useState<QuizSummary[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<Error | null>(null)

  const refresh = useCallback(async () => {
    if (!courseId || !token) return
    setLoading(true)
    setError(null)
    try {
      setQuizzes(await evaluationsApi.listAvailable(courseId, token))
    } catch (cause) {
      setError(cause as Error)
      setQuizzes([])
    } finally {
      setLoading(false)
    }
  }, [courseId, token])

  useEffect(() => {
    void refresh()
  }, [refresh])

  return { quizzes, loading, error, refresh }
}

export function useQuizAttemptData(quizId: string | undefined, token: string | null) {
  const [quiz, setQuiz] = useState<DeveloperQuiz | null>(null)
  const [attempts, setAttempts] = useState<QuizAttempt[]>([])
  const [bestScore, setBestScore] = useState(0)
  const [remainingAttempts, setRemainingAttempts] = useState(0)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<Error | null>(null)

  const refresh = useCallback(async () => {
    if (!quizId || !token) return
    setLoading(true)
    setError(null)
    try {
      const [quizResponse, attemptsResponse, bestResponse, remainingResponse] = await Promise.all([
        evaluationsApi.getForDeveloper(quizId, token),
        evaluationsApi.listAttempts(quizId, token),
        evaluationsApi.bestScore(quizId, token),
        evaluationsApi.remainingAttempts(quizId, token),
      ])
      setQuiz(quizResponse)
      setAttempts(attemptsResponse)
      setBestScore(bestResponse.bestScore)
      setRemainingAttempts(remainingResponse.remainingAttempts)
    } catch (cause) {
      setError(cause as Error)
    } finally {
      setLoading(false)
    }
  }, [quizId, token])

  useEffect(() => {
    void refresh()
  }, [refresh])

  return { quiz, attempts, bestScore, remainingAttempts, loading, error, refresh }
}

export function useManagedQuizzes(courseId: string | undefined, token: string | null) {
  const [quizzes, setQuizzes] = useState<Quiz[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<Error | null>(null)

  const refresh = useCallback(async () => {
    if (!courseId || !token) return
    setLoading(true)
    setError(null)
    try {
      setQuizzes(await evaluationsApi.listManaged(courseId, token))
    } catch (cause) {
      setError(cause as Error)
      setQuizzes([])
    } finally {
      setLoading(false)
    }
  }, [courseId, token])

  useEffect(() => {
    void refresh()
  }, [refresh])

  return { quizzes, loading, error, refresh, setQuizzes }
}
