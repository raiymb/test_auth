package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type TokenRepository struct {
	client *redis.Client
}

func NewTokenRepository(client *redis.Client) *TokenRepository {
	return &TokenRepository{client: client}
}

func (r *TokenRepository) StoreToken(userID uuid.UUID, token string, expiration time.Duration) error {
	key := fmt.Sprintf("auth:token:%s", userID.String())

	err := r.client.Set(context.Background(), key, token, expiration).Err()
	if err != nil {
		return fmt.Errorf("failed to store token: %w", err)
	}

	return nil
}

func (r *TokenRepository) GetToken(userID uuid.UUID) (string, error) {
	key := fmt.Sprintf("auth:token:%s", userID.String())

	token, err := r.client.Get(context.Background(), key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", fmt.Errorf("token not found")
		}
		return "", fmt.Errorf("failed to get token: %w", err)
	}

	return token, nil
}

func (r *TokenRepository) DeleteToken(userID uuid.UUID) error {
	key := fmt.Sprintf("auth:token:%s", userID.String())

	err := r.client.Del(context.Background(), key).Err()
	if err != nil {
		return fmt.Errorf("failed to delete token: %w", err)
	}

	return nil
}

func (r *TokenRepository) TokenExists(userID uuid.UUID) (bool, error) {
	key := fmt.Sprintf("auth:token:%s", userID.String())

	exists, err := r.client.Exists(context.Background(), key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check token existence: %w", err)
	}

	return exists > 0, nil
}
