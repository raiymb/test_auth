package handlers

import (
	"encoding/json"
	"net/http"

	"test_auth/internal/middleware"
	"test_auth/internal/models"
	"test_auth/internal/service"

	"github.com/sirupsen/logrus"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// Register godoc
// @Summary Register a new user
// @Description Register a new user with username and password
// @Tags auth
// @Accept json
// @Produce json
// @Param user body models.RegisterRequest true "User registration data"
// @Success 201 {object} models.AuthResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	// Basic validation
	if req.Username == "" || req.Password == "" {
		writeErrorResponse(w, http.StatusBadRequest, "Username and password are required")
		return
	}

	if len(req.Password) < 8 {
		writeErrorResponse(w, http.StatusBadRequest, "Password must be at least 8 characters")
		return
	}

	response, err := h.authService.Register(&req)
	if err != nil {
		logrus.WithError(err).Error("Failed to register user")
		if err.Error() == "user with this username already exists" {
			writeErrorResponse(w, http.StatusConflict, err.Error())
			return
		}
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to register user")
		return
	}

	writeJSONResponse(w, http.StatusCreated, response)
}

// Login godoc
// @Summary Login user
// @Description Authenticate user and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body models.LoginRequest true "User login credentials"
// @Success 200 {object} models.AuthResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	// Basic validation
	if req.Username == "" || req.Password == "" {
		writeErrorResponse(w, http.StatusBadRequest, "Username and password are required")
		return
	}

	response, err := h.authService.Login(&req)
	if err != nil {
		logrus.WithError(err).Error("Failed to login user")
		if err.Error() == "invalid credentials" {
			writeErrorResponse(w, http.StatusUnauthorized, "Invalid credentials")
			return
		}
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to login user")
		return
	}

	writeJSONResponse(w, http.StatusOK, response)
}

// Logout godoc
// @Summary Logout user
// @Description Logout user and invalidate JWT token
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.SuccessResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		writeErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	if err := h.authService.Logout(userID); err != nil {
		logrus.WithError(err).Error("Failed to logout user")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to logout user")
		return
	}

	response := models.SuccessResponse{
		Message: "Successfully logged out",
	}

	writeJSONResponse(w, http.StatusOK, response)
}
