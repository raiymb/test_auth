package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"test_auth/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type contextKey string

const UserIDKey contextKey = "user_id"

func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				writeErrorResponse(w, http.StatusUnauthorized, "Authorization header required")
				return
			}
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				writeErrorResponse(w, http.StatusUnauthorized, "Invalid authorization header format")
				return
			}

			tokenString := parts[1]

			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(jwtSecret), nil
			})

			if err != nil || !token.Valid {
				writeErrorResponse(w, http.StatusUnauthorized, "Invalid or expired token")
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				writeErrorResponse(w, http.StatusUnauthorized, "Invalid token claims")
				return
			}

			userIDStr, ok := claims["user_id"].(string)
			if !ok {
				writeErrorResponse(w, http.StatusUnauthorized, "Invalid user ID in token")
				return
			}

			userID, err := uuid.Parse(userIDStr)
			if err != nil {
				writeErrorResponse(w, http.StatusUnauthorized, "Invalid user ID format")
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	userID, ok := ctx.Value(UserIDKey).(uuid.UUID)
	return userID, ok
}

// responseWriter is a wrapper around http.ResponseWriter to capture status code and response size
type responseWriter struct {
	http.ResponseWriter
	statusCode   int
	responseSize int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	size, err := rw.ResponseWriter.Write(b)
	rw.responseSize += size
	return size, err
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap the response writer to capture status code and size
		rw := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK, // Default status code
			responseSize:   0,
		}

		// Get user ID from context if available (for authenticated routes)
		var userID string
		if uid, exists := GetUserIDFromContext(r.Context()); exists {
			userID = uid.String()
		}

		// Create base log entry with request information
		logEntry := logrus.WithFields(logrus.Fields{
			"method":     r.Method,
			"path":       r.URL.Path,
			"query":      r.URL.RawQuery,
			"remote_ip":  getClientIP(r),
			"user_agent": r.UserAgent(),
			"user_id":    userID,
			"request_id": generateRequestID(),
		})

		// Log incoming request
		logEntry.Info("Incoming request")

		// Add request ID to response headers for tracing
		requestID := logEntry.Data["request_id"].(string)
		rw.Header().Set("X-Request-ID", requestID)

		// Process the request
		next.ServeHTTP(rw, r)

		// Calculate duration
		duration := time.Since(start)

		// Determine log level based on status code
		logLevel := getLogLevel(rw.statusCode)

		// Log response with detailed information
		logEntry.WithFields(logrus.Fields{
			"status_code":   rw.statusCode,
			"response_size": rw.responseSize,
			"duration_ms":   duration.Milliseconds(),
			"duration":      duration.String(),
		}).Log(logLevel, "Request completed")

		// Log slow requests as warnings
		if duration > 5*time.Second {
			logEntry.WithFields(logrus.Fields{
				"duration": duration.String(),
			}).Warn("Slow request detected")
		}

		// Log errors with additional context
		if rw.statusCode >= 400 {
			logEntry.WithFields(logrus.Fields{
				"status_code": rw.statusCode,
				"error_type":  getErrorType(rw.statusCode),
			}).Error("Request failed")
		}
	})
}

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errorResponse := models.ErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: message,
		Code:    statusCode,
	}

	json.NewEncoder(w).Encode(errorResponse)
}

// getClientIP extracts the real client IP address
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (for proxies)
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		// X-Forwarded-For can contain multiple IPs, take the first one
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
	}

	// Check X-Real-IP header (for nginx)
	xri := r.Header.Get("X-Real-IP")
	if xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	ip := r.RemoteAddr
	// Remove port if present
	if strings.Contains(ip, ":") {
		ip = strings.Split(ip, ":")[0]
	}
	return ip
}

// generateRequestID creates a unique request ID for tracing
func generateRequestID() string {
	return uuid.New().String()[:8] // Use first 8 characters for brevity
}

// getLogLevel determines the appropriate log level based on HTTP status code
func getLogLevel(statusCode int) logrus.Level {
	switch {
	case statusCode >= 500:
		return logrus.ErrorLevel
	case statusCode >= 400:
		return logrus.WarnLevel
	case statusCode >= 300:
		return logrus.InfoLevel
	default:
		return logrus.InfoLevel
	}
}

// getErrorType returns a human-readable error type based on status code
func getErrorType(statusCode int) string {
	switch {
	case statusCode >= 500:
		return "server_error"
	case statusCode == 401:
		return "unauthorized"
	case statusCode == 403:
		return "forbidden"
	case statusCode == 404:
		return "not_found"
	case statusCode == 400:
		return "bad_request"
	case statusCode >= 400:
		return "client_error"
	default:
		return "unknown"
	}
}
