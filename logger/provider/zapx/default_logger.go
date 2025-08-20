package zapx

import (
	"fmt"
)

// DefaultConfig chỉ bật console+JSON ở mức Info
func DefaultConfig() *Config {
	return &Config{
		Level:          InfoLevel,
		JSON:           true,
		ConsoleEnabled: true,
		FileConfig:     nil,
		ElasticConfig:  nil,
	}
}

// NewDefaultLogger khởi một Logger dùng DefaultConfig và panic nếu lỗi
func NewDefaultLogger() Logger {
	// Dùng zap adapter (provider/zapx) với DefaultConfig()
	log, err := New(DefaultConfig())
	if err != nil {
		panic(fmt.Sprintf("failed to create default logger: %v", err))
	}
	return log
}