'use client'

import { useCallback, useEffect, useState } from 'react'
import { metricsApi } from '../api/metrics'
import type { CourseDeveloperPerformance, CourseMetrics, DeveloperMetrics } from '../types'

export function useDeveloperMetrics(token: string | null) {
  const [metrics, setMetrics] = useState<DeveloperMetrics | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<Error | null>(null)

  const refresh = useCallback(async () => {
    if (!token) return
    setLoading(true)
    setError(null)
    try {
      setMetrics(await metricsApi.developerMe(token))
    } catch (cause) {
      setError(cause as Error)
      setMetrics(null)
    } finally {
      setLoading(false)
    }
  }, [token])

  useEffect(() => {
    void refresh()
  }, [refresh])

  return { metrics, loading, error, refresh }
}

export function useCourseMetrics(courseId: string | undefined, token: string | null) {
  const [metrics, setMetrics] = useState<CourseMetrics | null>(null)
  const [performance, setPerformance] = useState<CourseDeveloperPerformance | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<Error | null>(null)

  const refresh = useCallback(async () => {
    if (!courseId || !token) return
    setLoading(true)
    setError(null)
    try {
      const [courseMetrics, developerPerformance] = await Promise.all([
        metricsApi.course(courseId, token),
        metricsApi.courseDevelopers(courseId, token),
      ])
      setMetrics(courseMetrics)
      setPerformance(developerPerformance)
    } catch (cause) {
      setError(cause as Error)
      setMetrics(null)
      setPerformance(null)
    } finally {
      setLoading(false)
    }
  }, [courseId, token])

  useEffect(() => {
    void refresh()
  }, [refresh])

  return { metrics, performance, loading, error, refresh }
}
