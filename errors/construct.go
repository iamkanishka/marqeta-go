package errors

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// rawErrorBody mirrors the JSON shape Marqeta uses for error responses. All
// fields are optional since the exact shape varies by endpoint and status.
type rawErrorBody struct {
	ErrorCode    string          `json:"error_code"`
	Code         string          `json:"code"`
	ErrorMessage string          `json:"error_message"`
	Message      string          `json:"message"`
	Detail       string          `json:"detail"`
	Errors       []rawFieldError `json:"errors"`
}

type rawFieldError struct {
	Field   string `json:"field"`
	Path    string `json:"path"`
	Message string `json:"message"`
	Detail  string `json:"detail"`
	Code    string `json:"code"`
}

func defaultMessage(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "Bad request"
	case http.StatusUnauthorized:
		return "Unauthorized — check your credentials"
	case http.StatusForbidden:
		return "Forbidden — insufficient permissions"
	case http.StatusNotFound:
		return "Resource not found"
	case http.StatusConflict:
		return "Conflict — resource already exists or is in an incompatible state"
	case http.StatusUnprocessableEntity:
		return "Unprocessable entity"
	case http.StatusTooManyRequests:
		return "Rate limit exceeded"
	case http.StatusInternalServerError:
		return "Internal server error"
	case http.StatusBadGateway:
		return "Bad gateway"
	case http.StatusServiceUnavailable:
		return "Service unavailable"
	case http.StatusGatewayTimeout:
		return "Gateway timeout"
	default:
		return fmt.Sprintf("Unexpected HTTP status %d", status)
	}
}

func kindFromStatus(status int) Kind {
	switch {
	case status == http.StatusBadRequest, status == http.StatusUnprocessableEntity:
		return KindValidation
	case status == http.StatusUnauthorized:
		return KindAuthentication
	case status == http.StatusForbidden:
		return KindAuthorization
	case status == http.StatusNotFound:
		return KindNotFound
	case status == http.StatusConflict:
		return KindConflict
	case status == http.StatusTooManyRequests:
		return KindRateLimit
	case status >= 500:
		return KindServer
	default:
		return KindAPI
	}
}

func retryableForStatus(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}

// FromResponse builds an *Error from an HTTP response status, headers, and
// raw (already-read) body bytes. If body is valid JSON matching Marqeta's
// error shape, structured fields (Code, Message, FieldErrors) are
// populated; otherwise the trimmed raw body text is used as the message.
func FromResponse(status int, header http.Header, body []byte) *Error {
	requestID := header.Get("X-Request-Id")

	e := &Error{
		Kind:       kindFromStatus(status),
		HTTPStatus: status,
		RequestID:  requestID,
		Retryable:  retryableForStatus(status),
	}

	if status == http.StatusTooManyRequests {
		if ra := header.Get("Retry-After"); ra != "" {
			if secs, err := strconv.Atoi(ra); err == nil {
				e.RetryAfter = time.Duration(secs) * time.Second
			}
		}
	}

	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" {
		e.Message = defaultMessage(status)
		return e
	}

	var raw rawErrorBody
	if err := json.Unmarshal(body, &raw); err != nil {
		// Not JSON (or not an object): use the trimmed text as the message
		// and store the raw bytes for callers who want them.
		e.Message = trimmed
		e.Raw = trimmed
		return e
	}

	e.Code = firstNonEmpty(raw.ErrorCode, raw.Code)
	e.Message = firstNonEmpty(raw.ErrorMessage, raw.Message, raw.Detail, defaultMessage(status))
	e.Raw = raw

	for _, fe := range raw.Errors {
		e.FieldErrors = append(e.FieldErrors, FieldError{
			Field:   firstNonEmpty(fe.Field, fe.Path),
			Message: firstNonEmpty(fe.Message, fe.Detail),
			Code:    fe.Code,
		})
	}

	return e
}

// FromCause wraps a transport-level error (DNS failure, connection refused,
// timeout, context cancellation, TLS error, etc.) into a *Error with
// Kind == KindNetwork. The original error remains accessible via
// errors.Unwrap / errors.As.
func FromCause(message string, cause error) *Error {
	return &Error{
		Kind:      KindNetwork,
		Message:   message,
		Retryable: true,
		Raw:       cause,
		cause:     cause,
	}
}

// FromDecodeError wraps a JSON decoding failure into a *Error with
// Kind == KindDecode. Decode errors are never retryable: retrying an
// unparseable response will not produce a different result.
func FromDecodeError(message string, cause error) *Error {
	return &Error{
		Kind:      KindDecode,
		Message:   message,
		Retryable: false,
		Raw:       cause,
		cause:     cause,
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
