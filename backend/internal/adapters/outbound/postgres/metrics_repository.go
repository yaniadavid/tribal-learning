package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5"

	"tribal-learning/backend/internal/domain/metrics"
)

type MetricsRepository struct{ db *Pool }

func NewMetricsRepository(db *Pool) *MetricsRepository { return &MetricsRepository{db: db} }

func (r *MetricsRepository) DeveloperMetrics(ctx context.Context, developerID string) (metrics.DeveloperMetrics, error) {
	courses, err := r.developerCourses(ctx, developerID)
	if err != nil {
		return metrics.DeveloperMetrics{}, err
	}
	result := metrics.DeveloperMetrics{
		DeveloperID:          developerID,
		EnrolledCoursesCount: len(courses),
		Courses:              courses,
	}
	quizRows, err := r.db.Raw().Query(ctx, `
		SELECT q.course_id, q.id, q.name, COUNT(qa.id)::int, MAX(qa.score)::float8, AVG(qa.score)::float8
		FROM course_enrollments e
		JOIN quizzes q ON q.course_id = e.course_id
		LEFT JOIN quiz_attempts qa ON qa.quiz_id = q.id AND qa.developer_id = e.developer_id
		WHERE e.developer_id = $1
		GROUP BY q.course_id, q.id, q.name
		ORDER BY q.created_at`, developerID)
	if err != nil {
		return metrics.DeveloperMetrics{}, err
	}
	defer quizRows.Close()
	courseIndex := map[string]int{}
	for i := range result.Courses {
		courseIndex[result.Courses[i].CourseID] = i
	}
	for quizRows.Next() {
		var courseID string
		var quiz metrics.QuizMetric
		var best, average sql.NullFloat64
		if err := quizRows.Scan(&courseID, &quiz.QuizID, &quiz.QuizName, &quiz.Attempts, &best, &average); err != nil {
			return metrics.DeveloperMetrics{}, err
		}
		quiz.BestScore = nullableFloat(best)
		quiz.AverageScore = nullableFloat(average)
		if index, ok := courseIndex[courseID]; ok {
			result.Courses[index].Quizzes = append(result.Courses[index].Quizzes, quiz)
			result.Courses[index].QuizAttempts += quiz.Attempts
			result.TotalQuizAttempts += quiz.Attempts
		}
	}
	if err := quizRows.Err(); err != nil {
		return metrics.DeveloperMetrics{}, err
	}
	quizRows.Close()
	for i := range result.Courses {
		progress, completed, err := r.developerProgress(ctx, developerID, result.Courses[i].CourseID)
		if err != nil {
			return metrics.DeveloperMetrics{}, err
		}
		result.Courses[i].ProgressAvailable = true
		result.Courses[i].Progress = &progress
		result.Courses[i].CompletedMaterialIDs = completed
	}
	return result, nil
}

func (r *MetricsRepository) DeveloperCourseMetrics(ctx context.Context, developerID, courseID string) (metrics.DeveloperCourseMetric, error) {
	var item metrics.DeveloperCourseMetric
	item.Quizzes = []metrics.QuizMetric{}
	err := r.db.Raw().QueryRow(ctx, `
		SELECT c.id, c.title, e.enrolled_at
		FROM courses c
		JOIN course_enrollments e ON e.course_id = c.id AND e.developer_id = $2
		WHERE c.id = $1`, courseID, developerID).Scan(&item.CourseID, &item.CourseTitle, &item.EnrolledAt)
	if errors.Is(err, pgx.ErrNoRows) {
		exists, existsErr := r.courseExists(ctx, courseID)
		if existsErr != nil {
			return item, existsErr
		}
		if !exists {
			return item, metrics.ErrNotFound
		}
		return item, metrics.ErrNotEnrolled
	}
	if err != nil {
		return item, err
	}
	quizzes, attempts, err := r.developerQuizMetricsForCourse(ctx, developerID, courseID)
	if err != nil {
		return item, err
	}
	item.Quizzes = quizzes
	item.QuizAttempts = attempts
	progress, completed, err := r.developerProgress(ctx, developerID, courseID)
	if err != nil {
		return item, err
	}
	item.ProgressAvailable = true
	item.Progress = &progress
	item.CompletedMaterialIDs = completed
	return item, nil
}

