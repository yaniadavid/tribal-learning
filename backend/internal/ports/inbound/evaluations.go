package inbound

import (
	"context"

	"tribal-learning/backend/internal/domain/evaluation"
)

type EvaluationUseCase interface {
	CreateQuiz(context.Context, string, []string, string, string, evaluation.CreateQuiz) (evaluation.Quiz, error)
	ListManagedQuizzes(context.Context, string, []string, string) ([]evaluation.Quiz, error)
	GetQuizAdmin(context.Context, string, []string, string) (evaluation.Quiz, error)
	UpdateQuiz(context.Context, string, []string, string, evaluation.UpdateQuiz) (evaluation.Quiz, error)
	DeleteQuiz(context.Context, string, []string, string) error
	CreateQuestion(context.Context, string, []string, string, evaluation.CreateQuestion) (evaluation.Question, error)
	UpdateQuestion(context.Context, string, []string, string, evaluation.UpdateQuestion) (evaluation.Question, error)
	DeleteQuestion(context.Context, string, []string, string) error
	CreateAnswerOption(context.Context, string, []string, string, evaluation.CreateAnswerOption) (evaluation.AnswerOption, error)
	UpdateAnswerOption(context.Context, string, []string, string, evaluation.UpdateAnswerOption) (evaluation.AnswerOption, error)
	DeleteAnswerOption(context.Context, string, []string, string) error
	ListAvailableQuizzes(context.Context, []string, string, string) ([]evaluation.QuizSummary, error)
	GetQuizForDeveloper(context.Context, []string, string, string) (evaluation.Quiz, error)
	SubmitAttempt(context.Context, []string, string, string, evaluation.SubmitQuiz) (evaluation.QuizAttempt, error)
	ListAttempts(context.Context, []string, string, string) ([]evaluation.QuizAttempt, error)
	BestScore(context.Context, []string, string, string) (float64, error)
	RemainingAttempts(context.Context, []string, string, string) (int, error)
}
