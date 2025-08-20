package zapx

import (
	"os"

	"go.uber.org/zap/zapcore"
)

type consoleProvider struct{}

func (consoleProvider) Provide(cfg *Config, encCfg zapcore.EncoderConfig, lvl zapcore.Level) (zapcore.Core, error) {
	if !cfg.ConsoleEnabled {
		return nil, nil
	}
	enc := zapcore.NewConsoleEncoder(encCfg)
	return zapcore.NewCore(enc, zapcore.Lock(os.Stdout), lvl), nil
}

func init() {
	Register(consoleProvider{})
}