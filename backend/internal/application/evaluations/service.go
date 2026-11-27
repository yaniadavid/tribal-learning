package evaluations

import (
	"context"

	"tribal-learning/backend/internal/domain/course"
	"tribal-learning/backend/internal/domain/evaluation"
	"tribal-learning/backend/internal/ports/outbound"
)

type Service struct {
	courses     outbound.CourseRepository
	evaluations outbound.EvaluationRepository
}

func NewService(courses outbound.CourseRepository, evaluations outbound.EvaluationRepository) *Service {
	return &Service{courses: courses, evaluations: evaluations}
}

func (s *Service) canEditCourse(ctx context.Context, actorID string, roles []string, courseID string) error {
	item, err := s.courses.Get(ctx, courseID)
	if err != nil {
		return err
	}
	if !course.HasRole(roles, "administrator") && !item.IsAssociated(actorID) {
		return evaluation.ErrForbidden
	}
	return nil
}

func (s *Service) canEditQuiz(ctx context.Context, actorID string, roles []string, quizID string) (evaluation.Quiz, error) {
	quiz, err := s.evaluations.GetQuiz(ctx, quizID)
	if err != nil {
		return quiz, err
	}
	return quiz, s.canEditCourse(ctx, actorID, roles, quiz.CourseID)
}

func (s *Service) requireDeveloperAccess(ctx context.Context, roles []string, quizID, developerID string) (evaluation.Quiz, error) {
	if !course.HasRole(roles, "developer") {
		return evaluation.Quiz{}, evaluation.ErrForbidden
	}
	quiz, err := s.evaluations.GetQuiz(ctx, quizID)
	if err != nil {
		return quiz, err
	}
	enrolled, err := s.evaluations.IsDeveloperEnrolled(ctx, quiz.CourseID, developerID)
	if err != nil {
		return quiz, err
	}
	if !enrolled {
		return quiz, evaluation.ErrNotEnrolled
	}
	return quiz, nil
}

func (s *Service) CreateQuiz(ctx context.Context, actorID string, roles []string, courseID, moduleID string, input evaluation.CreateQuiz) (evaluation.Quiz, error) {
	if err := s.canEditCourse(ctx, actorID, roles, courseID); err != nil {
		return evaluation.Quiz{}, err
	}
	resolvedCourseID, err := s.courses.CourseIDForModule(ctx, moduleID)
	if err != nil {
		return evaluation.Quiz{}, err
	}
	if resolvedCourseID != courseID {
		return evaluation.Quiz{}, evaluation.ErrInvalidQuiz
	}
	if err := evaluation.ValidateCreateQuiz(input); err != nil {
		return evaluation.Quiz{}, err
	}
	return s.evaluations.CreateQuiz(ctx, courseID, moduleID, input)
}

func (s *Service) ListManagedQuizzes(ctx context.Context, actorID string, roles []string, courseID string) ([]evaluation.Quiz, error) {
	if err := s.canEditCourse(ctx, actorID, roles, courseID); err != nil {
		return nil, err
	}
	return s.evaluations.ListManagedQuizzes(ctx, courseID)
}

func (s *Service) GetQuizAdmin(ctx context.Context, actorID string, roles []string, quizID string) (evaluation.Quiz, error) {
	return s.canEditQuiz(ctx, actorID, roles, quizID)
}

func (s *Service) UpdateQuiz(ctx context.Context, actorID string, roles []string, quizID string, input evaluation.UpdateQuiz) (evaluation.Quiz, error) {
	if input.MaxAttempts != nil && *input.MaxAttempts < 1 {
		return evaluation.Quiz{}, evaluation.ErrInvalidQuiz
	}
	if _, err := s.canEditQuiz(ctx, actorID, roles, quizID); err != nil {
		return evaluation.Quiz{}, err
	}
	return s.evaluations.UpdateQuiz(ctx, quizID, input)
}

func (s *Service) DeleteQuiz(ctx context.Context, actorID string, roles []string, quizID string) error {
	if _, err := s.canEditQuiz(ctx, actorID, roles, quizID); err != nil {
		return err
	}
	return s.evaluations.DeleteQuiz(ctx, quizID)
}

func (s *Service) CreateQuestion(ctx context.Context, actorID string, roles []string, quizID string, input evaluation.CreateQuestion) (evaluation.Question, error) {
	if _, err := s.canEditQuiz(ctx, actorID, roles, quizID); err != nil {
		return evaluation.Question{}, err
	}
	if err := evaluation.ValidateCreateQuestion(input); err != nil {
		return evaluation.Question{}, err
	}
	return s.evaluations.CreateQuestion(ctx, quizID, input)
}

func (s *Service) UpdateQuestion(ctx context.Context, actorID string, roles []string, questionID string, input evaluation.UpdateQuestion) (evaluation.Question, error) {
	if input.Points != nil && *input.Points < 1 {
		return evaluation.Question{}, evaluation.ErrInvalidQuestion
	}
	quizID, err := s.evaluations.QuizIDForQuestion(ctx, questionID)
	if err != nil {
		return evaluation.Question{}, err
	}
	if _, err := s.canEditQuiz(ctx, actorID, roles, quizID); err != nil {
		return evaluation.Question{}, err
	}
	return s.evaluations.UpdateQuestion(ctx, questionID, input)
}

