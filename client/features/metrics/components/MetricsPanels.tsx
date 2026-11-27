'use client'

import dynamic from 'next/dynamic'
import { Card, Col, ConfigProvider, Empty, Progress, Row, Skeleton, Statistic, Table, Tag, Typography } from 'antd'
import esES from 'antd/locale/es_ES'
import type { ReactNode } from 'react'
import { useCourseMetrics, useDeveloperMetrics } from '../hooks/useMetrics'
import type { CourseQuizMetric, DeveloperPerformanceMetric, QuizMetric } from '../types'

const ProgressDonut = dynamic(() => import('./DashboardCharts').then(module => module.ProgressDonut), { ssr: false })
const GradeBars = dynamic(() => import('./DashboardCharts').then(module => module.GradeBars), { ssr: false })

const theme = { token: { colorPrimary: '#176e61', colorInfo: '#176e61', borderRadius: 14, colorText: '#18352f', colorBorderSecondary: '#e5ede8', fontFamily: 'inherit' } }
const number = (value: number) => new Intl.NumberFormat('es-GT').format(value)
const percent = (value: number | null) => value === null ? 'Sin datos' : `${Math.round(value)} %`
const score = (value: number | null) => value === null ? 'Sin calificación' : `${Math.round(value)} %`

function Dashboard({ children }: { children: ReactNode }) {
  return <ConfigProvider locale={esES} theme={theme}><div className="metrics-dashboard space-y-5">{children}</div></ConfigProvider>
}

function DashboardState({ loading, error, children }: { loading: boolean; error: Error | null; children: ReactNode }) {
  if (loading) return <Card><Skeleton active paragraph={{ rows: 7 }} /></Card>
  if (error) return <Card><Typography.Text type="danger">No se pudieron cargar las métricas: {error.message}</Typography.Text></Card>
  return <>{children}</>
}

function StatCard({ title, value, suffix, note }: { title: string; value: number | string; suffix?: string; note?: string }) {
  return <Card className="metrics-stat-card" styles={{ body: { padding: 22 } }}><Statistic title={title} value={value} suffix={suffix} /><div className="mt-3 min-h-5 text-xs text-slate-500">{note}</div></Card>
}

function Grade({ value }: { value: number | null }) {
  return value === null ? <span className="text-slate-400">Sin calificación</span> : <Tag color={value >= 70 ? 'green' : 'gold'}>{score(value)}</Tag>
}

const quizColumns = [
  { title: 'Cuestionario', dataIndex: 'quizName', key: 'quizName' },
  { title: 'Intentos', dataIndex: 'attempts', key: 'attempts', align: 'right' as const, render: (value: number) => number(value) },
  { title: 'Mejor calificación', dataIndex: 'bestScore', key: 'bestScore', align: 'right' as const, render: (value: number | null) => <Grade value={value} /> },
  { title: 'Promedio', dataIndex: 'averageScore', key: 'averageScore', align: 'right' as const, render: (value: number | null) => score(value) },
]

function QuizResults({ quizzes }: { quizzes: QuizMetric[] }) {
  return <Table rowKey="quizId" columns={quizColumns} dataSource={quizzes} pagination={false} size="small" scroll={{ x: 560 }} locale={{ emptyText: 'Aún no hay intentos de cuestionarios.' }} />
}

