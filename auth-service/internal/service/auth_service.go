package service

import (
	"context"
	"database/sql"

	"github.com/92lucky/auth-service/configs"
	"github.com/92lucky/auth-service/internal/apperrors"
	"github.com/92lucky/auth-service/internal/repository"
	"github.com/92lucky/auth-service/pkg/util"
	"golang.org/x/crypto/bcrypt"
)


type LoginBlockerInterface interface {
	IsBlocked(ctx context.Context, username string) bool
	AddFail(ctx context.Context, username string)
	Reset(ctx context.Context, username string)
}

// ------------------------------
// AuthService
// ------------------------------
type AuthService struct {
	UserRepo     repository.UserRepoInterface
	LoginBlocker LoginBlockerInterface
}

// ------------------------------
// Constructor
// ------------------------------
func NewAuthService(repo repository.UserRepoInterface, blocker LoginBlockerInterface) *AuthService {
	return &AuthService{
		UserRepo:     repo,
		LoginBlocker: blocker,
	}
}

// ------------------------------
// Register
// ------------------------------
func (s *AuthService) Register(ctx context.Context, username, password string) error {
	if username == "" || password == "" {
		return apperrors.New(
			"auth.register.validate",
			apperrors.KindValidation,
			400,
			nil,
			"username dan password wajib diisi",
		)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return apperrors.New(
			"auth.register.hash",
			apperrors.KindUnknown,
			500,
			err,
			"gagal memproses password",
		)
	}

	err = s.UserRepo.CreateUser(ctx, username, string(hash))
	if err != nil {
		if err == apperrors.ErrUserExist {
			return apperrors.New(
				"auth.register.exists",
				apperrors.KindDatabase,
				409,
				err,
				"user sudah terdaftar",
			)
		}

		return apperrors.New(
			"auth.register.db",
			apperrors.KindDatabase,
			500,
			err,
			"gagal membuat user",
		)
	}

	return nil
}

// ------------------------------
// Login
// ------------------------------
func (s *AuthService) Login(ctx context.Context, username, password string) (string, error) {
	// 1. Cek apakah sedang di-block
	if s.LoginBlocker.IsBlocked(ctx, username) {
		return "", apperrors.New(
			"auth.login.blocked",
			apperrors.KindAuth,
			429,
			nil,
			"terlalu banyak percobaan gagal, coba beberapa saat lagi",
		)
	}

	// 2. Ambil password hash dari DB
	storedHash, err := s.UserRepo.GetPasswordByUsername(ctx, username)
	if err != nil {
		if err == sql.ErrNoRows || err == apperrors.ErrUserNotFound {
			s.LoginBlocker.AddFail(ctx, username)
			return "", apperrors.New(
				"auth.login.notfound",
				apperrors.KindAuth,
				401,
				err,
				"username atau password salah",
			)
		}
		return "", apperrors.New(
			"auth.login.db",
			apperrors.KindDatabase,
			500,
			err,
			"gagal mengambil data user",
		)
	}

	// 3. Compare password
	if bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password)) != nil {
		s.LoginBlocker.AddFail(ctx, username)
		return "", apperrors.New(
			"auth.login.invalid",
			apperrors.KindAuth,
			401,
			nil,
			"username atau password salah",
		)
	}

	// Sukses → reset blok
	s.LoginBlocker.Reset(ctx, username)

	// 4. Generate token
	token, err := util.GenerateToken(username, configs.GetEnv().SecretJwt)
	if err != nil {
		return "", apperrors.New(
			"auth.login.token",
			apperrors.KindUnknown,
			500,
			err,
			"gagal membuat token",
		)
	}

	return token, nil
}
