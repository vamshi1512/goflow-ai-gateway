package server

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/auth"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/cache"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/config"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/handler"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/middleware"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/repository"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/worker"
)

// Server encapsulates the HTTP server and all its dependencies.
type Server struct {
	router     *chi.Mux
	httpServer *http.Server
	logger     *slog.Logger
}

// New creates and configures a new HTTP server with all routes and middleware.
func New(
	cfg *config.Config,
	db *pgxpool.Pool,
	redisCache *cache.Cache,
	jwtManager *auth.JWTManager,
	userRepo *repository.UserRepo,
	jobRepo *repository.JobRepo,
	pool *worker.Pool,
	sseHub *handler.SSEHub,
	logger *slog.Logger,
) *Server {
	r := chi.NewRouter()

	// Parse CORS origins
	origins := make([]string, 0)
	for _, o := range cfg.CORSOrigins {
		for _, s := range strings.Split(o, ",") {
			origins = append(origins, strings.TrimSpace(s))
		}
	}

	// Global middleware (applied to all routes)
	r.Use(middleware.Recovery(logger))
	r.Use(middleware.CORS(origins))
	r.Use(middleware.RequestID)
	r.Use(middleware.Logging(logger))

	// Initialize handlers
	authHandler := handler.NewAuthHandler(userRepo, jwtManager, logger)
	jobHandler := handler.NewJobHandler(jobRepo, pool, redisCache, logger, sseHub)
	healthHandler := handler.NewHealthHandler(db, redisCache, cfg.Version)
	metricsHandler := handler.NewMetricsHandler(jobRepo, pool, cfg.WorkerCount)

	// Rate limiter middleware
	rateLimiter := middleware.NewRateLimiter(redisCache, cfg.RateLimitRequests, cfg.RateLimitWindow)

	// Routes
	r.Route("/api", func(r chi.Router) {
		// Public endpoints
		r.Group(func(r chi.Router) {
			r.Use(rateLimiter)
			r.Post("/auth/register", authHandler.Register)
			r.Post("/auth/login", authHandler.Login)
		})

		// Health endpoints (no rate limit, no auth)
		r.Get("/health", healthHandler.Health)
		r.Get("/ready", healthHandler.Ready)

		// SSE endpoint (auth optional for demo)
		r.Get("/events", sseHub.ServeHTTP)

		// Protected endpoints
		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(jwtManager))
			r.Use(rateLimiter)

			// Auth
			r.Get("/auth/me", authHandler.Me)

			// Jobs
			r.Post("/jobs", jobHandler.Create)
			r.Get("/jobs", jobHandler.List)
			r.Get("/jobs/{id}", jobHandler.Get)
			r.Post("/jobs/{id}/cancel", jobHandler.Cancel)

			// Metrics
			r.Get("/metrics", metricsHandler.Metrics)
		})
	})

	httpServer := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      r,
		ReadTimeout:  cfg.ServerReadTimeout,
		WriteTimeout: cfg.ServerWriteTimeout,
		IdleTimeout:  cfg.ServerIdleTimeout,
		// Limit request body size at server level
		MaxHeaderBytes: 1 << 20, // 1MB
	}

	return &Server{
		router:     r,
		httpServer: httpServer,
		logger:     logger,
	}
}

// Start begins listening for HTTP requests.
func (s *Server) Start() error {
	s.logger.Info("starting HTTP server", "addr", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully stops the HTTP server.
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("shutting down HTTP server")
	return s.httpServer.Shutdown(ctx)
}

// Router returns the chi router for testing.
func (s *Server) Router() *chi.Mux {
	return s.router
}
