package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/auth"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/middleware"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/model"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/repository"
	"github.com/vamshi1512/goflow-ai-gateway/backend/internal/validator"
)

// AuthHandler handles authentication-related HTTP requests.
type AuthHandler struct {
	userRepo   *repository.UserRepo
	jwtManager *auth.JWTManager
	logger     *slog.Logger
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(userRepo *repository.UserRepo, jwtManager *auth.JWTManager, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{
		userRepo:   userRepo,
		jwtManager: jwtManager,
		logger:     logger,
	}
}

// Register handles POST /api/auth/register.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())

	var req model.RegisterRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", reqID)
		return
	}

	// Validate input
	if err := validator.ValidateEmail(req.Email); err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), reqID)
		return
	}
	if err := validator.ValidatePassword(req.Password); err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), reqID)
		return
	}

	// Check if email is already taken
	_, err := h.userRepo.FindByEmail(r.Context(), req.Email)
	if err == nil {
		writeError(w, http.StatusConflict, "email already registered", reqID)
		return
	}
	if !errors.Is(err, repository.ErrNotFound) {
		h.logger.Error("failed to check email", "error", err.Error(), "request_id", reqID)
		writeError(w, http.StatusInternalServerError, "internal server error", reqID)
		return
	}

	// Hash password
	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		h.logger.Error("failed to hash password", "error", err.Error(), "request_id", reqID)
		writeError(w, http.StatusInternalServerError, "internal server error", reqID)
		return
	}

	// Create user
	user, err := h.userRepo.Create(r.Context(), req.Email, hashedPassword)
	if err != nil {
		h.logger.Error("failed to create user", "error", err.Error(), "request_id", reqID)
		writeError(w, http.StatusInternalServerError, "internal server error", reqID)
		return
	}

	// Generate JWT
	token, err := h.jwtManager.Generate(user.ID, user.Email)
	if err != nil {
		h.logger.Error("failed to generate token", "error", err.Error(), "request_id", reqID)
		writeError(w, http.StatusInternalServerError, "internal server error", reqID)
		return
	}

	resp := model.AuthResponse{
		Token: token,
		User:  *user,
	}

	h.logger.Info("user registered", "user_id", user.ID, "email", user.Email, "request_id", reqID)
	writeJSON(w, http.StatusCreated, model.NewSuccessResponse(resp, reqID))
}

// Login handles POST /api/auth/login.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())

	var req model.LoginRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", reqID)
		return
	}

	if req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "email and password are required", reqID)
		return
	}

	// Find user by email
	user, err := h.userRepo.FindByEmail(r.Context(), req.Email)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid credentials", reqID)
		return
	}

	// Verify password
	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		writeError(w, http.StatusUnauthorized, "invalid credentials", reqID)
		return
	}

	// Generate JWT
	token, err := h.jwtManager.Generate(user.ID, user.Email)
	if err != nil {
		h.logger.Error("failed to generate token", "error", err.Error(), "request_id", reqID)
		writeError(w, http.StatusInternalServerError, "internal server error", reqID)
		return
	}

	resp := model.AuthResponse{
		Token: token,
		User:  *user,
	}

	h.logger.Info("user logged in", "user_id", user.ID, "request_id", reqID)
	writeJSON(w, http.StatusOK, model.NewSuccessResponse(resp, reqID))
}

// Me handles GET /api/auth/me.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	userID := middleware.GetUserID(r.Context())

	user, err := h.userRepo.FindByID(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found", reqID)
		return
	}

	writeJSON(w, http.StatusOK, model.NewSuccessResponse(user.ToResponse(), reqID))
}