func (r *MetricsRepository) CourseMetrics(ctx context.Context, courseID string) (metrics.CourseMetrics, error) {
	var result metrics.CourseMetrics
	result.Quizzes = []metrics.CourseQuizMetric{}
	var averageBest sql.NullFloat64
	err := r.db.Raw().QueryRow(ctx, `
		WITH best_scores AS (
			SELECT q.id AS quiz_id, qa.developer_id, MAX(qa.score)::float8 AS best_score
			FROM quizzes q
			JOIN quiz_attempts qa ON qa.quiz_id = q.id
			WHERE q.course_id = $1
			GROUP BY q.id, qa.developer_id
		)
		SELECT c.id, c.title,
			(SELECT COUNT(*)::int FROM course_enrollments e WHERE e.course_id = c.id) AS total_enrolled,
			(SELECT COUNT(*)::int FROM quizzes q WHERE q.course_id = c.id) AS quiz_count,
			(SELECT COUNT(*)::int FROM quiz_attempts qa JOIN quizzes q ON q.id = qa.quiz_id WHERE q.course_id = c.id) AS total_attempts,
			(SELECT AVG(best_score) FROM best_scores) AS average_best_score
		FROM courses c
		WHERE c.id = $1`, courseID).Scan(&result.CourseID, &result.CourseTitle, &result.TotalEnrolled, &result.QuizCount, &result.TotalAttempts, &averageBest)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, metrics.ErrNotFound
	}
	if err != nil {
		return result, err
	}
	result.AverageBestScore = nullableFloat(averageBest)
	quizzes, err := r.courseQuizMetrics(ctx, courseID)
	if err != nil {
		return result, err
	}
	result.Quizzes = quizzes
	performance, err := r.CourseDeveloperPerformance(ctx, courseID)
	if err != nil {
		return result, err
	}
	result.ProgressAvailable = true
	if len(performance.Developers) > 0 {
		average := 0.0
		for _, developer := range performance.Developers {
			average += *developer.Progress
		}
		average /= float64(len(performance.Developers))
		result.AverageProgress = &average
	}
	return result, nil
}

func (r *MetricsRepository) CourseDeveloperPerformance(ctx context.Context, courseID string) (metrics.CourseDeveloperPerformance, error) {
	var result metrics.CourseDeveloperPerformance
	result.Developers = []metrics.DeveloperPerformanceMetric{}
	err := r.db.Raw().QueryRow(ctx, `SELECT id, title FROM courses WHERE id = $1`, courseID).Scan(&result.CourseID, &result.CourseTitle)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, metrics.ErrNotFound
	}
	if err != nil {
		return result, err
	}
	rows, err := r.db.Raw().Query(ctx, `
		WITH attempts AS (
			SELECT qa.developer_id, COUNT(*)::int AS attempts
			FROM quiz_attempts qa
			JOIN quizzes q ON q.id = qa.quiz_id
			WHERE q.course_id = $1
			GROUP BY qa.developer_id
		), best_scores AS (
			SELECT qa.developer_id, q.id AS quiz_id, MAX(qa.score)::float8 AS best_score
			FROM quiz_attempts qa
			JOIN quizzes q ON q.id = qa.quiz_id
			WHERE q.course_id = $1
			GROUP BY qa.developer_id, q.id
		), developer_scores AS (
			SELECT developer_id, AVG(best_score) AS average_best_score
			FROM best_scores
			GROUP BY developer_id
		)
		SELECT e.developer_id, COALESCE(a.attempts, 0), ds.average_best_score
		FROM course_enrollments e
		LEFT JOIN attempts a ON a.developer_id = e.developer_id
		LEFT JOIN developer_scores ds ON ds.developer_id = e.developer_id
		WHERE e.course_id = $1
		ORDER BY e.enrolled_at DESC`, courseID)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var item metrics.DeveloperPerformanceMetric
		var average sql.NullFloat64
		if err := rows.Scan(&item.DeveloperID, &item.QuizAttempts, &average); err != nil {
			return result, err
		}
		item.AverageBestScore = nullableFloat(average)
		result.Developers = append(result.Developers, item)
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	rows.Close()
	for i := range result.Developers {
		item := &result.Developers[i]
		progress, _, err := r.developerProgress(ctx, item.DeveloperID, courseID)
		if err != nil {
			return result, err
		}
		item.ProgressAvailable = true
		item.Progress = &progress
		quizzes, _, err := r.developerQuizMetricsForCourse(ctx, item.DeveloperID, courseID)
		if err != nil {
			return result, err
		}
		item.Quizzes = quizzes
	}
	result.TotalEnrolled = len(result.Developers)
	return result, nil
}

