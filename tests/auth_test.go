package tests

import (
	"testing"
	"time"

	"test_auth/internal/interfaces"
	"test_auth/internal/models"
	"test_auth/internal/service"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(user *models.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByUsername(username string) (*models.User, error) {
	args := m.Called(username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) UsernameExists(username string) (bool, error) {
	args := m.Called(username)
	return args.Bool(0), args.Error(1)
}

func (m *MockUserRepository) GetByID(id uuid.UUID) (*models.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

var _ interfaces.UserRepositoryInterface = (*MockUserRepository)(nil)
var _ interfaces.TokenRepositoryInterface = (*MockTokenRepository)(nil)

type MockTokenRepository struct {
	mock.Mock
}

func (m *MockTokenRepository) StoreToken(userID uuid.UUID, token string, expiration time.Duration) error {
	args := m.Called(userID, token, expiration)
	return args.Error(0)
}

func (m *MockTokenRepository) GetToken(userID uuid.UUID) (string, error) {
	args := m.Called(userID)
	return args.String(0), args.Error(1)
}

func (m *MockTokenRepository) DeleteToken(userID uuid.UUID) error {
	args := m.Called(userID)
	return args.Error(0)
}

func (m *MockTokenRepository) TokenExists(userID uuid.UUID) (bool, error) {
	args := m.Called(userID)
	return args.Bool(0), args.Error(1)
}

func TestAuthService_Register(t *testing.T) {
	mockUserRepo := new(MockUserRepository)
	mockTokenRepo := new(MockTokenRepository)

	authService := service.NewAuthService(mockUserRepo, mockTokenRepo, "test-secret", 24*time.Hour)

	t.Run("successful registration", func(t *testing.T) {
		req := &models.RegisterRequest{
			Username: "testuser",
			Password: "password123",
		}

		mockUserRepo.On("UsernameExists", "testuser").Return(false, nil)
		mockUserRepo.On("Create", mock.AnythingOfType("*models.User")).Return(nil)
		mockTokenRepo.On("StoreToken", mock.AnythingOfType("uuid.UUID"), mock.AnythingOfType("string"), mock.AnythingOfType("time.Duration")).Return(nil)

		response, err := authService.Register(req)

		assert.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, "testuser", response.User.Username)
		assert.NotEmpty(t, response.Token)
		assert.Empty(t, response.User.Password) 

		mockUserRepo.AssertExpectations(t)
		mockTokenRepo.AssertExpectations(t)
	})

	t.Run("user already exists", func(t *testing.T) {
		req := &models.RegisterRequest{
			Username: "existinguser",
			Password: "password123",
		}

		mockUserRepo.On("UsernameExists", "existinguser").Return(true, nil)

		response, err := authService.Register(req)

		assert.Error(t, err)
		assert.Nil(t, response)
		assert.Contains(t, err.Error(), "user with this username already exists")

		mockUserRepo.AssertExpectations(t)
	})
}

func TestAuthService_Login(t *testing.T) {
	mockUserRepo := new(MockUserRepository)
	mockTokenRepo := new(MockTokenRepository)

	authService := service.NewAuthService(mockUserRepo, mockTokenRepo, "test-secret", 24*time.Hour)

	t.Run("successful login", func(t *testing.T) {
		req := &models.LoginRequest{
			Username: "testuser",
			Password: "password123",
		}
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		user := &models.User{
			ID:       uuid.New(),
			Username: "testuser",
			Password: string(hashedPassword),
		}

		mockUserRepo.On("GetByUsername", "testuser").Return(user, nil)
		mockTokenRepo.On("StoreToken", mock.AnythingOfType("uuid.UUID"), mock.AnythingOfType("string"), mock.AnythingOfType("time.Duration")).Return(nil)

		response, err := authService.Login(req)

		assert.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, "testuser", response.User.Username)
		assert.NotEmpty(t, response.Token)

		mockUserRepo.AssertExpectations(t)
		mockTokenRepo.AssertExpectations(t)
	})
}