func (s *Service) DeleteQuestion(ctx context.Context, actorID string, roles []string, questionID string) error {
	quizID, err := s.evaluations.QuizIDForQuestion(ctx, questionID)
	if err != nil {
		return err
	}
	if _, err := s.canEditQuiz(ctx, actorID, roles, quizID); err != nil {
		return err
	}
	return s.evaluations.DeleteQuestion(ctx, questionID)
}

func (s *Service) CreateAnswerOption(ctx context.Context, actorID string, roles []string, questionID string, input evaluation.CreateAnswerOption) (evaluation.AnswerOption, error) {
	quizID, err := s.evaluations.QuizIDForQuestion(ctx, questionID)
	if err != nil {
		return evaluation.AnswerOption{}, err
	}
	if _, err := s.canEditQuiz(ctx, actorID, roles, quizID); err != nil {
		return evaluation.AnswerOption{}, err
	}
	if err := evaluation.ValidateCreateAnswerOption(input); err != nil {
		return evaluation.AnswerOption{}, err
	}
	return s.evaluations.CreateAnswerOption(ctx, questionID, input)
}

func (s *Service) UpdateAnswerOption(ctx context.Context, actorID string, roles []string, optionID string, input evaluation.UpdateAnswerOption) (evaluation.AnswerOption, error) {
	quizID, err := s.evaluations.QuizIDForAnswerOption(ctx, optionID)
	if err != nil {
		return evaluation.AnswerOption{}, err
	}
	if _, err := s.canEditQuiz(ctx, actorID, roles, quizID); err != nil {
		return evaluation.AnswerOption{}, err
	}
	return s.evaluations.UpdateAnswerOption(ctx, optionID, input)
}

func (s *Service) DeleteAnswerOption(ctx context.Context, actorID string, roles []string, optionID string) error {
	quizID, err := s.evaluations.QuizIDForAnswerOption(ctx, optionID)
	if err != nil {
		return err
	}
	if _, err := s.canEditQuiz(ctx, actorID, roles, quizID); err != nil {
		return err
	}
	return s.evaluations.DeleteAnswerOption(ctx, optionID)
}

func (s *Service) ListAvailableQuizzes(ctx context.Context, roles []string, courseID, developerID string) ([]evaluation.QuizSummary, error) {
	if !course.HasRole(roles, "developer") {
		return nil, evaluation.ErrForbidden
	}
	enrolled, err := s.evaluations.IsDeveloperEnrolled(ctx, courseID, developerID)
	if err != nil {
		return nil, err
	}
	if !enrolled {
		return nil, evaluation.ErrNotEnrolled
	}
	return s.evaluations.ListAvailableQuizzes(ctx, courseID, developerID)
}

func (s *Service) GetQuizForDeveloper(ctx context.Context, roles []string, quizID, developerID string) (evaluation.Quiz, error) {
	quiz, err := s.requireDeveloperAccess(ctx, roles, quizID, developerID)
	if err != nil {
		return quiz, err
	}
	if len(quiz.Questions) == 0 {
		return quiz, evaluation.ErrEmptyQuiz
	}
	for _, question := range quiz.Questions {
		if len(question.Options) == 0 {
			return quiz, evaluation.ErrInvalidQuiz
		}
	}
	return quiz, nil
}

func (s *Service) SubmitAttempt(ctx context.Context, roles []string, quizID, developerID string, input evaluation.SubmitQuiz) (evaluation.QuizAttempt, error) {
	if err := evaluation.ValidateSubmit(input); err != nil {
		return evaluation.QuizAttempt{}, err
	}
	if _, err := s.requireDeveloperAccess(ctx, roles, quizID, developerID); err != nil {
		return evaluation.QuizAttempt{}, err
	}
	return s.evaluations.CreateAttempt(ctx, quizID, developerID, input)
}

func (s *Service) ListAttempts(ctx context.Context, roles []string, quizID, developerID string) ([]evaluation.QuizAttempt, error) {
	if _, err := s.requireDeveloperAccess(ctx, roles, quizID, developerID); err != nil {
		return nil, err
	}
	return s.evaluations.ListAttempts(ctx, quizID, developerID)
}

func (s *Service) BestScore(ctx context.Context, roles []string, quizID, developerID string) (float64, error) {
	if _, err := s.requireDeveloperAccess(ctx, roles, quizID, developerID); err != nil {
		return 0, err
	}
	return s.evaluations.BestScore(ctx, quizID, developerID)
}

func (s *Service) RemainingAttempts(ctx context.Context, roles []string, quizID, developerID string) (int, error) {
	if _, err := s.requireDeveloperAccess(ctx, roles, quizID, developerID); err != nil {
		return 0, err
	}
	return s.evaluations.RemainingAttempts(ctx, quizID, developerID)
}