func (r *MetricsRepository) developerCourses(ctx context.Context, developerID string) ([]metrics.DeveloperCourseMetric, error) {
	rows, err := r.db.Raw().Query(ctx, `
		SELECT c.id, c.title, e.enrolled_at
		FROM course_enrollments e
		JOIN courses c ON c.id = e.course_id
		WHERE e.developer_id = $1
		ORDER BY e.enrolled_at DESC`, developerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []metrics.DeveloperCourseMetric{}
	for rows.Next() {
		var item metrics.DeveloperCourseMetric
		item.Quizzes = []metrics.QuizMetric{}
		if err := rows.Scan(&item.CourseID, &item.CourseTitle, &item.EnrolledAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *MetricsRepository) developerQuizMetricsForCourse(ctx context.Context, developerID, courseID string) ([]metrics.QuizMetric, int, error) {
	rows, err := r.db.Raw().Query(ctx, `
		SELECT q.id, q.name, COUNT(qa.id)::int, MAX(qa.score)::float8, AVG(qa.score)::float8
		FROM quizzes q
		LEFT JOIN quiz_attempts qa ON qa.quiz_id = q.id AND qa.developer_id = $2
		WHERE q.course_id = $1
		GROUP BY q.id, q.name
		ORDER BY q.created_at`, courseID, developerID)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	result := []metrics.QuizMetric{}
	totalAttempts := 0
	for rows.Next() {
		var item metrics.QuizMetric
		var best, average sql.NullFloat64
		if err := rows.Scan(&item.QuizID, &item.QuizName, &item.Attempts, &best, &average); err != nil {
			return nil, 0, err
		}
		item.BestScore = nullableFloat(best)
		item.AverageScore = nullableFloat(average)
		totalAttempts += item.Attempts
		result = append(result, item)
	}
	return result, totalAttempts, rows.Err()
}

func (r *MetricsRepository) courseQuizMetrics(ctx context.Context, courseID string) ([]metrics.CourseQuizMetric, error) {
	rows, err := r.db.Raw().Query(ctx, `
		WITH attempt_scores AS (
			SELECT q.id AS quiz_id, COUNT(qa.id)::int AS attempts, AVG(qa.score)::float8 AS average_score
			FROM quizzes q
			LEFT JOIN quiz_attempts qa ON qa.quiz_id = q.id
			WHERE q.course_id = $1
			GROUP BY q.id
		), best_scores AS (
			SELECT q.id AS quiz_id, qa.developer_id, MAX(qa.score)::float8 AS best_score
			FROM quizzes q
			JOIN quiz_attempts qa ON qa.quiz_id = q.id
			WHERE q.course_id = $1
			GROUP BY q.id, qa.developer_id
		), best_averages AS (
			SELECT quiz_id, AVG(best_score)::float8 AS average_best_score
			FROM best_scores
			GROUP BY quiz_id
		)
		SELECT q.id, q.name, COALESCE(a.attempts, 0), a.average_score, b.average_best_score
		FROM quizzes q
		LEFT JOIN attempt_scores a ON a.quiz_id = q.id
		LEFT JOIN best_averages b ON b.quiz_id = q.id
		WHERE q.course_id = $1
		ORDER BY q.created_at`, courseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []metrics.CourseQuizMetric{}
	for rows.Next() {
		var item metrics.CourseQuizMetric
		var average, averageBest sql.NullFloat64
		if err := rows.Scan(&item.QuizID, &item.QuizName, &item.Attempts, &average, &averageBest); err != nil {
			return nil, err
		}
		item.AverageScore = nullableFloat(average)
		item.AverageBestScore = nullableFloat(averageBest)
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *MetricsRepository) courseExists(ctx context.Context, courseID string) (bool, error) {
	var exists bool
	err := r.db.Raw().QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM courses WHERE id = $1)`, courseID).Scan(&exists)
	return exists, err
}

func (r *MetricsRepository) developerProgress(ctx context.Context, developerID, courseID string) (float64, []string, error) {
	var materialCount, quizCount, attemptedQuizzes int
	var completed []string
	err := r.db.Raw().QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*)::int FROM course_materials cm JOIN course_modules m ON m.id = cm.module_id WHERE m.course_id = $2),
			(SELECT COUNT(*)::int FROM quizzes q WHERE q.course_id = $2),
			(SELECT COALESCE(array_agg(mc.material_id::text), ARRAY[]::text[])
			 FROM material_completions mc
			 JOIN course_materials cm ON cm.id = mc.material_id
			 JOIN course_modules m ON m.id = cm.module_id
			 WHERE mc.developer_id = $1 AND m.course_id = $2),
			(SELECT COUNT(DISTINCT qa.quiz_id)::int
			 FROM quiz_attempts qa JOIN quizzes q ON q.id = qa.quiz_id
			 WHERE qa.developer_id = $1 AND q.course_id = $2)`, developerID, courseID).
		Scan(&materialCount, &quizCount, &completed, &attemptedQuizzes)
	if err != nil {
		return 0, nil, err
	}
	if completed == nil {
		completed = []string{}
	}
	total := materialCount + quizCount
	if total == 0 {
		return 0, completed, nil
	}
	return 100 * float64(len(completed)+attemptedQuizzes) / float64(total), completed, nil
}

func (r *MetricsRepository) CompleteMaterial(ctx context.Context, developerID, courseID, materialID string) error {
	command, err := r.db.Raw().Exec(ctx, `
		INSERT INTO material_completions (material_id, developer_id)
		SELECT cm.id, $2
		FROM course_materials cm
		JOIN course_modules m ON m.id = cm.module_id
		JOIN course_enrollments e ON e.course_id = m.course_id AND e.developer_id = $2
		WHERE cm.id = $3 AND m.course_id = $1
		ON CONFLICT (material_id, developer_id) DO NOTHING`, courseID, developerID, materialID)
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		var exists bool
		if err := r.db.Raw().QueryRow(ctx, `SELECT EXISTS (
			SELECT 1 FROM material_completions mc
			JOIN course_materials cm ON cm.id = mc.material_id
			JOIN course_modules m ON m.id = cm.module_id
			WHERE mc.material_id = $1 AND mc.developer_id = $2 AND m.course_id = $3
		)`, materialID, developerID, courseID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return metrics.ErrNotFound
		}
	}
	return nil
}

func nullableFloat(value sql.NullFloat64) *float64 {
	if !value.Valid {
		return nil
	}
	return &value.Float64
}
