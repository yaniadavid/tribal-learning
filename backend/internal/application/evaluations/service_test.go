package evaluations

import (
	"context"
	"testing"

	"tribal-learning/backend/internal/domain/course"
	"tribal-learning/backend/internal/domain/evaluation"
)

type courseRepositoryStub struct {
	item course.Course
}

func (r *courseRepositoryStub) List(context.Context) ([]course.Course, error) {
	return []course.Course{r.item}, nil
}
func (r *courseRepositoryStub) ListEnrolled(context.Context, string) ([]course.Course, error) {
	return []course.Course{r.item}, nil
}
func (r *courseRepositoryStub) Get(context.Context, string) (course.Course, error) {
	return r.item, nil
}
func (r *courseRepositoryStub) Create(context.Context, course.CreateCourse) (course.Course, error) {
	return r.item, nil
}
func (r *courseRepositoryStub) Update(context.Context, string, course.UpdateCourse) (course.Course, error) {
	return r.item, nil
}
func (r *courseRepositoryStub) AddEditor(context.Context, string, course.Editor) error { return nil }
func (r *courseRepositoryStub) RemoveEditor(context.Context, string, string) error     { return nil }
func (r *courseRepositoryStub) CreateModule(context.Context, string, course.CreateModule) (course.Module, error) {
	return course.Module{}, nil
}
func (r *courseRepositoryStub) UpdateModule(context.Context, string, course.UpdateModule) (course.Module, error) {
	return course.Module{}, nil
}
func (r *courseRepositoryStub) DeleteModule(context.Context, string) error { return nil }
func (r *courseRepositoryStub) CreateMaterial(context.Context, string, course.CreateMaterial) (course.Material, error) {
	return course.Material{}, nil
}
func (r *courseRepositoryStub) CourseIDForModule(context.Context, string) (string, error) {
	return r.item.ID, nil
}
func (r *courseRepositoryStub) UpdateMaterial(context.Context, string, course.UpdateMaterial) (course.Material, error) {
	return course.Material{}, nil
}
func (r *courseRepositoryStub) DeleteMaterial(context.Context, string) error { return nil }
func (r *courseRepositoryStub) Enroll(context.Context, string, string, string) error {
	return nil
}

type evaluationRepositoryStub struct {
	quiz      evaluation.Quiz
	enrolled  map[string]bool
	attempts  []evaluation.QuizAttempt
	partial   bool
	nextScore float64
}