export function CourseMetricsPanel({ token, courseId }: { token: string; courseId: string }) {
  const { metrics, performance, loading, error } = useCourseMetrics(courseId, token)
  const developers = performance?.developers ?? []
  const buckets = [
    { status: 'Sin iniciar', count: developers.filter(user => user.progress === 0).length },
    { status: 'En progreso', count: developers.filter(user => user.progress !== null && user.progress > 0 && user.progress < 100).length },
    { status: 'Completado', count: developers.filter(user => user.progress !== null && user.progress >= 100).length },
  ]
  const courseQuizColumns = [
    { title: 'Cuestionario', dataIndex: 'quizName', key: 'quizName' },
    { title: 'Intentos', dataIndex: 'attempts', key: 'attempts', align: 'right' as const, render: (value: number) => number(value) },
    { title: 'Promedio', dataIndex: 'averageScore', key: 'averageScore', align: 'right' as const, render: (value: number | null) => score(value) },
    { title: 'Mejor resultado promedio', dataIndex: 'averageBestScore', key: 'averageBestScore', align: 'right' as const, render: (value: number | null) => <Grade value={value} /> },
  ]
  const developerColumns = [
    { title: 'Usuario', dataIndex: 'developerId', key: 'developerId', render: (value: string) => <span className="font-medium break-all">{value}</span> },
    { title: 'Avance', dataIndex: 'progress', key: 'progress', render: (value: number | null, user: DeveloperPerformanceMetric) => user.progressAvailable && value !== null ? <Progress percent={Math.round(value)} size="small" strokeColor="#238574" /> : <span className="text-slate-400">Sin materiales</span> },
    { title: 'Intentos', dataIndex: 'quizAttempts', key: 'quizAttempts', align: 'right' as const, render: (value: number) => number(value) },
    { title: 'Calificación', dataIndex: 'averageBestScore', key: 'averageBestScore', align: 'right' as const, render: (value: number | null) => <Grade value={value} /> },
  ]

  return <Dashboard><DashboardState loading={loading} error={error}>{metrics && <>
    <div><p className="text-xs font-semibold uppercase tracking-[.18em] text-[#238574]">Panel de aprendizaje</p><h2 className="mt-2 text-2xl font-bold text-[#18352f]">{metrics.courseTitle}</h2><p className="mt-1 text-sm text-slate-500">Resumen de participación y resultados del curso.</p></div>
    <Row gutter={[16, 16]}>
      <Col xs={24} sm={12} xl={6}><StatCard title="Total de inscritos" value={number(metrics.totalEnrolled)} note="Personas inscritas en el curso" /></Col>
      <Col xs={24} sm={12} xl={6}><StatCard title="Avance promedio" value={metrics.averageProgress === null ? '—' : Math.round(metrics.averageProgress)} suffix={metrics.averageProgress === null ? undefined : '%'} note={metrics.progressAvailable ? 'Materiales completados' : 'Sin materiales para medir avance'} /></Col>
      <Col xs={24} sm={12} xl={6}><StatCard title="Calificación promedio" value={metrics.averageBestScore === null ? '—' : Math.round(metrics.averageBestScore)} suffix={metrics.averageBestScore === null ? undefined : '%'} note="Mejor resultado por cuestionario" /></Col>
      <Col xs={24} sm={12} xl={6}><StatCard title="Intentos" value={number(metrics.totalAttempts)} note="Intentos de cuestionarios" /></Col>
    </Row>
    <Row gutter={[16, 16]}>
      <Col xs={24} xl={10}><Card title="Distribución del avance" className="h-full" extra={<Tag color="green">{number(metrics.totalEnrolled)} inscritos</Tag>}>{developers.length && metrics.progressAvailable ? <><ProgressDonut data={buckets} /><div className="mt-2 flex flex-wrap justify-center gap-x-5 gap-y-2 text-xs text-slate-600">{buckets.map((bucket, index) => <span key={bucket.status} className="flex items-center gap-2"><i className="size-2.5 rounded-full" style={{ background: ['#dce7e3', '#4aa597', '#155f56'][index] }} />{bucket.status}: {bucket.count}</span>)}</div></> : <Empty description={developers.length ? 'Sin materiales para medir avance' : 'Aún no hay personas inscritas'} />}</Card></Col>
      <Col xs={24} xl={14}><Card title="Calificaciones por cuestionario" className="h-full" extra={<span className="text-xs text-slate-500">Mejor resultado promedio</span>}>{metrics.quizzes.some(quiz => quiz.averageBestScore !== null) ? <GradeBars quizzes={metrics.quizzes} /> : <Empty description="Aún no hay calificaciones" />}</Card></Col>
    </Row>
    <Card title="Cuestionarios" extra={<span className="text-xs text-slate-500">{metrics.quizCount} en este curso</span>}><Table<CourseQuizMetric> rowKey="quizId" columns={courseQuizColumns} dataSource={metrics.quizzes} pagination={false} size="small" scroll={{ x: 620 }} locale={{ emptyText: 'Este curso aún no tiene cuestionarios.' }} /></Card>
    <Card title="Resultados por usuario" extra={<span className="text-xs text-slate-500">Abre una fila para ver cada cuestionario</span>}><Table<DeveloperPerformanceMetric> rowKey="developerId" columns={developerColumns} dataSource={developers} pagination={{ pageSize: 10, hideOnSinglePage: true }} scroll={{ x: 720 }} locale={{ emptyText: 'Aún no hay personas inscritas.' }} expandable={{ expandedRowRender: user => <div className="px-2 py-2"><p className="mb-3 text-sm font-semibold">Cuestionarios de este usuario</p><QuizResults quizzes={user.quizzes} /></div>, rowExpandable: user => user.quizzes.length > 0 }} /></Card>
    <p className="text-xs text-slate-500">El avance corresponde a materiales completados. Las calificaciones se muestran sobre 100.</p>
  </>}</DashboardState></Dashboard>
}

