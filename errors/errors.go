// Package errors defines the typed error hierarchy returned by the Marqeta
// SDK. All API errors are represented by *Error, which implements the
// standard error interface and supports errors.Is / errors.As via sentinel
// kinds and the Unwrap-free comparison helpers below.
package errors

import (
	"fmt"
	"time"
)

// Kind classifies an Error by the condition that produced it. Callers
// should switch on Kind (or use the Is* helper methods) rather than
// inspecting HTTPStatus directly, since Kind also covers non-HTTP failures
// such as network errors and response decode failures.
type Kind int

const (
	// KindUnknown is the zero value and should not normally be observed.
	KindUnknown Kind = iota
	// KindValidation indicates a 400 or 422 response: one or more request
	// fields were invalid. FieldErrors will usually be populated.
	KindValidation
	// KindAuthentication indicates a 401 response: credentials are missing
	// or invalid.
	KindAuthentication
	// KindAuthorization indicates a 403 response: the caller is
	// authenticated but lacks permission for the operation.
	KindAuthorization
	// KindNotFound indicates a 404 response.
	KindNotFound
	// KindConflict indicates a 409 response, e.g. a duplicate token.
	KindConflict
	// KindRateLimit indicates a 429 response. RetryAfter may be populated.
	KindRateLimit
	// KindServer indicates a 5xx response from Marqeta.
	KindServer
	// KindNetwork indicates the request could not be completed due to a
	// transport-level failure (DNS, connection refused, TLS, timeout, a
	// context cancellation, etc).
	KindNetwork
	// KindDecode indicates a response body could not be decoded as JSON.
	KindDecode
	// KindAPI is a catch-all for HTTP error statuses that don't map to a
	// more specific Kind above.
	KindAPI
)

// String returns a human-readable name for k.
func (k Kind) String() string {
	switch k {
	case KindValidation:
		return "validation_error"
	case KindAuthentication:
		return "authentication_error"
	case KindAuthorization:
		return "authorization_error"
	case KindNotFound:
		return "not_found"
	case KindConflict:
		return "conflict_error"
	case KindRateLimit:
		return "rate_limit_error"
	case KindServer:
		return "server_error"
	case KindNetwork:
		return "network_error"
	case KindDecode:
		return "decode_error"
	case KindAPI:
		return "api_error"
	default:
		return "unknown_error"
	}
}

// FieldError describes a single field-level validation failure returned by
// the Marqeta API.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

// Error is the error type returned by every SDK call that can fail. It
// implements the standard error interface and carries structured detail
// about what went wrong.
//
// Use [Is] or the Kind field to branch on the error category:
//
//	if errors.Is(err, errors.KindRateLimit) {
//	    time.Sleep(marqErr.RetryAfter)
//	}
type Error struct {
	// Kind classifies the error. Always set.
	Kind Kind
	// Message is a human-readable description of the failure.
	Message string
	// HTTPStatus is the HTTP status code, if the error originated from an
	// HTTP response. Zero for network/decode errors that never received a
	// response.
	HTTPStatus int
	// Code is the Marqeta-specific error code (e.g. "400040"), if present.
	Code string
	// RequestID is the value of the X-Request-Id response header, if
	// present. Include this when contacting Marqeta support.
	RequestID string
	// FieldErrors contains field-level validation failures. Populated only
	// for KindValidation errors when the response body included them.
	FieldErrors []FieldError
	// Retryable reports whether the SDK considers this error safe to retry
	// (e.g. rate limits, server errors, transient network failures).
	Retryable bool
	// RetryAfter is the server-suggested wait duration before retrying,
	// parsed from the Retry-After header. Zero if not present.
	RetryAfter time.Duration
	// Raw holds the raw decoded response body (for API errors) or the
	// underlying error (for network/decode errors), for callers who need
	// access beyond the structured fields above.
	Raw any
	// cause is the underlying error, if any (e.g. a *url.Error from the
	// HTTP transport). Exposed via Unwrap so errors.Is/As work transitively.
	cause error
}

// Error implements the error interface.
func (e *Error) Error() string {
	switch {
	case e.HTTPStatus != 0 && e.Code != "":
		return fmt.Sprintf("marqeta: %s (http %d, code %s): %s", e.Kind, e.HTTPStatus, e.Code, e.Message)
	case e.HTTPStatus != 0:
		return fmt.Sprintf("marqeta: %s (http %d): %s", e.Kind, e.HTTPStatus, e.Message)
	default:
		return fmt.Sprintf("marqeta: %s: %s", e.Kind, e.Message)
	}
}

// Unwrap returns the underlying cause, if any, allowing errors.Is and
// errors.As to traverse into transport-level errors (e.g. context.DeadlineExceeded).
func (e *Error) Unwrap() error {
	return e.cause
}

// Is reports whether target is a Kind that matches e.Kind, enabling
// errors.Is(err, errors.KindNotFound)-style checks without a type
// assertion. This makes Kind itself usable as a sentinel via errors.Is.
func (e *Error) Is(target error) bool {
	k, ok := target.(kindSentinel)
	return ok && e.Kind == k.Kind
}

// kindSentinel adapts a Kind value into something comparable via errors.Is.
type kindSentinel struct{ Kind }

// Error implements the error interface for kindSentinel so that Kind values
// can be passed directly to errors.Is, e.g.:
//
//	errors.Is(err, errors.KindNotFound.Sentinel())
func (k kindSentinel) Error() string { return k.Kind.String() }

// Sentinel returns an error value suitable for use with the standard
// library's errors.Is, matching any *Error with this Kind.
//
//	if errors.Is(err, marqerr.KindRateLimit.Sentinel()) { ... }
func (k Kind) Sentinel() error { return kindSentinel{k} }
