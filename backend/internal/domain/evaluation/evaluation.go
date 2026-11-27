package evaluation

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidQuiz       = errors.New("invalid quiz")
	ErrInvalidQuestion   = errors.New("invalid question")
	ErrInvalidOption     = errors.New("invalid answer option")
	ErrInvalidSubmission = errors.New("invalid quiz submission")
	ErrNotFound          = errors.New("evaluation resource not found")
	ErrForbidden         = errors.New("evaluation action is not allowed")
	ErrNotEnrolled       = errors.New("developer is not enrolled in the course")
	ErrMaxAttempts       = errors.New("maximum quiz attempts reached")
	ErrEmptyQuiz         = errors.New("quiz has no questions")
)

type Quiz struct {
	ID          string     `json:"id"`
	CourseID    string     `json:"courseId"`
	ModuleID    string     `json:"moduleId"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	MaxAttempts int        `json:"maxAttempts"`
	Questions   []Question `json:"questions"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

type Question struct {
	ID       string         `json:"id"`
	QuizID   string         `json:"quizId"`
	Text     string         `json:"text"`
	Position int            `json:"position"`
	Points   int            `json:"points"`
	Options  []AnswerOption `json:"options"`
}

type AnswerOption struct {
	ID         string `json:"id"`
	QuestionID string `json:"questionId"`
	Text       string `json:"text"`
	Position   int    `json:"position"`
	IsCorrect  bool   `json:"isCorrect"`
}

type QuizAttempt struct {
	ID            string          `json:"id"`
	QuizID        string          `json:"quizId"`
	DeveloperID   string          `json:"developerId"`
	AttemptNumber int             `json:"attemptNumber"`
	Score         float64         `json:"score"`
	EarnedPoints  int             `json:"earnedPoints"`
	TotalPoints   int             `json:"totalPoints"`
	Answers       []AttemptAnswer `json:"answers"`
	SubmittedAt   time.Time       `json:"submittedAt"`
}

type AttemptAnswer struct {
	ID             string `json:"id"`
	AttemptID      string `json:"attemptId"`
	QuestionID     string `json:"questionId"`
	AnswerOptionID string `json:"answerOptionId"`
	IsCorrect      bool   `json:"isCorrect"`
	PointsAwarded  int    `json:"pointsAwarded"`
}

type QuizSummary struct {
	ID                  string  `json:"id"`
	CourseID            string  `json:"courseId"`
	ModuleID            string  `json:"moduleId"`
	Name                string  `json:"name"`
	Description         string  `json:"description"`
	MaxAttempts         int     `json:"maxAttempts"`
	AttemptsUsed        int     `json:"attemptsUsed"`
	RemainingAttempts   int     `json:"remainingAttempts"`
	BestScore           float64 `json:"bestScore"`
	QuestionCount       int     `json:"questionCount"`
	AvailableForAttempt bool    `json:"availableForAttempt"`
}

type CreateQuiz struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	MaxAttempts int    `json:"maxAttempts"`
}

type UpdateQuiz struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	MaxAttempts *int    `json:"maxAttempts"`
}

type CreateQuestion struct {
	Text     string `json:"text"`
	Position int    `json:"position"`
	Points   int    `json:"points"`
}

type UpdateQuestion struct {
	Text     *string `json:"text"`
	Position *int    `json:"position"`
	Points   *int    `json:"points"`
}

type CreateAnswerOption struct {
	Text      string `json:"text"`
	Position  int    `json:"position"`
	IsCorrect bool   `json:"isCorrect"`
}

type UpdateAnswerOption struct {
	Text      *string `json:"text"`
	Position  *int    `json:"position"`
	IsCorrect *bool   `json:"isCorrect"`
}

type SubmitQuiz struct {
	Answers []SubmittedAnswer `json:"answers"`
}

type SubmittedAnswer struct {
	QuestionID     string `json:"questionId"`
	AnswerOptionID string `json:"answerOptionId"`
}

func ValidateCreateQuiz(input CreateQuiz) error {
	if strings.TrimSpace(input.Name) == "" || input.MaxAttempts < 1 {
		return ErrInvalidQuiz
	}
	return nil
}

func ValidateCreateQuestion(input CreateQuestion) error {
	if strings.TrimSpace(input.Text) == "" || input.Position < 0 || input.Points < 1 {
		return ErrInvalidQuestion
	}
	return nil
}

func ValidateCreateAnswerOption(input CreateAnswerOption) error {
	if strings.TrimSpace(input.Text) == "" || input.Position < 0 {
		return ErrInvalidOption
	}
	return nil
}

func ValidateSubmit(input SubmitQuiz) error {
	if len(input.Answers) == 0 {
		return ErrInvalidSubmission
	}
	seen := map[string]struct{}{}
	for _, answer := range input.Answers {
		if strings.TrimSpace(answer.QuestionID) == "" || strings.TrimSpace(answer.AnswerOptionID) == "" {
			return ErrInvalidSubmission
		}
		if _, ok := seen[answer.QuestionID]; ok {
			return ErrInvalidSubmission
		}
		seen[answer.QuestionID] = struct{}{}
	}
	return nil
}
