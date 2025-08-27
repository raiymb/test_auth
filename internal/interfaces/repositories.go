package interfaces

import (
	"time"

	"test_auth/internal/models"

	"github.com/google/uuid"
)

// UserRepositoryInterface defines the interface for user repository
type UserRepositoryInterface interface {
	Create(user *models.User) error
	GetByUsername(username string) (*models.User, error)
	GetByID(id uuid.UUID) (*models.User, error)
	UsernameExists(username string) (bool, error)
}

// TokenRepositoryInterface defines the interface for token repository
// Redis token key format: auth:token:<user_id>
type TokenRepositoryInterface interface {
	StoreToken(userID uuid.UUID, token string, expiration time.Duration) error
	GetToken(userID uuid.UUID) (string, error)
	DeleteToken(userID uuid.UUID) error
	TokenExists(userID uuid.UUID) (bool, error)
}
