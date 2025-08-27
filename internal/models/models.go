package models

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user in the PostgreSQL database
// Fields: id (UUID), username, password (hashed), created_at
type User struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Username  string    `json:"username" db:"username"`
	Password  string    `json:"-" db:"password"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// TableRow represents a row in a dynamic table stored in MongoDB
// Fields: table_id, row_id, data (JSON object with arbitrary structure)
type TableRow struct {
	TableID string                 `json:"table_id" bson:"table_id"`
	RowID   string                 `json:"row_id" bson:"row_id"`
	Data    map[string]interface{} `json:"data" bson:"data"`
}

// Request/Response models for authentication
type RegisterRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required,min=8"`
}

type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// Table creation models
type CreateTableRequest struct {
	TableID string `json:"table_id" validate:"required"`
}

// Row operation models
type CreateRowRequest struct {
	Data map[string]interface{} `json:"data" validate:"required"`
}

type UpdateRowRequest struct {
	Data map[string]interface{} `json:"data" validate:"required"`
}
