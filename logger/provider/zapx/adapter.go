package zapx

import (
	"context"
	"github.com/HoangAnhNguyen269/kit/logger"
	"go.opentelemetry.io/otel/trace"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// đảm bảo zapAdapter implements Logger
var _ logger.Logger = (*zapAdapter)(nil)

type zapAdapter struct {
	zl *zap.Logger
}

// New khởi zapAdapter dựa trên tất cả Providers đã đăng ký,
// chỉ dùng Zap header để lấy caller, không dùng runtime.Caller manually.
func New(cfg *logger.Config) (logger.Logger, error) {
	return NewWithRegistry(cfg, DefaultProviderRegistry())
}

// NewWithRegistry tạo logger với custom provider registry
func NewWithRegistry(cfg *logger.Config, registry *ProviderRegistry) (logger.Logger, error) {
	encCfg := zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
	}

	lvl := toZapLevel(cfg.Level)
	cores, err := registry.BuildCores(cfg, encCfg, lvl)
	if err != nil {
		return nil, err
	}

	// fallback: ít nhất 1 console core nếu chưa có gì
	if len(cores) == 0 {
		cores = append(cores, zapcore.NewCore(
			zapcore.NewConsoleEncoder(encCfg),
			zapcore.Lock(os.Stdout),
			lvl,
		))
	}

	zl := zap.New(
		zapcore.NewTee(cores...),
		zap.AddCaller(),
		zap.AddStacktrace(zapcore.ErrorLevel),
		zap.AddCallerSkip(2),
	)
	return &zapAdapter{zl: zl}, nil
}

func toZapLevel(l logger.Level) zapcore.Level {
	switch l {
	case logger.DebugLevel:
		return zapcore.DebugLevel
	case logger.InfoLevel:
		return zapcore.InfoLevel
	case logger.WarnLevel:
		return zapcore.WarnLevel
	case logger.ErrorLevel:
		return zapcore.ErrorLevel
	default:
		return zapcore.InfoLevel
	}
}

func (l *zapAdapter) Sync() error {
	return l.zl.Sync()
}

func (l *zapAdapter) With(fields ...logger.Field) logger.Logger {
	return &zapAdapter{zl: l.zl.With(toZapFields(fields...)...)}
}

func (l *zapAdapter) WithContext(ctx context.Context) logger.Logger {
	var fs []logger.Field
	// user_id / request_id nếu có
	if rid := ctx.Value("request_id"); rid != nil {
		fs = append(fs, logger.Any("request_id", rid))
	}
	if uid := ctx.Value("user_id"); uid != nil {
		fs = append(fs, logger.Any("user_id", uid))
	}
	// trace_id, span_id từ OTel
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		fs = append(fs,
			logger.String("trace_id", sc.TraceID().String()),
			logger.String("span_id", sc.SpanID().String()),
		)
	}
	return l.With(fs...)
}

func (l *zapAdapter) Debug(msg string, fields ...logger.Field) {
	l.log(zapcore.DebugLevel, msg, fields...)
}
func (l *zapAdapter) Info(msg string, fields ...logger.Field) {
	l.log(zapcore.InfoLevel, msg, fields...)
}
func (l *zapAdapter) Warn(msg string, fields ...logger.Field) {
	l.log(zapcore.WarnLevel, msg, fields...)
}
func (l *zapAdapter) Error(msg string, fields ...logger.Field) {
	l.log(zapcore.ErrorLevel, msg, fields...)
}

// log chỉ truyền fields, không tự chèn file/line nữa
func (l *zapAdapter) log(level zapcore.Level, msg string, fields ...logger.Field) {
	zf := toZapFields(fields...)
	switch level {
	case zapcore.DebugLevel:
		l.zl.Debug(msg, zf...)
	case zapcore.InfoLevel:
		l.zl.Info(msg, zf...)
	case zapcore.WarnLevel:
		l.zl.Warn(msg, zf...)
	case zapcore.ErrorLevel:
		l.zl.Error(msg, zf...)
	case zapcore.FatalLevel:
		l.zl.Fatal(msg, zf...)
	}
}

func toZapFields(fields ...logger.Field) []zap.Field {
	out := make([]zap.Field, 0, len(fields))
	for _, f := range fields {
		out = append(out, zap.Any(f.Key, f.Value))
	}
	return out
}