func (r *evaluationRepositoryStub) CreateQuiz(context.Context, string, string, evaluation.CreateQuiz) (evaluation.Quiz, error) {
	return r.quiz, nil
}
func (r *evaluationRepositoryStub) ListManagedQuizzes(context.Context, string) ([]evaluation.Quiz, error) {
	return []evaluation.Quiz{r.quiz}, nil
}
func (r *evaluationRepositoryStub) GetQuiz(context.Context, string) (evaluation.Quiz, error) {
	return r.quiz, nil
}
func (r *evaluationRepositoryStub) UpdateQuiz(context.Context, string, evaluation.UpdateQuiz) (evaluation.Quiz, error) {
	return r.quiz, nil
}
func (r *evaluationRepositoryStub) DeleteQuiz(context.Context, string) error { return nil }
func (r *evaluationRepositoryStub) CreateQuestion(context.Context, string, evaluation.CreateQuestion) (evaluation.Question, error) {
	return evaluation.Question{}, nil
}
func (r *evaluationRepositoryStub) UpdateQuestion(context.Context, string, evaluation.UpdateQuestion) (evaluation.Question, error) {
	return evaluation.Question{}, nil
}
func (r *evaluationRepositoryStub) DeleteQuestion(context.Context, string) error { return nil }
func (r *evaluationRepositoryStub) QuizIDForQuestion(context.Context, string) (string, error) {
	return r.quiz.ID, nil
}
func (r *evaluationRepositoryStub) CreateAnswerOption(context.Context, string, evaluation.CreateAnswerOption) (evaluation.AnswerOption, error) {
	return evaluation.AnswerOption{}, nil
}
func (r *evaluationRepositoryStub) UpdateAnswerOption(context.Context, string, evaluation.UpdateAnswerOption) (evaluation.AnswerOption, error) {
	return evaluation.AnswerOption{}, nil
}
func (r *evaluationRepositoryStub) DeleteAnswerOption(context.Context, string) error { return nil }
func (r *evaluationRepositoryStub) QuizIDForAnswerOption(context.Context, string) (string, error) {
	return r.quiz.ID, nil
}
func (r *evaluationRepositoryStub) ListAvailableQuizzes(context.Context, string, string) ([]evaluation.QuizSummary, error) {
	return []evaluation.QuizSummary{{ID: r.quiz.ID}}, nil
}
func (r *evaluationRepositoryStub) IsDeveloperEnrolled(_ context.Context, _ string, developerID string) (bool, error) {
	return r.enrolled[developerID], nil
}
func (r *evaluationRepositoryStub) CreateAttempt(_ context.Context, quizID, developerID string, input evaluation.SubmitQuiz) (evaluation.QuizAttempt, error) {
	if len(r.attempts) >= r.quiz.MaxAttempts {
		return evaluation.QuizAttempt{}, evaluation.ErrMaxAttempts
	}
	if len(input.Answers) != len(r.quiz.Questions) {
		return evaluation.QuizAttempt{}, evaluation.ErrInvalidSubmission
	}
	questions := map[string]evaluation.Question{}
	for _, question := range r.quiz.Questions {
		questions[question.ID] = question
	}
	for _, answer := range input.Answers {
		question, ok := questions[answer.QuestionID]
		if !ok {
			return evaluation.QuizAttempt{}, evaluation.ErrInvalidSubmission
		}
		foundOption := false
		for _, option := range question.Options {
			if option.ID == answer.AnswerOptionID {
				foundOption = true
				break
			}
		}
		if !foundOption {
			return evaluation.QuizAttempt{}, evaluation.ErrInvalidSubmission
		}
	}
	attempt := evaluation.QuizAttempt{
		ID:            "attempt",
		QuizID:        quizID,
		DeveloperID:   developerID,
		AttemptNumber: len(r.attempts) + 1,
		Score:         r.nextScore,
		TotalPoints:   100,
	}
	for _, answer := range input.Answers {
		attempt.Answers = append(attempt.Answers, evaluation.AttemptAnswer{
			AttemptID:      attempt.ID,
			QuestionID:     answer.QuestionID,
			AnswerOptionID: answer.AnswerOptionID,
		})
	}
	r.attempts = append(r.attempts, attempt)
	return attempt, nil
}
func (r *evaluationRepositoryStub) ListAttempts(context.Context, string, string) ([]evaluation.QuizAttempt, error) {
	return r.attempts, nil
}
func (r *evaluationRepositoryStub) BestScore(context.Context, string, string) (float64, error) {
	best := 0.0
	for _, attempt := range r.attempts {
		if attempt.Score > best {
			best = attempt.Score
		}
	}
	return best, nil
}
func (r *evaluationRepositoryStub) RemainingAttempts(context.Context, string, string) (int, error) {
	return r.quiz.MaxAttempts - len(r.attempts), nil
}

func newServiceForTest(enrolled bool) (*Service, *evaluationRepositoryStub) {
	quiz := evaluation.Quiz{
		ID:          "quiz-1",
		CourseID:    "course-1",
		ModuleID:    "module-1",
		Name:        "Go quiz",
		MaxAttempts: 2,
		Questions: []evaluation.Question{{
			ID:     "question-1",
			QuizID: "quiz-1",
			Text:   "What is Go?",
			Points: 100,
			Options: []evaluation.AnswerOption{
				{ID: "option-1", QuestionID: "question-1", Text: "Language", IsCorrect: true},
				{ID: "option-2", QuestionID: "question-1", Text: "Database"},
			},
		}},
	}
	courses := &courseRepositoryStub{item: course.Course{ID: "course-1", OwnerID: "manager-1"}}
	evaluations := &evaluationRepositoryStub{quiz: quiz, enrolled: map[string]bool{"developer-1": enrolled}, nextScore: 90}
	return NewService(courses, evaluations), evaluations
}

