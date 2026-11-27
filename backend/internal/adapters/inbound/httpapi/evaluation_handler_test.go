package httpapi

import (
	"encoding/json"
	"strings"
	"testing"

	"tribal-learning/backend/internal/domain/evaluation"
)

func TestDeveloperQuizResponseDoesNotExposeCorrectAnswers(t *testing.T) {
	quiz := evaluation.Quiz{
		ID:          "quiz-1",
		CourseID:    "course-1",
		ModuleID:    "module-1",
		Name:        "Go quiz",
		MaxAttempts: 1,
		Questions: []evaluation.Question{{
			ID:     "question-1",
			QuizID: "quiz-1",
			Text:   "What is Go?",
			Points: 1,
			Options: []evaluation.AnswerOption{
				{ID: "option-1", QuestionID: "question-1", Text: "Language", IsCorrect: true},
			},
		}},
	}
	payload, err := json.Marshal(toDeveloperQuizResponse(quiz))
	if err != nil {
		t.Fatalf("unexpected marshal error: %v", err)
	}
	if strings.Contains(string(payload), "isCorrect") {
		t.Fatalf("developer payload exposes correct answers: %s", payload)
	}
}
