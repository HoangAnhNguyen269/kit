package zapx

import (
	"context"
	"go.opentelemetry.io/otel/trace"
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Field là cặp key/value cho structured logging
type Field struct {
	Key   string
	Value interface{}
}

// Logger interface
type Logger interface {
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)
	With(fields ...Field) Logger
	WithContext(ctx context.Context) Logger
	Sync() error
}

// Level định nghĩa cấp độ log
type Level string

const (
	DebugLevel Level = "debug"
	InfoLevel  Level = "info"
	WarnLevel  Level = "warn"
	ErrorLevel Level = "error"
)

// FileConfig chứa cấu hình khi ghi ra file
type FileConfig struct {
	Filename   string // đường dẫn file log
	MaxSize    int    // MB
	MaxBackups int
	MaxAge     int  // ngày
	Compress   bool // nén file cũ
}

// ElasticConfig chứa cấu hình khi đẩy log vào Elasticsearch
type ElasticConfig struct {
	URL   string // ví dụ "http://es.local:9200"
	Index string // ví dụ "app-logs"
}

// Config gom tất cả option cho các sink
type Config struct {
	Level          Level
	JSON           bool           // true: JSON encoder; false: console encoder
	ConsoleEnabled bool           // bật console sink
	FileConfig     *FileConfig    // nếu != nil thì thêm file sink
	ElasticConfig  *ElasticConfig // nếu != nil thì thêm ES sink
}

// Helper functions
func String(key, val string) Field    { return Field{key, val} }
func Int(key string, val int) Field   { return Field{key, val} }
func Bool(key string, val bool) Field { return Field{key, val} }
func Any(key string, val interface{}) Field {
	return Field{key, val}
}
func Duration(key string, val time.Duration) Field {
	return Field{key, val}
}
func Time(key string, val time.Time) Field {
	return Field{key, val}
}

// đảm bảo zapAdapter implements Logger
var _ Logger = (*zapAdapter)(nil)

type zapAdapter struct {
	zl *zap.Logger
}

// New khởi zapAdapter dựa trên tất cả Providers đã đăng ký,
// chỉ dùng Zap header để lấy caller, không dùng runtime.Caller manually.
func New(cfg *Config) (Logger, error) {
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
	var cores []zapcore.Core

	for _, p := range registry {
		core, err := p.Provide(cfg, encCfg, lvl)
		if err != nil {
			return nil, err
		}
		if core != nil {
			cores = append(cores, core)
		}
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
		zap.AddCaller(), // bật caller header
		zap.AddStacktrace(zapcore.ErrorLevel),
		zap.AddCallerSkip(2), // bỏ qua 1 frame adapter, để Zap tự trỏ đến business code
	)
	return &zapAdapter{zl: zl}, nil
}

func toZapLevel(l Level) zapcore.Level {
	switch l {
	case DebugLevel:
		return zapcore.DebugLevel
	case InfoLevel:
		return zapcore.InfoLevel
	case WarnLevel:
		return zapcore.WarnLevel
	case ErrorLevel:
		return zapcore.ErrorLevel
	default:
		return zapcore.InfoLevel
	}
}

func (l *zapAdapter) Sync() error {
	return l.zl.Sync()
}

func (l *zapAdapter) With(fields ...Field) Logger {
	return &zapAdapter{zl: l.zl.With(toZapFields(fields...)...)}
}

func (l *zapAdapter) WithContext(ctx context.Context) Logger {
	var fs []Field
	// user_id / request_id nếu có
	if rid := ctx.Value("request_id"); rid != nil {
		fs = append(fs, Any("request_id", rid))
	}
	if uid := ctx.Value("user_id"); uid != nil {
		fs = append(fs, Any("user_id", uid))
	}
	// trace_id, span_id từ OTel
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		fs = append(fs,
			String("trace_id", sc.TraceID().String()),
			String("span_id", sc.SpanID().String()),
		)
	}
	return l.With(fs...)
}

func (l *zapAdapter) Debug(msg string, fields ...Field) {
	l.log(zapcore.DebugLevel, msg, fields...)
}
func (l *zapAdapter) Info(msg string, fields ...Field) {
	l.log(zapcore.InfoLevel, msg, fields...)
}
func (l *zapAdapter) Warn(msg string, fields ...Field) {
	l.log(zapcore.WarnLevel, msg, fields...)
}
func (l *zapAdapter) Error(msg string, fields ...Field) {
	l.log(zapcore.ErrorLevel, msg, fields...)
}

// log chỉ truyền fields, không tự chèn file/line nữa
func (l *zapAdapter) log(level zapcore.Level, msg string, fields ...Field) {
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

func toZapFields(fields ...Field) []zap.Field {
	out := make([]zap.Field, 0, len(fields))
	for _, f := range fields {
		out = append(out, zap.Any(f.Key, f.Value))
	}
	return out
}