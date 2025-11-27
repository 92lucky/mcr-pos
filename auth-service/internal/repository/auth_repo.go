package repository

import (
	"context"
	"database/sql"
	"strings"

	"github.com/92lucky/auth-service/internal/apperrors"
)

// -----------------------------
// Interface untuk repository
// -----------------------------
type UserRepoInterface interface {
	CreateUser(ctx context.Context, name, hashedPassword string) error
	GetPasswordByUsername(ctx context.Context, name string) (string, error)
}

// -----------------------------
// Struct repository
// -----------------------------
type UserRepository struct {
	DB *sql.DB
}

// Constructor
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{DB: db}
}

// -----------------------------
// Implement interface
// -----------------------------
func (r *UserRepository) CreateUser(ctx context.Context, name, hashedPassword string) error {
	_, err := r.DB.ExecContext(
		ctx,
		"INSERT INTO users (name, password) VALUES ($1, $2)",
		name, hashedPassword,
	)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return apperrors.ErrUserExist
		}
		return err
	}
	return nil
}

func (r *UserRepository) GetPasswordByUsername(ctx context.Context, name string) (string, error) {
	var storedHash string
	err := r.DB.QueryRowContext(
		ctx,
		"SELECT password FROM users WHERE name=$1",
		name,
	).Scan(&storedHash)

	if err != nil {
		if err == sql.ErrNoRows {
			return "", apperrors.ErrUserNotFound
		}
		return "", err
	}

	return storedHash, nil
}
