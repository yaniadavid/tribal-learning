package httpapi

import (
	"log/slog"
	"net/http"

	"tribal-learning/backend/internal/platform/auth"
	"tribal-learning/backend/internal/ports/inbound"
)

type RouterDependencies struct {
	Logger            *slog.Logger
	HealthService     inbound.HealthUseCase
	CourseService     inbound.CourseUseCase
	EvaluationService inbound.EvaluationUseCase
	MetricsService    inbound.MetricsUseCase
	Authenticator     auth.Authenticator
	CORSOrigins       []string
}

func NewRouter(deps RouterDependencies) http.Handler {
	mux := http.NewServeMux()
	healthHandler := newHealthHandler(deps.HealthService)
	courseHandler := newCourseHandler(deps.CourseService)
	evaluationHandler := newEvaluationHandler(deps.EvaluationService)
	metricsHandler := newMetricsHandler(deps.MetricsService)

	mux.HandleFunc("GET /healthz", healthHandler.check)
	mux.HandleFunc("GET /api/v1/health", healthHandler.check)

	protected := http.NewServeMux()
	protected.HandleFunc("GET /api/v1/me", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromRequest(r)
		writeJSON(w, http.StatusOK, map[string]string{
			"subject": claims.Subject,
		})
	})

	mux.Handle("/api/v1/me", requireAuth(deps.Authenticator)(protected))

	protectedCourses := http.NewServeMux()
	protectedCourses.HandleFunc("GET /api/v1/courses/enrolled", courseHandler.listEnrolled)
	protectedCourses.HandleFunc("GET /api/v1/courses", courseHandler.list)
	protectedCourses.HandleFunc("GET /api/v1/courses/{courseID}", courseHandler.get)
	protectedCourses.HandleFunc("POST /api/v1/courses", courseHandler.create)
	protectedCourses.HandleFunc("PATCH /api/v1/courses/{courseID}", courseHandler.update)
	protectedCourses.HandleFunc("POST /api/v1/courses/{courseID}/editors", courseHandler.addEditor)
	protectedCourses.HandleFunc("DELETE /api/v1/courses/{courseID}/editors/{userID}", courseHandler.removeEditor)
	protectedCourses.HandleFunc("POST /api/v1/courses/{courseID}/modules", courseHandler.createModule)
	protectedCourses.HandleFunc("PATCH /api/v1/courses/{courseID}/modules/{moduleID}", courseHandler.updateModule)
	protectedCourses.HandleFunc("DELETE /api/v1/courses/{courseID}/modules/{moduleID}", courseHandler.deleteModule)
	protectedCourses.HandleFunc("POST /api/v1/courses/{courseID}/modules/{moduleID}/materials", courseHandler.createMaterial)
	protectedCourses.HandleFunc("PATCH /api/v1/courses/{courseID}/modules/{moduleID}/materials/{materialID}", courseHandler.updateMaterial)
	protectedCourses.HandleFunc("DELETE /api/v1/courses/{courseID}/modules/{moduleID}/materials/{materialID}", courseHandler.deleteMaterial)
	protectedCourses.HandleFunc("POST /api/v1/courses/{courseID}/modules/{moduleID}/quizzes", evaluationHandler.createQuiz)
	protectedCourses.HandleFunc("GET /api/v1/courses/{courseID}/quizzes", evaluationHandler.listAvailableQuizzes)
	protectedCourses.HandleFunc("GET /api/v1/courses/{courseID}/managed-quizzes", evaluationHandler.listManagedQuizzes)
	protectedCourses.HandleFunc("POST /api/v1/courses/{courseID}/enrollments", courseHandler.enroll)
	protectedCourses.HandleFunc("POST /api/v1/courses/{courseID}/self-enrollment", courseHandler.selfEnroll)
	protectedCourses.HandleFunc("PUT /api/v1/courses/{courseID}/materials/{materialID}/completion", metricsHandler.completeMaterial)
	mux.Handle("/api/v1/courses", requireAuth(deps.Authenticator)(protectedCourses))
	mux.Handle("/api/v1/courses/", requireAuth(deps.Authenticator)(protectedCourses))

	protectedQuizzes := http.NewServeMux()
	protectedQuizzes.HandleFunc("GET /api/v1/quizzes/{quizID}", evaluationHandler.getQuizAdmin)
	protectedQuizzes.HandleFunc("PATCH /api/v1/quizzes/{quizID}", evaluationHandler.updateQuiz)
	protectedQuizzes.HandleFunc("DELETE /api/v1/quizzes/{quizID}", evaluationHandler.deleteQuiz)
	protectedQuizzes.HandleFunc("POST /api/v1/quizzes/{quizID}/questions", evaluationHandler.createQuestion)
	protectedQuizzes.HandleFunc("PATCH /api/v1/quizzes/{quizID}/questions/{questionID}", evaluationHandler.updateQuestion)
	protectedQuizzes.HandleFunc("DELETE /api/v1/quizzes/{quizID}/questions/{questionID}", evaluationHandler.deleteQuestion)
	protectedQuizzes.HandleFunc("POST /api/v1/quizzes/{quizID}/questions/{questionID}/options", evaluationHandler.createAnswerOption)
	protectedQuizzes.HandleFunc("PATCH /api/v1/quizzes/{quizID}/questions/{questionID}/options/{optionID}", evaluationHandler.updateAnswerOption)
	protectedQuizzes.HandleFunc("DELETE /api/v1/quizzes/{quizID}/questions/{questionID}/options/{optionID}", evaluationHandler.deleteAnswerOption)
	protectedQuizzes.HandleFunc("GET /api/v1/quizzes/{quizID}/resolve", evaluationHandler.getQuizForDeveloper)
	protectedQuizzes.HandleFunc("POST /api/v1/quizzes/{quizID}/attempts", evaluationHandler.submitAttempt)
	protectedQuizzes.HandleFunc("GET /api/v1/quizzes/{quizID}/attempts", evaluationHandler.listAttempts)
	protectedQuizzes.HandleFunc("GET /api/v1/quizzes/{quizID}/best-score", evaluationHandler.bestScore)
	protectedQuizzes.HandleFunc("GET /api/v1/quizzes/{quizID}/remaining-attempts", evaluationHandler.remainingAttempts)
	mux.Handle("/api/v1/quizzes", requireAuth(deps.Authenticator)(protectedQuizzes))
	mux.Handle("/api/v1/quizzes/", requireAuth(deps.Authenticator)(protectedQuizzes))

	protectedMetrics := http.NewServeMux()
	protectedMetrics.HandleFunc("GET /api/v1/metrics/developers/me", metricsHandler.developerMe)
	protectedMetrics.HandleFunc("GET /api/v1/metrics/developers/{developerID}", metricsHandler.developer)
	protectedMetrics.HandleFunc("GET /api/v1/metrics/developers/{developerID}/courses/{courseID}", metricsHandler.developerCourse)
	protectedMetrics.HandleFunc("GET /api/v1/metrics/courses/{courseID}", metricsHandler.course)
	protectedMetrics.HandleFunc("GET /api/v1/metrics/courses/{courseID}/developers", metricsHandler.courseDevelopers)
	mux.Handle("/api/v1/metrics", requireAuth(deps.Authenticator)(protectedMetrics))
	mux.Handle("/api/v1/metrics/", requireAuth(deps.Authenticator)(protectedMetrics))

	return chain(
		mux,
		cors(deps.CORSOrigins),
		recoverer(deps.Logger),
		requestLogger(deps.Logger),
	)
}
