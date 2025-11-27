package service

import (
	"context"
	"testing"

	"github.com/92lucky/auth-service/internal/apperrors"
	"golang.org/x/crypto/bcrypt"
)

type MockUserRepo struct {
	users map[string]string
}

func (m *MockUserRepo) CreateUser(ctx context.Context, name, hash string) error {
	if _, exists := m.users[name]; exists {
		return apperrors.ErrUserExist
	}
	m.users[name] = hash
	return nil
}

func (m *MockUserRepo) GetPasswordByUsername(ctx context.Context, name string) (string, error) {
	hash, ok := m.users[name]
	if !ok {
		return "", apperrors.ErrUserNotFound
	}
	return hash, nil
}

type MockLoginBlocker struct {
	blocked map[string]bool
}

func (m *MockLoginBlocker) IsBlocked(ctx context.Context, username string) bool {
	return m.blocked[username]
}

func (m *MockLoginBlocker) AddFail(ctx context.Context, username string) {
	m.blocked[username] = true
}

func (m *MockLoginBlocker) Reset(ctx context.Context, username string) {
	delete(m.blocked, username)
}

func TestLogin(t *testing.T) {
	ctx := context.Background()

	// hash validation
	hash, _ := bcrypt.GenerateFromPassword([]byte("rahasia123"), bcrypt.DefaultCost)

	repo := &MockUserRepo{
		users: map[string]string{
			"yusran": string(hash),
		},
	}

	blocker := &MockLoginBlocker{
		blocked: make(map[string]bool),
	}

	service := NewAuthService(repo, blocker)

	// --- valid login ---
	token, err := service.Login(ctx, "yusran", "rahasia123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if token == "" {
		t.Fatalf("expected token, got empty string")
	}

	// --- invalid password ---
	_, err = service.Login(ctx, "yusran", "wrongpassword")
	if err == nil {
		t.Fatalf("expected error for wrong password")
	}

	// --- non-existent user ---
	_, err = service.Login(ctx, "bob", "rahasia123")
	if err == nil {
		t.Fatalf("expected error for unknown user")
	}
}
