package outbound

import (
	"context"

	"tribal-learning/backend/internal/domain/evaluation"
)

type EvaluationRepository interface {
	CreateQuiz(context.Context, string, string, evaluation.CreateQuiz) (evaluation.Quiz, error)
	ListManagedQuizzes(context.Context, string) ([]evaluation.Quiz, error)
	GetQuiz(context.Context, string) (evaluation.Quiz, error)
	UpdateQuiz(context.Context, string, evaluation.UpdateQuiz) (evaluation.Quiz, error)
	DeleteQuiz(context.Context, string) error
	CreateQuestion(context.Context, string, evaluation.CreateQuestion) (evaluation.Question, error)
	UpdateQuestion(context.Context, string, evaluation.UpdateQuestion) (evaluation.Question, error)
	DeleteQuestion(context.Context, string) error
	QuizIDForQuestion(context.Context, string) (string, error)
	CreateAnswerOption(context.Context, string, evaluation.CreateAnswerOption) (evaluation.AnswerOption, error)
	UpdateAnswerOption(context.Context, string, evaluation.UpdateAnswerOption) (evaluation.AnswerOption, error)
	DeleteAnswerOption(context.Context, string) error
	QuizIDForAnswerOption(context.Context, string) (string, error)
	ListAvailableQuizzes(context.Context, string, string) ([]evaluation.QuizSummary, error)
	IsDeveloperEnrolled(context.Context, string, string) (bool, error)
	CreateAttempt(context.Context, string, string, evaluation.SubmitQuiz) (evaluation.QuizAttempt, error)
	ListAttempts(context.Context, string, string) ([]evaluation.QuizAttempt, error)
	BestScore(context.Context, string, string) (float64, error)
	RemainingAttempts(context.Context, string, string) (int, error)
}
