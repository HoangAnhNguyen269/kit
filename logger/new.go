package logger

import (
	"context"
	"github.com/HoangAnhNguyen269/kit/logger/provider/zapx"
)

// New creates a new Logger instance using the zapx provider
func New(cfg *Config) (Logger, error) {
	zapCfg := &zapx.Config{
		Level:          zapx.Level(cfg.Level),
		JSON:           cfg.JSON,
		ConsoleEnabled: cfg.ConsoleEnabled,
	}
	
	if cfg.FileConfig != nil {
		zapCfg.FileConfig = &zapx.FileConfig{
			Filename:   cfg.FileConfig.Filename,
			MaxSize:    cfg.FileConfig.MaxSize,
			MaxBackups: cfg.FileConfig.MaxBackups,
			MaxAge:     cfg.FileConfig.MaxAge,
			Compress:   cfg.FileConfig.Compress,
		}
	}
	
	if cfg.ElasticConfig != nil {
		zapCfg.ElasticConfig = &zapx.ElasticConfig{
			URL:   cfg.ElasticConfig.URL,
			Index: cfg.ElasticConfig.Index,
		}
	}
	
	zapLogger, err := zapx.New(zapCfg)
	if err != nil {
		return nil, err
	}
	
	return &loggerAdapter{zap: zapLogger}, nil
}

// MustNew creates a new Logger instance using the zapx provider and panics on error
func MustNew(cfg *Config) Logger {
	l, err := New(cfg)
	if err != nil {
		panic(err)
	}
	return l
}

// loggerAdapter bridges between logger.Logger and zapx.Logger
type loggerAdapter struct {
	zap zapx.Logger
}

func (a *loggerAdapter) Debug(msg string, fields ...Field) {
	zapFields := make([]zapx.Field, len(fields))
	for i, f := range fields {
		zapFields[i] = zapx.Field{Key: f.Key, Value: f.Value}
	}
	a.zap.Debug(msg, zapFields...)
}

func (a *loggerAdapter) Info(msg string, fields ...Field) {
	zapFields := make([]zapx.Field, len(fields))
	for i, f := range fields {
		zapFields[i] = zapx.Field{Key: f.Key, Value: f.Value}
	}
	a.zap.Info(msg, zapFields...)
}

func (a *loggerAdapter) Warn(msg string, fields ...Field) {
	zapFields := make([]zapx.Field, len(fields))
	for i, f := range fields {
		zapFields[i] = zapx.Field{Key: f.Key, Value: f.Value}
	}
	a.zap.Warn(msg, zapFields...)
}

func (a *loggerAdapter) Error(msg string, fields ...Field) {
	zapFields := make([]zapx.Field, len(fields))
	for i, f := range fields {
		zapFields[i] = zapx.Field{Key: f.Key, Value: f.Value}
	}
	a.zap.Error(msg, zapFields...)
}

func (a *loggerAdapter) With(fields ...Field) Logger {
	zapFields := make([]zapx.Field, len(fields))
	for i, f := range fields {
		zapFields[i] = zapx.Field{Key: f.Key, Value: f.Value}
	}
	return &loggerAdapter{zap: a.zap.With(zapFields...)}
}

func (a *loggerAdapter) WithContext(ctx context.Context) Logger {
	return &loggerAdapter{zap: a.zap.WithContext(ctx)}
}

func (a *loggerAdapter) Sync() error {
	return a.zap.Sync()
}