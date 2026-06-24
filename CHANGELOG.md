# Changelog

## v1.0.0 - Initial Release

### Added

#### Core SDK
- Complete Marqeta Core API support (~20 resources)
- Credit platform support (21 resources)
- DiVA analytics support (18 Core views + 10 Credit views)
- Unified client for Core, Credit, and DiVA APIs
- Configurable HTTP transport and authentication

#### Pagination
- Generic `pagination.Page[T]` abstraction
- Go 1.25 `iter.Seq2` iterator support
- `pagination.All()` for lazy record streaming
- `pagination.Pages()` for page-by-page iteration
- `pagination.Collect()` for loading all records into memory
- `pagination.Take()` for fetching the first N records

#### Reliability
- Automatic retries for rate limits (429), server errors (5xx), and network failures
- Exponential backoff with configurable delays
- Optional jitter support
- `Retry-After` header handling

#### Error Handling
- Structured `marqerr.Error` type
- Error classification via `Kind`
- Support for validation, authentication, authorization, not found, conflict, rate limit, server, network, and decode errors
- Full compatibility with `errors.Is()` and `errors.As()`

#### Webhooks
- Webhook signature verification
- Event parsing helpers
- Transaction event detection
- Card transition event detection

#### Gateway JIT Funding
- JIT request parsing helpers
- Approval response builders
- Decline response builders
- Actionability checks
- Convenience helpers for amount and user extraction

#### Credit Platform
- Credit account management
- Credit balance retrieval
- Credit payment creation
- Credit payment pagination support

#### DiVA Analytics
- Streaming access to Core analytics views
- Streaming access to Credit analytics views
- Collection helpers for bulk retrieval

#### Observability
- Request telemetry hooks
- Response telemetry hooks
- Retry telemetry hooks
- Integration support for logging and APM platforms

#### Configuration
- Custom base URL support
- Custom HTTP client support
- Configurable retry behavior
- Default header injection
- Telemetry callback registration

#### Quality
- Zero external dependencies
- Standard library only
- Full race-detector test coverage
- Go 1.25+ support
- Production-ready API surface

### Documentation
- Comprehensive README
- Quick-start examples
- Pagination guide
- Error handling guide
- Webhook integration guide
- JIT funding examples
- Credit platform examples
- DiVA analytics examples
- Telemetry integration examples
