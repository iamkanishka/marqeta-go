package errors_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	marqerr "github.com/iamkanishka/marqeta-go/errors"
)

func TestFromResponse_400_ValidationWithFieldErrors(t *testing.T) {
	header := http.Header{}
	header.Set("X-Request-Id", "req-abc-123")
	body := []byte(`{
		"error_code": "400040",
		"error_message": "Email is invalid",
		"errors": [{"field": "email", "message": "Must be a valid email"}]
	}`)

	err := marqerr.FromResponse(http.StatusBadRequest, header, body)

	if err.Kind != marqerr.KindValidation {
		t.Errorf("Kind = %v, want KindValidation", err.Kind)
	}
	if err.HTTPStatus != 400 {
		t.Errorf("HTTPStatus = %d, want 400", err.HTTPStatus)
	}
	if err.Code != "400040" {
		t.Errorf("Code = %q, want 400040", err.Code)
	}
	if err.Message != "Email is invalid" {
		t.Errorf("Message = %q, want %q", err.Message, "Email is invalid")
	}
	if err.RequestID != "req-abc-123" {
		t.Errorf("RequestID = %q, want req-abc-123", err.RequestID)
	}
	if err.Retryable {
		t.Error("Retryable = true, want false for validation errors")
	}
	if len(err.FieldErrors) != 1 {
		t.Fatalf("len(FieldErrors) = %d, want 1", len(err.FieldErrors))
	}
	if err.FieldErrors[0].Field != "email" || err.FieldErrors[0].Message != "Must be a valid email" {
		t.Errorf("FieldErrors[0] = %+v, unexpected", err.FieldErrors[0])
	}
}

func TestFromResponse_401_Authentication(t *testing.T) {
	err := marqerr.FromResponse(http.StatusUnauthorized, http.Header{}, []byte(`{"error_message":"Unauthorized"}`))
	if err.Kind != marqerr.KindAuthentication {
		t.Errorf("Kind = %v, want KindAuthentication", err.Kind)
	}
	if err.Retryable {
		t.Error("Retryable = true, want false")
	}
}

func TestFromResponse_403_Authorization(t *testing.T) {
	err := marqerr.FromResponse(http.StatusForbidden, http.Header{}, []byte(`{"error_message":"Forbidden"}`))
	if err.Kind != marqerr.KindAuthorization {
		t.Errorf("Kind = %v, want KindAuthorization", err.Kind)
	}
}

func TestFromResponse_404_NotFound(t *testing.T) {
	err := marqerr.FromResponse(http.StatusNotFound, http.Header{}, []byte(`{"error_message":"Not found"}`))
	if err.Kind != marqerr.KindNotFound {
		t.Errorf("Kind = %v, want KindNotFound", err.Kind)
	}
}

func TestFromResponse_409_Conflict(t *testing.T) {
	err := marqerr.FromResponse(http.StatusConflict, http.Header{}, []byte(`{"error_message":"Conflict"}`))
	if err.Kind != marqerr.KindConflict {
		t.Errorf("Kind = %v, want KindConflict", err.Kind)
	}
}

func TestFromResponse_429_RateLimitWithRetryAfter(t *testing.T) {
	header := http.Header{}
	header.Set("Retry-After", "2")
	err := marqerr.FromResponse(http.StatusTooManyRequests, header, []byte(`{"error_message":"slow down"}`))

	if err.Kind != marqerr.KindRateLimit {
		t.Errorf("Kind = %v, want KindRateLimit", err.Kind)
	}
	if !err.Retryable {
		t.Error("Retryable = false, want true for rate limit errors")
	}
	if err.RetryAfter != 2*time.Second {
		t.Errorf("RetryAfter = %v, want 2s", err.RetryAfter)
	}
}

func TestFromResponse_500_ServerErrorIsRetryable(t *testing.T) {
	err := marqerr.FromResponse(http.StatusInternalServerError, http.Header{}, []byte(`{"error_message":"boom"}`))
	if err.Kind != marqerr.KindServer {
		t.Errorf("Kind = %v, want KindServer", err.Kind)
	}
	if !err.Retryable {
		t.Error("Retryable = false, want true for 5xx errors")
	}
}

func TestFromResponse_503_PlainTextBody(t *testing.T) {
	err := marqerr.FromResponse(http.StatusServiceUnavailable, http.Header{}, []byte("Service Unavailable"))
	if err.Message != "Service Unavailable" {
		t.Errorf("Message = %q, want %q", err.Message, "Service Unavailable")
	}
	if err.Kind != marqerr.KindServer {
		t.Errorf("Kind = %v, want KindServer", err.Kind)
	}
}