func TestEnrolledDeveloperCanSubmitQuiz(t *testing.T) {
	service, repository := newServiceForTest(true)
	attempt, err := service.SubmitAttempt(context.Background(), []string{"developer"}, "quiz-1", "developer-1", evaluation.SubmitQuiz{Answers: []evaluation.SubmittedAnswer{{QuestionID: "question-1", AnswerOptionID: "option-1"}}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if attempt.Score != 90 || len(repository.attempts) != 1 || len(attempt.Answers) != 1 {
		t.Fatalf("attempt was not registered correctly: %#v", attempt)
	}
}

func TestDeveloperMustBeEnrolledToSubmitQuiz(t *testing.T) {
	service, _ := newServiceForTest(false)
	_, err := service.SubmitAttempt(context.Background(), []string{"developer"}, "quiz-1", "developer-1", evaluation.SubmitQuiz{Answers: []evaluation.SubmittedAnswer{{QuestionID: "question-1", AnswerOptionID: "option-1"}}})
	if err != evaluation.ErrNotEnrolled {
		t.Fatalf("expected ErrNotEnrolled, got %v", err)
	}
}

func TestCannotExceedMaxAttemptsAndAttemptsRemainStored(t *testing.T) {
	service, repository := newServiceForTest(true)
	submission := evaluation.SubmitQuiz{Answers: []evaluation.SubmittedAnswer{{QuestionID: "question-1", AnswerOptionID: "option-1"}}}
	for i := 0; i < 2; i++ {
		if _, err := service.SubmitAttempt(context.Background(), []string{"developer"}, "quiz-1", "developer-1", submission); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	_, err := service.SubmitAttempt(context.Background(), []string{"developer"}, "quiz-1", "developer-1", submission)
	if err != evaluation.ErrMaxAttempts {
		t.Fatalf("expected ErrMaxAttempts, got %v", err)
	}
	if len(repository.attempts) != 2 {
		t.Fatalf("expected both valid attempts to remain stored")
	}
}

func TestBestScoreUsesHighestAttemptOnly(t *testing.T) {
	service, repository := newServiceForTest(true)
	submission := evaluation.SubmitQuiz{Answers: []evaluation.SubmittedAnswer{{QuestionID: "question-1", AnswerOptionID: "option-1"}}}
	repository.nextScore = 85
	_, _ = service.SubmitAttempt(context.Background(), []string{"developer"}, "quiz-1", "developer-1", submission)
	repository.nextScore = 60
	_, _ = service.SubmitAttempt(context.Background(), []string{"developer"}, "quiz-1", "developer-1", submission)
	best, err := service.BestScore(context.Background(), []string{"developer"}, "quiz-1", "developer-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if best != 85 {
		t.Fatalf("expected best score to remain 85, got %v", best)
	}
}

func TestUserWithoutPermissionCannotModifyQuiz(t *testing.T) {
	service, _ := newServiceForTest(true)
	_, err := service.UpdateQuiz(context.Background(), "other-manager", []string{"engineer_manager"}, "quiz-1", evaluation.UpdateQuiz{})
	if err != evaluation.ErrForbidden {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestListManagedQuizzesRequiresCoursePermission(t *testing.T) {
	service, _ := newServiceForTest(true)
	_, err := service.ListManagedQuizzes(context.Background(), "other-manager", []string{"engineer_manager"}, "course-1")
	if err != evaluation.ErrForbidden {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestInvalidSubmissionDoesNotCreatePartialAttempt(t *testing.T) {
	service, repository := newServiceForTest(true)
	_, err := service.SubmitAttempt(context.Background(), []string{"developer"}, "quiz-1", "developer-1", evaluation.SubmitQuiz{Answers: []evaluation.SubmittedAnswer{{QuestionID: "missing", AnswerOptionID: "option-1"}}})
	if err == nil {
		t.Fatalf("expected invalid submission error")
	}
	if repository.partial || len(repository.attempts) != 0 {
		t.Fatalf("invalid submission created partial state")
	}
}
