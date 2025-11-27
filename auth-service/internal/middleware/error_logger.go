package middleware

import (
	"context"
	"errors"

	"github.com/92lucky/auth-service/configs"
	"github.com/92lucky/auth-service/internal/apperrors"
	"go.uber.org/zap"
)

func LogAppError(ctx context.Context, err error) {
	var e *apperrors.AppError

	if errors.As(err, &e) {
		configs.Logger.Error("app error",
			zap.String("op", e.Op),
			zap.String("kind", string(e.Kind)),
			zap.Int("status", e.Status),
			zap.String("message", e.Message),
			zap.Error(e.Err),
		)
		return
	}

	// default unknown error
	configs.Logger.Error("unknown error", zap.Error(err))
}
