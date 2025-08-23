# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Development Commands

```bash
# Navigate to the logger module
cd logger/

# Run tests for the logger module
go test ./...

# Run tests with verbose output and race detection
go test -v -race ./...

# Run specific test
go test -v -run TestFunctionName ./...

# Build the module
go build ./...

# Download and tidy dependencies
go mod tidy

# Install/update dependencies
go get -u ./...

# Format code
go fmt ./...

# Check code with vet
go vet ./...
```

## Repository Architecture

This is a Go kit/library monorepo containing reusable modules. Module path: `github.com/HoangAnhNguyen269/kit/logger`

Currently contains:

### Logger Module (`/logger/`)
A structured logging library with multiple output providers:

**Core Architecture:**
- `interface.go` - Defines the main `Logger` interface and structured `Field` types
- `config.go` - Configuration types for log levels, file rotation, and Elasticsearch
- `new.go` - Factory functions and adapter pattern bridging public interface to internal implementation

**Provider Pattern:**
- Uses adapter pattern via `loggerAdapter` in `new.go` to bridge public interface to zapx provider
- Internal implementation in `/provider/zapx/` handles actual Zap logger configuration
- Supports multiple sinks: Console, File (with rotation via lumberjack), Elasticsearch
- Individual provider files: `console_provider.go`, `file_provider.go`, `elastic_provider.go`

**Context Integration:**
- `/contextLogger/` provides context-aware logging with automatic trace/span extraction
- Integrates with OpenTelemetry for distributed tracing
- Supports request_id and user_id extraction from context

**Key Design Patterns:**
- Interface segregation: Public API only exposes business-needed methods
- Provider abstraction: Internal zapx implementation can be swapped without changing public API
- Configuration composition: Modular config with optional file/elastic outputs
- Field-based structured logging with type-safe helper functions

## Go Version Requirements

- Requires Go 1.22+ (as specified in go.mod)
- Uses Go modules for dependency management

## Key Dependencies

- `go.uber.org/zap` - Core logging implementation
- `github.com/elastic/go-elasticsearch/v8` - Elasticsearch integration
- `go.opentelemetry.io/otel/trace` - OpenTelemetry tracing
- `gopkg.in/natefinch/lumberjack.v2` - Log file rotation