package logger

import (
	"context"
	"time"
)

// Field là cặp key/value cho structured logging
type Field struct {
	Key   string
	Value interface{}
}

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

// Logger interface chỉ expose những gì business code cần
type Logger interface {
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)
	With(fields ...Field) Logger
	WithContext(ctx context.Context) Logger
	Sync() error
}