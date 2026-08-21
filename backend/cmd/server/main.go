package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/auth"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/cache"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/config"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/handler"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/provider"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/repository"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/server"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/service"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/worker"
)

func main() {
	// Initialize structured logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	logger.Info("starting GoFlow AI Gateway")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err.Error())
		os.Exit(1)
	}
	logger.Info("configuration loaded",
		"port", cfg.ServerPort,
		"ai_provider", cfg.AIProvider,
		"workers", cfg.WorkerCount,
		"queue_size", cfg.QueueSize,
	)

	// Connect to PostgreSQL
	ctx := context.Background()
	dbPool, err := repository.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to connect to database", "error", err.Error())
		os.Exit(1)
	}
	defer dbPool.Close()
	logger.Info("connected to PostgreSQL")

	// Run database migrations
	if err := repository.RunMigrations(cfg.DatabaseURL); err != nil {
		logger.Error("failed to run migrations", "error", err.Error())
		os.Exit(1)
	}
	logger.Info("database migrations completed")

	// Connect to Redis
	redisCache, err := cache.NewCache(cfg.RedisURL)
	if err != nil {
		logger.Warn("failed to connect to Redis, continuing without cache", "error", err.Error())
		// Create a no-op cache that degrades gracefully
		redisCache = cache.NewNoOpCache()
	} else {
		defer redisCache.Close()
		logger.Info("connected to Redis")
	}

	// Initialize auth
	jwtManager := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiration)

	// Initialize AI provider
	var aiProvider provider.AIProvider
	switch cfg.AIProvider {
	case "openai":
		aiProvider = provider.NewOpenAIProvider(cfg.AIBaseURL, cfg.AIAPIKey, cfg.AIModel, cfg.AITimeout)
		logger.Info("using OpenAI provider", "model", cfg.AIModel)
	default:
		aiProvider = provider.NewMockProvider()
		logger.Info("using Mock AI provider")
	}

	// Initialize repositories
	userRepo := repository.NewUserRepo(dbPool)
	jobRepo := repository.NewJobRepo(dbPool)

	// Initialize SSE hub
	sseHub := handler.NewSSEHub()
	go sseHub.Run()

	// Initialize job service (with SSE broadcast callback)
	jobService := service.NewJobService(
		jobRepo,
		nil, // pool set after creation
		redisCache,
		logger,
		func(event string, data interface{}) {
			sseHub.Broadcast(event, data)
		},
	)

	// Initialize worker pool
	workerPool := worker.NewPool(
		cfg.WorkerCount,
		cfg.QueueSize,
		aiProvider,
		jobService.ProcessResult,
		logger,
		cfg.MaxRetries,
		cfg.RetryBaseDelay,
		cfg.AITimeout,
	)
	workerPool.Start()

	// Create HTTP server
	srv := server.New(
		cfg,
		dbPool,
		redisCache,
		jwtManager,
		userRepo,
		jobRepo,
		workerPool,
		sseHub,
		logger,
	)

	// Start HTTP server in a goroutine
	go func() {
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			logger.Error("HTTP server error", "error", err.Error())
			os.Exit(1)
		}
	}()

	logger.Info("GoFlow AI Gateway is running",
		"port", cfg.ServerPort,
		"provider", cfg.AIProvider,
		"workers", cfg.WorkerCount,
	)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	logger.Info("received shutdown signal", "signal", sig.String())

	// Create a deadline context for graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// 1. Stop accepting new HTTP requests
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("HTTP server shutdown error", "error", err.Error())
	}
	logger.Info("HTTP server stopped")

	// 2. Drain worker pool (finish in-flight jobs)
	workerPool.Stop()
	logger.Info("worker pool stopped")

	// 3. Close Redis connection
	if redisCache != nil {
		if err := redisCache.Close(); err != nil {
			logger.Error("Redis close error", "error", err.Error())
		}
		logger.Info("Redis connection closed")
	}

	// 4. Close database connection
	dbPool.Close()
	logger.Info("database connection closed")

	logger.Info("GoFlow AI Gateway shutdown complete")
}
