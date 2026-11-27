'use client'

import { Bar, Pie } from '@ant-design/charts'
import type { CourseQuizMetric } from '../types'

export type ProgressBucket = { status: string; count: number }

export function ProgressDonut({ data }: { data: ProgressBucket[] }) {
  return <Pie
    data={data}
    angleField="count"
    colorField="status"
    color={['#dce7e3', '#4aa597', '#155f56']}
    innerRadius={0.7}
    radius={0.94}
    height={250}
    legend={false}
    label={false}
    animation={false}
  />
}

export function GradeBars({ quizzes }: { quizzes: CourseQuizMetric[] }) {
  const data = quizzes.filter(quiz => quiz.averageBestScore != null).map(quiz => ({ quiz: quiz.quizName, score: Math.round(quiz.averageBestScore ?? 0) }))
  return <Bar
    data={data}
    xField="score"
    yField="quiz"
    color="#238574"
    height={Math.max(240, data.length * 46)}
    animation={false}
  />
}
