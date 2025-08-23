# Changelog

All notable changes to this project will be documented in this file.

## [2.0.0] - 2025-01-24

### 🚀 Major New Features

#### Lifecycle & Flush Management
- **BREAKING**: Added `Close(ctx context.Context) error` method to `Logger` interface
- Graceful shutdown with proper resource cleanup
- Elasticsearch bulk indexer graceful shutdown
- File sink buffer flushing
- Zap logger sync with error handling for non-seekable files

#### Ergonomic Constructors
- Added `NewDevelopment(opts ...Option)` with development-optimized defaults
- Added `NewProduction(opts ...Option)` with production-optimized defaults
- Environment-specific configuration presets
- Functional options pattern for flexible configuration

#### Sampling & Rate Control
- Zap-style sampling with configurable Initial/Thereafter rates
- Default production sampling: Initial=100, Thereafter=100
- Development mode: no sampling by default
- Per-environment sampling configuration

#### Elasticsearch Bulk Delivery
- **Production-grade**: Uses `github.com/elastic/go-elasticsearch/v8/esutil.BulkIndexer`
- **Configurable indexing**: Date-based index patterns (e.g., `logs-%Y.%m.%d`)
- **Reliable delivery**: Bounded queue with overflow handling
- **Retry logic**: Exponential backoff with jitter on 429/5xx errors
- **Dead Letter Queue**: Optional append-only DLQ file for failed documents
- **Multiple auth modes**: API Key, Basic Auth, Service Token, Cloud ID
- **TLS support**: CA cert, client certificates, configurable verification

#### Context & OpenTelemetry Integration
- Enhanced context helpers: `FromContext(ctx)`, `ContextWithLogger(ctx, logger)`
- Automatic trace_id/span_id extraction from OpenTelemetry spans
- Configurable request/user ID extraction from headers and context
- HTTP middleware for automatic header extraction
- Default header names: `X-Request-ID`, `X-User-ID`

#### Field Helpers Enhancement
- **New F helpers**: `F.String()`, `F.Int()`, `F.Bool()`, `F.Err()`, `F.Duration()`, `F.Any()`
- **Backward compatible**: Original helpers still available
- **Standardized keys**: `ts`, `level`, `msg`, `service`, `env`, `trace_id`, `span_id`
- **Error helper**: `F.Err(err)` with automatic error field naming

#### Prometheus Metrics
- **Built-in observability**: 5 key metrics for production monitoring
- **Auto-registration**: Optional automatic registration with `prometheus.DefaultRegisterer`
- **Manual registration**: Export collectors for custom registry setup
- **Metrics included**:
  - `logs_written_total{level,sink}` - Log messages written counter
  - `logs_dropped_total{sink,reason}` - Dropped messages counter
  - `es_bulk_retries_total{reason}` - Elasticsearch retry counter
  - `es_queue_depth{service}` - Queue depth gauge
  - `es_bulk_latency_seconds{operation,status}` - Bulk operation latency histogram

#### Time Format Configuration
- **Configurable timestamps**: Support for custom Go layouts
- **Default**: RFC3339Nano format
- **Environment defaults**: UTC for production, local time for development
- **Format options**: RFC3339, RFC3339Nano, or custom layout strings

### 🔧 Configuration Enhancements

#### New Configuration Types
- `Sampling` - Log sampling configuration
- `Retry` - Exponential backoff retry configuration  
- `FileSink` - Enhanced file output configuration
- `ElasticSink` - Comprehensive Elasticsearch configuration
- `ContextKeys` - Context value extraction configuration
- `MetricsOptions` - Prometheus metrics configuration
- `Options` - Unified configuration structure

#### Functional Options
- `WithService(string)` - Set service name
- `WithLevel(string)` - Configure log level
- `WithSampling(Sampling)` - Configure sampling rates
- `WithFile(FileSink)` - File output configuration
- `WithElastic(ElasticSink)` - Elasticsearch output configuration
- `WithMetrics(MetricsOptions)` - Metrics configuration
- `WithContext(ContextKeys)` - Context extraction configuration

### 🏗️ Architecture Improvements

#### Import Cycle Resolution
- **Builder pattern**: Eliminated circular dependencies
- **Plugin architecture**: Provider registration system
- **Clean separation**: Interface vs implementation boundaries

#### Enhanced Provider System
- **Modular cores**: File, Console, Elasticsearch cores
- **Resource management**: Proper closer registration and cleanup
- **Error handling**: Graceful degradation and fallback behavior

### 📚 Documentation

#### Comprehensive README
- **Migration guide**: Clear v1 to v2 upgrade path
- **Quick start**: Development and production examples
- **Configuration reference**: Complete options documentation
- **Integration examples**: OpenTelemetry, HTTP middleware, Prometheus
- **Troubleshooting**: Common issues and solutions

#### Examples and Patterns
- Production-ready HTTP middleware
- OpenTelemetry trace correlation
- Prometheus metrics integration (auto and manual)
- Elasticsearch authentication and TLS
- Comprehensive error handling patterns

### 🧪 Testing

#### Comprehensive Test Suite
- **Unit tests**: All new functionality covered
- **Race detection**: Concurrent logging safety verified
- **Integration tests**: End-to-end scenarios
- **Performance tests**: Memory and CPU benchmarks
- **Error scenarios**: Failure mode validation

#### Test Coverage
- Constructor behavior validation
- Sampling rate verification
- Context extraction testing
- Metrics collection validation
- Concurrent logging safety (1000+ goroutines)

### 💔 Breaking Changes

1. **Logger Interface**: Added `Close(ctx context.Context) error` method
   - **Migration**: Add `defer log.Close(context.Background())` after logger creation
   
2. **Field Structure**: Changed `Field.Value` to `Field.Val` (type: `any`)
   - **Migration**: No code changes needed (backward compatible)

3. **Import Requirement**: Must import provider package
   - **Migration**: Add `_ "github.com/HoangAnhNguyen269/kit/logger/provider/zapx"`

### 🔄 Backward Compatibility

- **Legacy Config**: `MustNew(cfg *Config)` still supported
- **Field Helpers**: Original functions (`String`, `Int`, etc.) still available
- **Interface**: All existing methods preserved
- **Behavior**: Default logging behavior unchanged

### 📊 Performance Improvements

- **Zero-allocation field helpers** where possible
- **Efficient logger chaining** without duplication
- **Optimized Elasticsearch batching** with configurable thresholds
- **Smart sampling** to reduce overhead in high-throughput scenarios

### 🔒 Security Enhancements

- **TLS support** for Elasticsearch with certificate validation
- **Credential handling** for multiple authentication methods
- **Secure defaults** for production environments
- **Input validation** for all configuration parameters

## [1.0.0] - Previous Version

### Features
- Basic structured logging
- Console and file outputs
- Simple Elasticsearch integration
- OpenTelemetry context support
- Basic field helpers

---

**Migration from v1 to v2**: See README.md for detailed migration guide.