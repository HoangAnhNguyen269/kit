# Logger Kit

A reusable Go logger library with structured logging support, multiple output providers, and context integration.

## Installation

```bash
go get github.com/HoangAnhNguyen269/kit/logger
```

## Features

- **Structured logging** with typed fields
- **Multiple providers**: Console, File, Elasticsearch
- **Context integration** with request/user ID and OpenTelemetry tracing
- **Configurable outputs** with JSON or console encoding
- **Log rotation** with lumberjack for file outputs
- **Elasticsearch integration** for centralized logging

## Usage

### Basic Usage

```go
package main

import (
    "github.com/HoangAnhNguyen269/kit/logger"
)

func main() {
    // Use default configuration (console output, JSON format, Info level)
    log := logger.MustNew(logger.DefaultConfig())
    defer log.Sync()

    log.Info("Application started")
    log.Error("Something went wrong", logger.String("error", "connection failed"))
}
```

### Custom Configuration

```go
cfg := &logger.Config{
    Level:          logger.DebugLevel,
    JSON:           true,
    ConsoleEnabled: true,
    FileConfig: &logger.FileConfig{
        Filename:   "app.log",
        MaxSize:    100, // MB
        MaxBackups: 3,
        MaxAge:     28, // days
        Compress:   true,
    },
    ElasticConfig: &logger.ElasticConfig{
        URL:   "http://localhost:9200",
        Index: "app-logs",
    },
}

log, err := logger.New(cfg)
if err != nil {
    panic(err)
}
defer log.Sync()
```

### Using with Context

```go
import (
    "context"
    "github.com/HoangAnhNguyen269/kit/logger"
    "github.com/HoangAnhNguyen269/kit/logger/contextLogger"
)

func main() {
    log := logger.MustNew(logger.DefaultConfig())
    
    // Store logger in context
    ctx := contextLogger.WithLogger(context.Background(), log)
    
    // Retrieve logger from context (automatically adds trace info)
    ctxLog := contextLogger.FromContext(ctx)
    ctxLog.Info("Request processed")
}
```

### Structured Fields

```go
log.Info("User action",
    logger.String("user_id", "12345"),
    logger.Int("attempts", 3),
    logger.Bool("success", true),
    logger.Duration("duration", time.Second*2),
    logger.Any("metadata", map[string]interface{}{"source": "api"}),
)
```

### Logger Chaining

```go
userLog := log.With(
    logger.String("user_id", "12345"),
    logger.String("session", "abc-def"),
)

userLog.Info("User logged in")
userLog.Warn("Password change attempted")
```

## Configuration Options

### Log Levels

- `logger.DebugLevel`
- `logger.InfoLevel`
- `logger.WarnLevel`
- `logger.ErrorLevel`

### File Configuration

```go
&logger.FileConfig{
    Filename:   "path/to/logfile.log",
    MaxSize:    100,  // Maximum size in MB before rotation
    MaxBackups: 5,    // Number of old files to retain
    MaxAge:     30,   // Maximum age in days
    Compress:   true, // Compress rotated files
}
```

### Elasticsearch Configuration

```go
&logger.ElasticConfig{
    URL:   "http://elasticsearch:9200",
    Index: "application-logs",
}
```

## Integration Features

- **OpenTelemetry**: Automatically includes trace_id and span_id from context
- **Request tracing**: Supports request_id and user_id from context values
- **Caller information**: Shows file and line number of log calls
- **Structured output**: JSON format suitable for log aggregation systems

## License

MIT License