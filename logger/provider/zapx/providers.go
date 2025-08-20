package zapx

import (
	"go.uber.org/zap/zapcore"
)

// Provider là strategy để build một zapcore.Core từ Config
type Provider interface {
	Provide(cfg *Config, encCfg zapcore.EncoderConfig, lvl zapcore.Level) (zapcore.Core, error)
}

var registry []Provider

// Register đăng ký một Provider mới
func Register(p Provider) {
	registry = append(registry, p)
}