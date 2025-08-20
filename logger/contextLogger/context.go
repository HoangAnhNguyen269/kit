package contextLogger

import (
	"context"
	"github.com/HoangAnhNguyen269/kit/logger"
)

type ctxKey struct{}

// WithLogger chôn Logger vào context
func WithLogger(ctx context.Context, log logger.Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, log)
}

// FromContext lấy Logger từ context, fallback về default nếu không có
func FromContext(ctx context.Context) logger.Logger {
	if l, ok := ctx.Value(ctxKey{}).(logger.Logger); ok && l != nil {
		return l.WithContext(ctx)
	}
	// Use the default config from the logger package
	return logger.MustNew(logger.DefaultConfig()).WithContext(ctx)
}