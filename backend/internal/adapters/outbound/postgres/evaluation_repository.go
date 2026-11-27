package postgres

import (
	"context"
	"errors"
	"math"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"tribal-learning/backend/internal/domain/evaluation"
)

type EvaluationRepository struct{ db *Pool }

func NewEvaluationRepository(db *Pool) *EvaluationRepository { return &EvaluationRepository{db: db} }

func (r *EvaluationRepository) CreateQuiz(ctx context.Context, courseID, moduleID string, input evaluation.CreateQuiz) (evaluation.Quiz, error) {
	var item evaluation.Quiz
	err := r.db.Raw().QueryRow(ctx, `
		INSERT INTO quizzes (course_id, module_id, name, description, max_attempts)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, course_id, module_id, name, description, max_attempts, created_at, updated_at`,
		courseID, moduleID, input.Name, input.Description, input.MaxAttempts,
	).Scan(&item.ID, &item.CourseID, &item.ModuleID, &item.Name, &item.Description, &item.MaxAttempts, &item.CreatedAt, &item.UpdatedAt)
	return item, mapEvaluationConstraintError(err, evaluation.ErrInvalidQuiz)
}

func (r *EvaluationRepository) ListManagedQuizzes(ctx context.Context, courseID string) ([]evaluation.Quiz, error) {
	rows, err := r.db.Raw().Query(ctx, `
		SELECT id, course_id, module_id, name, description, max_attempts, created_at, updated_at
		FROM quizzes
		WHERE course_id = $1
		ORDER BY created_at DESC`, courseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []evaluation.Quiz{}
	for rows.Next() {
		var item evaluation.Quiz
		if err := rows.Scan(&item.ID, &item.CourseID, &item.ModuleID, &item.Name, &item.Description, &item.MaxAttempts, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		if err := r.loadQuizRelations(ctx, &item); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *EvaluationRepository) GetQuiz(ctx context.Context, id string) (evaluation.Quiz, error) {
	var item evaluation.Quiz
	err := r.db.Raw().QueryRow(ctx, `
		SELECT id, course_id, module_id, name, description, max_attempts, created_at, updated_at
		FROM quizzes WHERE id = $1`, id,
	).Scan(&item.ID, &item.CourseID, &item.ModuleID, &item.Name, &item.Description, &item.MaxAttempts, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return item, evaluation.ErrNotFound
	}
	if err != nil {
		return item, err
	}
	return item, r.loadQuizRelations(ctx, &item)
}

func (r *EvaluationRepository) loadQuizRelations(ctx context.Context, item *evaluation.Quiz) error {
	item.Questions = []evaluation.Question{}
	rows, err := r.db.Raw().Query(ctx, `SELECT id, text, position, points FROM quiz_questions WHERE quiz_id = $1 ORDER BY position`, item.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var question evaluation.Question
		question.QuizID = item.ID
		question.Options = []evaluation.AnswerOption{}
		if err := rows.Scan(&question.ID, &question.Text, &question.Position, &question.Points); err != nil {
			return err
		}
		optionRows, err := r.db.Raw().Query(ctx, `SELECT id, text, position, is_correct FROM answer_options WHERE question_id = $1 ORDER BY position`, question.ID)
		if err != nil {
			return err
		}
		for optionRows.Next() {
			var option evaluation.AnswerOption
			option.QuestionID = question.ID
			if err := optionRows.Scan(&option.ID, &option.Text, &option.Position, &option.IsCorrect); err != nil {
				optionRows.Close()
				return err
			}
			question.Options = append(question.Options, option)
		}
		optionRows.Close()
		if err := optionRows.Err(); err != nil {
			return err
		}
		item.Questions = append(item.Questions, question)
	}
	return rows.Err()
}

func (r *EvaluationRepository) UpdateQuiz(ctx context.Context, id string, input evaluation.UpdateQuiz) (evaluation.Quiz, error) {
	current, err := r.GetQuiz(ctx, id)
	if err != nil {
		return current, err
	}
	if input.Name != nil {
		current.Name = *input.Name
	}
	if input.Description != nil {
		current.Description = *input.Description
	}
	if input.MaxAttempts != nil {
		current.MaxAttempts = *input.MaxAttempts
	}
	err = r.db.Raw().QueryRow(ctx, `
		UPDATE quizzes SET name = $2, description = $3, max_attempts = $4, updated_at = now()
		WHERE id = $1
		RETURNING id, course_id, module_id, name, description, max_attempts, created_at, updated_at`,
		id, current.Name, current.Description, current.MaxAttempts,
	).Scan(&current.ID, &current.CourseID, &current.ModuleID, &current.Name, &current.Description, &current.MaxAttempts, &current.CreatedAt, &current.UpdatedAt)
	if err != nil {
		return current, mapEvaluationConstraintError(err, evaluation.ErrInvalidQuiz)
	}
	current.Questions = nil
	return current, r.loadQuizRelations(ctx, &current)
}

func (r *EvaluationRepository) DeleteQuiz(ctx context.Context, id string) error {
	tag, err := r.db.Raw().Exec(ctx, `DELETE FROM quizzes WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return evaluation.ErrNotFound
	}
	return nil
}

func (r *EvaluationRepository) CreateQuestion(ctx context.Context, quizID string, input evaluation.CreateQuestion) (evaluation.Question, error) {
	var item evaluation.Question
	item.QuizID = quizID
	err := r.db.Raw().QueryRow(ctx, `
		INSERT INTO quiz_questions (quiz_id, text, position, points)
		VALUES ($1, $2, $3, $4)
		RETURNING id, text, position, points`, quizID, input.Text, input.Position, input.Points,
	).Scan(&item.ID, &item.Text, &item.Position, &item.Points)
	return item, mapEvaluationConstraintError(err, evaluation.ErrInvalidQuestion)
}

func (r *EvaluationRepository) UpdateQuestion(ctx context.Context, id string, input evaluation.UpdateQuestion) (evaluation.Question, error) {
	var current evaluation.Question
	err := r.db.Raw().QueryRow(ctx, `SELECT id, quiz_id, text, position, points FROM quiz_questions WHERE id = $1`, id).
		Scan(&current.ID, &current.QuizID, &current.Text, &current.Position, &current.Points)
	if errors.Is(err, pgx.ErrNoRows) {
		return current, evaluation.ErrNotFound
	}
	if err != nil {
		return current, err
	}
	if input.Text != nil {
		current.Text = *input.Text
	}
	if input.Position != nil {
		current.Position = *input.Position
	}
	if input.Points != nil {
		current.Points = *input.Points
	}
	err = r.db.Raw().QueryRow(ctx, `
		UPDATE quiz_questions SET text = $2, position = $3, points = $4
		WHERE id = $1 RETURNING id, quiz_id, text, position, points`,
		id, current.Text, current.Position, current.Points,
	).Scan(&current.ID, &current.QuizID, &current.Text, &current.Position, &current.Points)
	return current, mapEvaluationConstraintError(err, evaluation.ErrInvalidQuestion)
}

func (r *EvaluationRepository) DeleteQuestion(ctx context.Context, id string) error {
	tag, err := r.db.Raw().Exec(ctx, `DELETE FROM quiz_questions WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return evaluation.ErrNotFound
	}
	return nil
}

func (r *EvaluationRepository) QuizIDForQuestion(ctx context.Context, id string) (string, error) {
	var quizID string
	err := r.db.Raw().QueryRow(ctx, `SELECT quiz_id FROM quiz_questions WHERE id = $1`, id).Scan(&quizID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", evaluation.ErrNotFound
	}
	return quizID, err
}

func (r *EvaluationRepository) CreateAnswerOption(ctx context.Context, questionID string, input evaluation.CreateAnswerOption) (evaluation.AnswerOption, error) {
	var item evaluation.AnswerOption
	item.QuestionID = questionID
	err := r.db.Raw().QueryRow(ctx, `
		INSERT INTO answer_options (question_id, text, position, is_correct)
		VALUES ($1, $2, $3, $4)
		RETURNING id, text, position, is_correct`, questionID, input.Text, input.Position, input.IsCorrect,
	).Scan(&item.ID, &item.Text, &item.Position, &item.IsCorrect)
	return item, mapEvaluationConstraintError(err, evaluation.ErrInvalidOption)
}

func (r *EvaluationRepository) UpdateAnswerOption(ctx context.Context, id string, input evaluation.UpdateAnswerOption) (evaluation.AnswerOption, error) {
	var current evaluation.AnswerOption
	err := r.db.Raw().QueryRow(ctx, `SELECT id, question_id, text, position, is_correct FROM answer_options WHERE id = $1`, id).
		Scan(&current.ID, &current.QuestionID, &current.Text, &current.Position, &current.IsCorrect)
	if errors.Is(err, pgx.ErrNoRows) {
		return current, evaluation.ErrNotFound
	}
	if err != nil {
		return current, err
	}
	if input.Text != nil {
		current.Text = *input.Text
	}
	if input.Position != nil {
		current.Position = *input.Position
	}
	if input.IsCorrect != nil {
		current.IsCorrect = *input.IsCorrect
	}
	err = r.db.Raw().QueryRow(ctx, `
		UPDATE answer_options SET text = $2, position = $3, is_correct = $4
		WHERE id = $1 RETURNING id, question_id, text, position, is_correct`,
		id, current.Text, current.Position, current.IsCorrect,
	).Scan(&current.ID, &current.QuestionID, &current.Text, &current.Position, &current.IsCorrect)
	return current, mapEvaluationConstraintError(err, evaluation.ErrInvalidOption)
}

func (r *EvaluationRepository) DeleteAnswerOption(ctx context.Context, id string) error {
	tag, err := r.db.Raw().Exec(ctx, `DELETE FROM answer_options WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return evaluation.ErrNotFound
	}
	return nil
}

func (r *EvaluationRepository) QuizIDForAnswerOption(ctx context.Context, id string) (string, error) {
	var quizID string
	err := r.db.Raw().QueryRow(ctx, `
		SELECT q.quiz_id
		FROM answer_options o
		JOIN quiz_questions q ON q.id = o.question_id
		WHERE o.id = $1`, id,
	).Scan(&quizID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", evaluation.ErrNotFound
	}
	return quizID, err
}

func (r *EvaluationRepository) ListAvailableQuizzes(ctx context.Context, courseID, developerID string) ([]evaluation.QuizSummary, error) {
	rows, err := r.db.Raw().Query(ctx, `
		SELECT q.id, q.course_id, q.module_id, q.name, q.description, q.max_attempts,
			COUNT(DISTINCT qa.id)::int AS attempts_used,
			GREATEST(q.max_attempts - COUNT(DISTINCT qa.id)::int, 0) AS remaining_attempts,
			COALESCE(MAX(qa.score), 0)::float8 AS best_score,
			COUNT(DISTINCT qq.id)::int AS question_count
		FROM quizzes q
		LEFT JOIN quiz_attempts qa ON qa.quiz_id = q.id AND qa.developer_id = $2
		LEFT JOIN quiz_questions qq ON qq.quiz_id = q.id
		WHERE q.course_id = $1
		GROUP BY q.id
		ORDER BY q.created_at DESC`, courseID, developerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []evaluation.QuizSummary{}
	for rows.Next() {
		var item evaluation.QuizSummary
		if err := rows.Scan(&item.ID, &item.CourseID, &item.ModuleID, &item.Name, &item.Description, &item.MaxAttempts, &item.AttemptsUsed, &item.RemainingAttempts, &item.BestScore, &item.QuestionCount); err != nil {
			return nil, err
		}
		item.AvailableForAttempt = item.QuestionCount > 0 && item.RemainingAttempts > 0
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *EvaluationRepository) IsDeveloperEnrolled(ctx context.Context, courseID, developerID string) (bool, error) {
	var exists bool
	err := r.db.Raw().QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM course_enrollments WHERE course_id = $1 AND developer_id = $2)`, courseID, developerID).Scan(&exists)
	return exists, err
}

func (r *EvaluationRepository) CreateAttempt(ctx context.Context, quizID, developerID string, input evaluation.SubmitQuiz) (evaluation.QuizAttempt, error) {
	tx, err := r.db.Raw().Begin(ctx)
	if err != nil {
		return evaluation.QuizAttempt{}, err
	}
	defer tx.Rollback(ctx)

	var quiz evaluation.Quiz
	err = tx.QueryRow(ctx, `SELECT id, course_id, module_id, name, description, max_attempts, created_at, updated_at FROM quizzes WHERE id = $1 FOR UPDATE`, quizID).
		Scan(&quiz.ID, &quiz.CourseID, &quiz.ModuleID, &quiz.Name, &quiz.Description, &quiz.MaxAttempts, &quiz.CreatedAt, &quiz.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return evaluation.QuizAttempt{}, evaluation.ErrNotFound
	}
	if err != nil {
		return evaluation.QuizAttempt{}, err
	}

	var attemptCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM quiz_attempts WHERE quiz_id = $1 AND developer_id = $2`, quizID, developerID).Scan(&attemptCount); err != nil {
		return evaluation.QuizAttempt{}, err
	}
	if attemptCount >= quiz.MaxAttempts {
		return evaluation.QuizAttempt{}, evaluation.ErrMaxAttempts
	}

	questions, err := loadQuizQuestionsTx(ctx, tx, quizID)
	if err != nil {
		return evaluation.QuizAttempt{}, err
	}
	if len(questions) == 0 {
		return evaluation.QuizAttempt{}, evaluation.ErrEmptyQuiz
	}
	if len(input.Answers) != len(questions) {
		return evaluation.QuizAttempt{}, evaluation.ErrInvalidSubmission
	}

	questionByID := map[string]evaluation.Question{}
	totalPoints := 0
	for _, question := range questions {
		if len(question.Options) == 0 {
			return evaluation.QuizAttempt{}, evaluation.ErrInvalidQuiz
		}
		questionByID[question.ID] = question
		totalPoints += question.Points
	}

	earnedPoints := 0
	var gradedAnswers []evaluation.AttemptAnswer
	for _, submitted := range input.Answers {
		question, ok := questionByID[submitted.QuestionID]
		if !ok {
			return evaluation.QuizAttempt{}, evaluation.ErrInvalidSubmission
		}
		var selected evaluation.AnswerOption
		found := false
		for _, option := range question.Options {
			if option.ID == submitted.AnswerOptionID {
				selected = option
				found = true
				break
			}
		}
		if !found {
			return evaluation.QuizAttempt{}, evaluation.ErrInvalidSubmission
		}
		pointsAwarded := 0
		if selected.IsCorrect {
			pointsAwarded = question.Points
			earnedPoints += question.Points
		}
		gradedAnswers = append(gradedAnswers, evaluation.AttemptAnswer{
			QuestionID:     submitted.QuestionID,
			AnswerOptionID: submitted.AnswerOptionID,
			IsCorrect:      selected.IsCorrect,
			PointsAwarded:  pointsAwarded,
		})
	}

	score := 0.0
	if totalPoints > 0 {
		score = math.Round((float64(earnedPoints)/float64(totalPoints))*10000) / 100
	}

	var attempt evaluation.QuizAttempt
	err = tx.QueryRow(ctx, `
		INSERT INTO quiz_attempts (quiz_id, developer_id, attempt_number, score, earned_points, total_points)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, quiz_id, developer_id, attempt_number, score::float8, earned_points, total_points, submitted_at`,
		quizID, developerID, attemptCount+1, score, earnedPoints, totalPoints,
	).Scan(&attempt.ID, &attempt.QuizID, &attempt.DeveloperID, &attempt.AttemptNumber, &attempt.Score, &attempt.EarnedPoints, &attempt.TotalPoints, &attempt.SubmittedAt)
	if err != nil {
		return evaluation.QuizAttempt{}, err
	}

	for _, answer := range gradedAnswers {
		var stored evaluation.AttemptAnswer
		err := tx.QueryRow(ctx, `
			INSERT INTO attempt_answers (attempt_id, question_id, answer_option_id, is_correct, points_awarded)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id, attempt_id, question_id, answer_option_id, is_correct, points_awarded`,
			attempt.ID, answer.QuestionID, answer.AnswerOptionID, answer.IsCorrect, answer.PointsAwarded,
		).Scan(&stored.ID, &stored.AttemptID, &stored.QuestionID, &stored.AnswerOptionID, &stored.IsCorrect, &stored.PointsAwarded)
		if err != nil {
			return evaluation.QuizAttempt{}, err
		}
		attempt.Answers = append(attempt.Answers, stored)
	}

	if err := tx.Commit(ctx); err != nil {
		return evaluation.QuizAttempt{}, err
	}
	return attempt, nil
}

func (r *EvaluationRepository) ListAttempts(ctx context.Context, quizID, developerID string) ([]evaluation.QuizAttempt, error) {
	rows, err := r.db.Raw().Query(ctx, `
		SELECT id, quiz_id, developer_id, attempt_number, score::float8, earned_points, total_points, submitted_at
		FROM quiz_attempts
		WHERE quiz_id = $1 AND developer_id = $2
		ORDER BY attempt_number`, quizID, developerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []evaluation.QuizAttempt{}
	for rows.Next() {
		var item evaluation.QuizAttempt
		if err := rows.Scan(&item.ID, &item.QuizID, &item.DeveloperID, &item.AttemptNumber, &item.Score, &item.EarnedPoints, &item.TotalPoints, &item.SubmittedAt); err != nil {
			return nil, err
		}
		if err := r.loadAttemptAnswers(ctx, &item); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *EvaluationRepository) loadAttemptAnswers(ctx context.Context, attempt *evaluation.QuizAttempt) error {
	attempt.Answers = []evaluation.AttemptAnswer{}
	rows, err := r.db.Raw().Query(ctx, `SELECT id, attempt_id, question_id, answer_option_id, is_correct, points_awarded FROM attempt_answers WHERE attempt_id = $1 ORDER BY id`, attempt.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var answer evaluation.AttemptAnswer
		if err := rows.Scan(&answer.ID, &answer.AttemptID, &answer.QuestionID, &answer.AnswerOptionID, &answer.IsCorrect, &answer.PointsAwarded); err != nil {
			return err
		}
		attempt.Answers = append(attempt.Answers, answer)
	}
	return rows.Err()
}

func (r *EvaluationRepository) BestScore(ctx context.Context, quizID, developerID string) (float64, error) {
	var score float64
	err := r.db.Raw().QueryRow(ctx, `SELECT COALESCE(MAX(score), 0)::float8 FROM quiz_attempts WHERE quiz_id = $1 AND developer_id = $2`, quizID, developerID).Scan(&score)
	return score, err
}

func (r *EvaluationRepository) RemainingAttempts(ctx context.Context, quizID, developerID string) (int, error) {
	var remaining int
	err := r.db.Raw().QueryRow(ctx, `
		SELECT GREATEST(q.max_attempts - COUNT(a.id)::int, 0)
		FROM quizzes q
		LEFT JOIN quiz_attempts a ON a.quiz_id = q.id AND a.developer_id = $2
		WHERE q.id = $1
		GROUP BY q.id`, quizID, developerID).Scan(&remaining)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, evaluation.ErrNotFound
	}
	return remaining, err
}

type queryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func loadQuizQuestionsTx(ctx context.Context, q queryer, quizID string) ([]evaluation.Question, error) {
	rows, err := q.Query(ctx, `SELECT id, text, position, points FROM quiz_questions WHERE quiz_id = $1 ORDER BY position`, quizID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	questions := []evaluation.Question{}
	for rows.Next() {
		var question evaluation.Question
		question.QuizID = quizID
		if err := rows.Scan(&question.ID, &question.Text, &question.Position, &question.Points); err != nil {
			return nil, err
		}
		questions = append(questions, question)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range questions {
		questions[i].Options = []evaluation.AnswerOption{}
		optionRows, err := q.Query(ctx, `SELECT id, text, position, is_correct FROM answer_options WHERE question_id = $1 ORDER BY position`, questions[i].ID)
		if err != nil {
			return nil, err
		}
		for optionRows.Next() {
			var option evaluation.AnswerOption
			option.QuestionID = questions[i].ID
			if err := optionRows.Scan(&option.ID, &option.Text, &option.Position, &option.IsCorrect); err != nil {
				optionRows.Close()
				return nil, err
			}
			questions[i].Options = append(questions[i].Options, option)
		}
		optionRows.Close()
		if err := optionRows.Err(); err != nil {
			return nil, err
		}
	}
	return questions, nil
}

func mapEvaluationConstraintError(err error, domainErr error) error {
	if err == nil {
		return nil
	}
	var constraint *pgconn.PgError
	if errors.As(err, &constraint) && (constraint.Code == "23505" || constraint.Code == "23514" || constraint.Code == "23503") {
		return domainErr
	}
	return err
}