export function DeveloperProgressView({ token }: { token: string }) {
  const { metrics, loading, error } = useDeveloperMetrics(token)
  const progress = metrics?.courses.filter(course => course.progress !== null).map(course => course.progress as number) ?? []
  const averageProgress = progress.length ? Math.round(progress.reduce((sum, value) => sum + value, 0) / progress.length) : null
  return <Dashboard><div><p className="text-xs font-semibold uppercase tracking-[.18em] text-[#238574]">Tu aprendizaje</p><h1 className="mt-2 text-3xl font-bold">Mi progreso</h1><p className="mt-1 text-sm text-slate-500">Revisa tu avance y tus resultados por curso.</p></div><DashboardState loading={loading} error={error}>{metrics && <>
    <Row gutter={[16, 16]}><Col xs={24} sm={8}><StatCard title="Cursos inscritos" value={number(metrics.enrolledCoursesCount)} /></Col><Col xs={24} sm={8}><StatCard title="Avance promedio" value={averageProgress === null ? '—' : averageProgress} suffix={averageProgress === null ? undefined : '%'} /></Col><Col xs={24} sm={8}><StatCard title="Intentos de cuestionarios" value={number(metrics.totalQuizAttempts)} /></Col></Row>
    {metrics.courses.length ? metrics.courses.map(course => <Card key={course.courseId} title={course.courseTitle} extra={<Tag color="green">{course.quizAttempts} intentos</Tag>}><Row gutter={[24, 20]}><Col xs={24} lg={8}><p className="mb-3 text-sm text-slate-500">Avance del curso</p>{course.progressAvailable && course.progress !== null ? <Progress percent={Math.round(course.progress)} strokeColor="#238574" /> : <span className="text-sm text-slate-400">Sin materiales para medir avance</span>}</Col><Col xs={24} lg={16}><QuizResults quizzes={course.quizzes} /></Col></Row></Card>) : <Card><Empty description="Aún no estás inscrito en ningún curso" /></Card>}
  </>}</DashboardState></Dashboard>
}

export function DeveloperCourseMetricsPanel({ token, courseId }: { token: string; courseId: string }) {
  const { metrics, loading, error } = useDeveloperMetrics(token)
  const course = metrics?.courses.find(item => item.courseId === courseId)
  if (!loading && !error && !course) return null
  return <Dashboard><DashboardState loading={loading} error={error}>{course && <Card title="Tu progreso en este curso" extra={<Tag color="green">{course.quizAttempts} intentos</Tag>}><p className="mb-3 text-sm text-slate-500">Avance de materiales</p>{course.progressAvailable && course.progress !== null ? <Progress percent={Math.round(course.progress)} strokeColor="#238574" /> : <p className="text-sm text-slate-400">Sin materiales para medir avance.</p>}<div className="mt-5"><QuizResults quizzes={course.quizzes} /></div></Card>}</DashboardState></Dashboard>
}