func TestFromResponse_EmptyBody_UsesDefaultMessage(t *testing.T) {
	err := marqerr.FromResponse(http.StatusInternalServerError, http.Header{}, nil)
	if err.Message != "Internal server error" {
		t.Errorf("Message = %q, want default message", err.Message)
	}
}

func TestFromResponse_UnexpectedStatus_UsesGenericKindAndMessage(t *testing.T) {
	err := marqerr.FromResponse(418, http.Header{}, []byte(`{}`))
	if err.Kind != marqerr.KindAPI {
		t.Errorf("Kind = %v, want KindAPI", err.Kind)
	}
	if !strings.Contains(err.Message, "418") {
		t.Errorf("Message = %q, want it to mention 418", err.Message)
	}
}

func TestFromResponse_NoFieldErrorsWhenAbsent(t *testing.T) {
	err := marqerr.FromResponse(http.StatusBadRequest, http.Header{}, []byte(`{"error_message":"Bad"}`))
	if len(err.FieldErrors) != 0 {
		t.Errorf("FieldErrors = %+v, want empty", err.FieldErrors)
	}
}

func TestError_ErrorString_IncludesStatusAndCode(t *testing.T) {
	err := &marqerr.Error{
		Kind:       marqerr.KindValidation,
		Message:    "Bad email",
		HTTPStatus: 400,
		Code:       "400040",
	}
	got := err.Error()
	for _, want := range []string{"400", "400040", "Bad email"} {
		if !strings.Contains(got, want) {
			t.Errorf("Error() = %q, want it to contain %q", got, want)
		}
	}
}

func TestError_ErrorString_OmitsAbsentFields(t *testing.T) {
	err := &marqerr.Error{Kind: marqerr.KindNetwork, Message: "connection refused"}
	got := err.Error()
	if !strings.Contains(got, "connection refused") {
		t.Errorf("Error() = %q, want it to contain the message", got)
	}
	if strings.Contains(got, "http") {
		t.Errorf("Error() = %q, should not mention http status when none is set", got)
	}
}

func TestKind_Sentinel_MatchesErrorsIs(t *testing.T) {
	err := marqerr.FromResponse(http.StatusNotFound, http.Header{}, []byte(`{}`))

	var target error = err
	if !errors.Is(target, marqerr.KindNotFound.Sentinel()) {
		t.Error("expected errors.Is to match KindNotFound sentinel")
	}
	if errors.Is(target, marqerr.KindConflict.Sentinel()) {
		t.Error("expected errors.Is to NOT match KindConflict sentinel")
	}
}

func TestFromCause_IsNetworkKindAndRetryable(t *testing.T) {
	cause := &timeoutErr{}
	err := marqerr.FromCause("request timed out", cause)
	if err.Kind != marqerr.KindNetwork {
		t.Errorf("Kind = %v, want KindNetwork", err.Kind)
	}
	if !err.Retryable {
		t.Error("Retryable = false, want true for network errors")
	}
	if !errors.Is(err, cause) {
		t.Error("errors.Is(err, cause) = false, want true via Unwrap")
	}

	var asTimeout *timeoutErr
	if !errors.As(err, &asTimeout) {
		t.Error("errors.As did not find the wrapped *timeoutErr")
	}
}

func TestFromDecodeError_IsNotRetryable(t *testing.T) {
	err := marqerr.FromDecodeError("bad json", nil)
	if err.Kind != marqerr.KindDecode {
		t.Errorf("Kind = %v, want KindDecode", err.Kind)
	}
	if err.Retryable {
		t.Error("Retryable = true, want false for decode errors")
	}
}

func TestKind_String(t *testing.T) {
	cases := map[marqerr.Kind]string{
		marqerr.KindValidation:     "validation_error",
		marqerr.KindAuthentication: "authentication_error",
		marqerr.KindAuthorization:  "authorization_error",
		marqerr.KindNotFound:       "not_found",
		marqerr.KindConflict:       "conflict_error",
		marqerr.KindRateLimit:      "rate_limit_error",
		marqerr.KindServer:         "server_error",
		marqerr.KindNetwork:        "network_error",
		marqerr.KindDecode:         "decode_error",
		marqerr.KindAPI:            "api_error",
		marqerr.KindUnknown:        "unknown_error",
	}
	for kind, want := range cases {
		if got := kind.String(); got != want {
			t.Errorf("Kind(%d).String() = %q, want %q", kind, got, want)
		}
	}
}

// --- helpers ---

type timeoutErr struct{}

func (e *timeoutErr) Error() string { return "i/o timeout" }
