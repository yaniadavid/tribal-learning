package httpapi

import (
	"errors"
	"net/http"

	"tribal-learning/backend/internal/domain/evaluation"
	"tribal-learning/backend/internal/domain/shared"
	"tribal-learning/backend/internal/ports/inbound"
)

type evaluationHandler struct{ evaluations inbound.EvaluationUseCase }

func newEvaluationHandler(evaluations inbound.EvaluationUseCase) *evaluationHandler {
	return &evaluationHandler{evaluations: evaluations}
}

type developerQuizOptionResponse struct {
	ID         string `json:"id"`
	QuestionID string `json:"questionId"`
	Text       string `json:"text"`
	Position   int    `json:"position"`
}

type developerQuizQuestionResponse struct {
	ID       string                        `json:"id"`
	QuizID   string                        `json:"quizId"`
	Text     string                        `json:"text"`
	Position int                           `json:"position"`
	Points   int                           `json:"points"`
	Options  []developerQuizOptionResponse `json:"options"`
}

type developerQuizResponse struct {
	ID          string                          `json:"id"`
	CourseID    string                          `json:"courseId"`
	ModuleID    string                          `json:"moduleId"`
	Name        string                          `json:"name"`
	Description string                          `json:"description"`
	MaxAttempts int                             `json:"maxAttempts"`
	Questions   []developerQuizQuestionResponse `json:"questions"`
}

func toDeveloperQuizResponse(quiz evaluation.Quiz) developerQuizResponse {
	response := developerQuizResponse{
		ID:          quiz.ID,
		CourseID:    quiz.CourseID,
		ModuleID:    quiz.ModuleID,
		Name:        quiz.Name,
		Description: quiz.Description,
		MaxAttempts: quiz.MaxAttempts,
	}
	for _, question := range quiz.Questions {
		item := developerQuizQuestionResponse{
			ID:       question.ID,
			QuizID:   question.QuizID,
			Text:     question.Text,
			Position: question.Position,
			Points:   question.Points,
		}
		for _, option := range question.Options {
			item.Options = append(item.Options, developerQuizOptionResponse{
				ID:         option.ID,
				QuestionID: option.QuestionID,
				Text:       option.Text,
				Position:   option.Position,
			})
		}
		response.Questions = append(response.Questions, item)
	}
	return response
}

func (h *evaluationHandler) createQuiz(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	var input evaluation.CreateQuiz
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, shared.NewError(shared.ErrorKindValidation, "invalid request body", err))
		return
	}
	result, err := h.evaluations.CreateQuiz(r.Context(), claims.Subject, claims.Roles, r.PathValue("courseID"), r.PathValue("moduleID"), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *evaluationHandler) listManagedQuizzes(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	result, err := h.evaluations.ListManagedQuizzes(r.Context(), claims.Subject, claims.Roles, r.PathValue("courseID"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *evaluationHandler) getQuizAdmin(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	result, err := h.evaluations.GetQuizAdmin(r.Context(), claims.Subject, claims.Roles, r.PathValue("quizID"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *evaluationHandler) updateQuiz(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	var input evaluation.UpdateQuiz
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, shared.NewError(shared.ErrorKindValidation, "invalid request body", err))
		return
	}
	result, err := h.evaluations.UpdateQuiz(r.Context(), claims.Subject, claims.Roles, r.PathValue("quizID"), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *evaluationHandler) deleteQuiz(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	if err := h.evaluations.DeleteQuiz(r.Context(), claims.Subject, claims.Roles, r.PathValue("quizID")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *evaluationHandler) createQuestion(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	var input evaluation.CreateQuestion
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, shared.NewError(shared.ErrorKindValidation, "invalid request body", err))
		return
	}
	result, err := h.evaluations.CreateQuestion(r.Context(), claims.Subject, claims.Roles, r.PathValue("quizID"), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *evaluationHandler) updateQuestion(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	var input evaluation.UpdateQuestion
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, shared.NewError(shared.ErrorKindValidation, "invalid request body", err))
		return
	}
	result, err := h.evaluations.UpdateQuestion(r.Context(), claims.Subject, claims.Roles, r.PathValue("questionID"), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *evaluationHandler) deleteQuestion(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	if err := h.evaluations.DeleteQuestion(r.Context(), claims.Subject, claims.Roles, r.PathValue("questionID")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *evaluationHandler) createAnswerOption(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	var input evaluation.CreateAnswerOption
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, shared.NewError(shared.ErrorKindValidation, "invalid request body", err))
		return
	}
	result, err := h.evaluations.CreateAnswerOption(r.Context(), claims.Subject, claims.Roles, r.PathValue("questionID"), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *evaluationHandler) updateAnswerOption(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	var input evaluation.UpdateAnswerOption
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, shared.NewError(shared.ErrorKindValidation, "invalid request body", err))
		return
	}
	result, err := h.evaluations.UpdateAnswerOption(r.Context(), claims.Subject, claims.Roles, r.PathValue("optionID"), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *evaluationHandler) deleteAnswerOption(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	if err := h.evaluations.DeleteAnswerOption(r.Context(), claims.Subject, claims.Roles, r.PathValue("optionID")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *evaluationHandler) listAvailableQuizzes(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	result, err := h.evaluations.ListAvailableQuizzes(r.Context(), claims.Roles, r.PathValue("courseID"), claims.Subject)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *evaluationHandler) getQuizForDeveloper(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	result, err := h.evaluations.GetQuizForDeveloper(r.Context(), claims.Roles, r.PathValue("quizID"), claims.Subject)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDeveloperQuizResponse(result))
}

func (h *evaluationHandler) submitAttempt(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	var input evaluation.SubmitQuiz
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, shared.NewError(shared.ErrorKindValidation, "invalid request body", err))
		return
	}
	result, err := h.evaluations.SubmitAttempt(r.Context(), claims.Roles, r.PathValue("quizID"), claims.Subject, input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *evaluationHandler) listAttempts(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	result, err := h.evaluations.ListAttempts(r.Context(), claims.Roles, r.PathValue("quizID"), claims.Subject)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *evaluationHandler) bestScore(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	result, err := h.evaluations.BestScore(r.Context(), claims.Roles, r.PathValue("quizID"), claims.Subject)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"bestScore": result})
}

func (h *evaluationHandler) remainingAttempts(w http.ResponseWriter, r *http.Request) {
	claims := requestClaims(r)
	result, err := h.evaluations.RemainingAttempts(r.Context(), claims.Roles, r.PathValue("quizID"), claims.Subject)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"remainingAttempts": result})
}

func evaluationErrorKind(err error) shared.ErrorKind {
	switch {
	case errors.Is(err, evaluation.ErrInvalidQuiz), errors.Is(err, evaluation.ErrInvalidQuestion), errors.Is(err, evaluation.ErrInvalidOption), errors.Is(err, evaluation.ErrInvalidSubmission), errors.Is(err, evaluation.ErrEmptyQuiz):
		return shared.ErrorKindValidation
	case errors.Is(err, evaluation.ErrForbidden), errors.Is(err, evaluation.ErrNotEnrolled):
		return shared.ErrorKindForbidden
	case errors.Is(err, evaluation.ErrNotFound):
		return shared.ErrorKindNotFound
	case errors.Is(err, evaluation.ErrMaxAttempts):
		return shared.ErrorKindConflict
	default:
		return shared.ErrorKindInternal
	}
}
