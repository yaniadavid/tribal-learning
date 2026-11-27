package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tribal-learning/backend/internal/adapters/inbound/httpapi"
	"tribal-learning/backend/internal/adapters/outbound/postgres"
	"tribal-learning/backend/internal/application/courses"
	"tribal-learning/backend/internal/application/evaluations"
	"tribal-learning/backend/internal/application/health"
	"tribal-learning/backend/internal/application/metrics"
	"tribal-learning/backend/internal/platform/auth"
	"tribal-learning/backend/internal/platform/config"
	"tribal-learning/backend/internal/platform/httpserver"
	"tribal-learning/backend/internal/platform/logging"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration error", "error", err)
		os.Exit(1)
	}

	logger := logging.New(cfg.LogLevel, cfg.AppEnv)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	var authenticator auth.Authenticator
	if cfg.Auth.Disabled {
		logger.Warn("authentication disabled; using development user")
		authenticator = auth.NewDevelopmentAuthenticator()
	} else {
		authenticator, err = auth.NewLogtoAuthenticator(ctx, cfg.Logto)
		if err != nil {
			logger.Error("authenticator initialization failed", "error", err)
			os.Exit(1)
		}
	}

	healthService := health.NewService(db)
	courseRepository := postgres.NewCourseRepository(db)
	evaluationRepository := postgres.NewEvaluationRepository(db)
	metricsRepository := postgres.NewMetricsRepository(db)
	courseService := courses.NewService(courseRepository)
	evaluationService := evaluations.NewService(courseRepository, evaluationRepository)
	metricsService := metrics.NewService(courseRepository, metricsRepository)
	router := httpapi.NewRouter(httpapi.RouterDependencies{
		Logger:            logger,
		HealthService:     healthService,
		CourseService:     courseService,
		EvaluationService: evaluationService,
		MetricsService:    metricsService,
		Authenticator:     authenticator,
		CORSOrigins:       cfg.HTTP.CORSAllowedOrigins,
	})

	server := httpserver.New(cfg.HTTP, router, logger)

	go func() {
		if err := server.Start(); err != nil {
			logger.Error("http server stopped with error", "error", err)
			stop()
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("http server shutdown failed", "error", err)
		os.Exit(1)
	}

	logger.Info("http server stopped")
}
