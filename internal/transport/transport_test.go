package transport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	marqerr "github.com/iamkanishka/marqeta-go/errors"
)

func newTestTransport(t *testing.T, handler http.HandlerFunc, opts ...func(*Config)) (*Transport, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	cfg := Config{
		BaseURL:          srv.URL,
		ApplicationToken: "app_token",
		AdminAccessToken: "admin_token",
		MaxRetries:       0,
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	return New(cfg), srv
}

func TestDo_GET_DecodesJSON(t *testing.T) {
	tr, _ := newTestTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/users/user_1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"token":"user_1","first_name":"Jane"}`))
	})

	var out struct {
		Token     string `json:"token"`
		FirstName string `json:"first_name"`
	}
	err := tr.Do(context.Background(), http.MethodGet, "/users/user_1", nil, nil, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Token != "user_1" {
		t.Errorf("got token %q, want user_1", out.Token)
	}
}

func TestDo_POST_SendsJSONBody(t *testing.T) {
	tr, _ := newTestTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("got Content-Type %q, want application/json", ct)
		}
		var body struct {
			FirstName string `json:"first_name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if body.FirstName != "Jane" {
			t.Errorf("got first_name %q, want Jane", body.FirstName)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"token":"user_2"}`))
	})

	var out struct {
		Token string `json:"token"`
	}
	err := tr.Do(context.Background(), http.MethodPost, "/users", nil,
		map[string]string{"first_name": "Jane"}, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Token != "user_2" {
		t.Errorf("got token %q, want user_2", out.Token)
	}
}

func TestDo_SendsBasicAuth(t *testing.T) {
	var gotUser, gotPass string
	var hasAuth bool

	tr, _ := newTestTransport(t, func(w http.ResponseWriter, r *http.Request) {
		gotUser, gotPass, hasAuth = r.BasicAuth()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	})

	if err := tr.Do(context.Background(), http.MethodGet, "/ping", nil, nil, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !hasAuth {
		t.Fatal("expected Basic Auth header to be set")
	}
	if gotUser != "app_token" || gotPass != "admin_token" {
		t.Errorf("got auth %q:%q, want app_token:admin_token", gotUser, gotPass)
	}
}

func TestDo_SendsQueryParams(t *testing.T) {
	tr, _ := newTestTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("count"); got != "5" {
			t.Errorf("got count=%q, want 5", got)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"count":0,"data":[]}`))
	})

	q := url.Values{}
	q.Set("count", "5")
	err := tr.Do(context.Background(), http.MethodGet, "/users", q, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDo_404_ReturnsNotFoundError(t *testing.T) {
	tr, _ := newTestTransport(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error_message":"Not found"}`))
	})

	err := tr.Do(context.Background(), http.MethodGet, "/users/missing", nil, nil, nil)
	var merr *marqerr.Error
	if !errors.As(err, &merr) {
		t.Fatalf("expected *marqerr.Error, got %T: %v", err, err)
	}
	if merr.Kind != marqerr.KindNotFound {
		t.Errorf("got Kind %v, want KindNotFound", merr.Kind)
	}
	if merr.HTTPStatus != http.StatusNotFound {
		t.Errorf("got HTTPStatus %d, want 404", merr.HTTPStatus)
	}
}

func TestDo_400_ReturnsValidationErrorWithFieldErrors(t *testing.T) {
	tr, _ := newTestTransport(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{
			"error_code": "400040",
			"error_message": "Email is invalid",
			"errors": [{"field": "email", "message": "Must be a valid email"}]
		}`))
	})

	err := tr.Do(context.Background(), http.MethodPost, "/users", nil, map[string]string{}, nil)
	var merr *marqerr.Error
	if !errors.As(err, &merr) {
		t.Fatalf("expected *marqerr.Error, got %T", err)
	}
	if merr.Kind != marqerr.KindValidation {
		t.Errorf("got Kind %v, want KindValidation", merr.Kind)
	}
	if merr.Code != "400040" {
		t.Errorf("got Code %q, want 400040", merr.Code)
	}
	if len(merr.FieldErrors) != 1 || merr.FieldErrors[0].Field != "email" {
		t.Errorf("got FieldErrors %+v, want one error on email", merr.FieldErrors)
	}
}

func TestDo_RetriesOn500AndSucceeds(t *testing.T) {
	var attempts int32

	tr, _ := newTestTransport(t, func(w http.ResponseWriter, _ *http.Request) {
		n := atomic.AddInt32(&attempts, 1)
		if n == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error_message":"boom"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"count":0,"data":[]}`))
	}, func(c *Config) {
		c.MaxRetries = 1
		c.RetryBaseDelay = time.Millisecond
		c.RetryJitter = false
	})

	err := tr.Do(context.Background(), http.MethodGet, "/users", nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := atomic.LoadInt32(&attempts); got != 2 {
		t.Errorf("got %d attempts, want 2", got)
	}
}

func TestDo_DoesNotRetryValidationErrors(t *testing.T) {
	var attempts int32

	tr, _ := newTestTransport(t, func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error_message":"bad"}`))
	}, func(c *Config) {
		c.MaxRetries = 3
		c.RetryBaseDelay = time.Millisecond
	})

	err := tr.Do(context.Background(), http.MethodPost, "/users", nil, map[string]string{}, nil)
	if err == nil {
		t.Fatal("expected an error")
	}
	if got := atomic.LoadInt32(&attempts); got != 1 {
		t.Errorf("got %d attempts, want exactly 1 (no retries for 400)", got)
	}
}

func TestDo_GivesUpAfterExhaustingRetries(t *testing.T) {
	var attempts int32

	tr, _ := newTestTransport(t, func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error_message":"boom"}`))
	}, func(c *Config) {
		c.MaxRetries = 2
		c.RetryBaseDelay = time.Millisecond
		c.RetryJitter = false
	})

	err := tr.Do(context.Background(), http.MethodGet, "/users", nil, nil, nil)
	var merr *marqerr.Error
	if !errors.As(err, &merr) {
		t.Fatalf("expected *marqerr.Error, got %T", err)
	}
	if merr.Kind != marqerr.KindServer {
		t.Errorf("got Kind %v, want KindServer", merr.Kind)
	}
	if got := atomic.LoadInt32(&attempts); got != 3 {
		t.Errorf("got %d attempts, want 3 (1 initial + 2 retries)", got)
	}
}

func TestDo_HonorsRetryAfterHeader(t *testing.T) {
	var attempts int32
	var firstAttemptTime, secondAttemptTime time.Time

	tr, _ := newTestTransport(t, func(w http.ResponseWriter, _ *http.Request) {
		n := atomic.AddInt32(&attempts, 1)
		if n == 1 {
			firstAttemptTime = time.Now()
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error_message":"slow down"}`))
			return
		}
		secondAttemptTime = time.Now()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}, func(c *Config) {
		c.MaxRetries = 1
	})

	err := tr.Do(context.Background(), http.MethodGet, "/users", nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	elapsed := secondAttemptTime.Sub(firstAttemptTime)
	if elapsed < 900*time.Millisecond {
		t.Errorf("retry happened after %v, expected to honor Retry-After: 1s", elapsed)
	}
}

func TestDo_ContextCancellationDuringRetryWaitReturnsPromptly(t *testing.T) {
	tr, _ := newTestTransport(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error_message":"boom"}`))
	}, func(c *Config) {
		c.MaxRetries = 5
		c.RetryBaseDelay = 5 * time.Second
		c.RetryJitter = false
	})

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	start := time.Now()
	err := tr.Do(ctx, http.MethodGet, "/users", nil, nil, nil)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected an error from context cancellation")
	}
	if elapsed > 2*time.Second {
		t.Errorf("Do took %v after context cancellation; expected prompt return", elapsed)
	}
}

func TestDo_InvokesTelemetryCallbacks(t *testing.T) {
	var requestCalls, responseCalls int32

	tr, _ := newTestTransport(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}, func(c *Config) {
		c.OnRequest = func(Event) { atomic.AddInt32(&requestCalls, 1) }
		c.OnResponse = func(ResponseEvent) { atomic.AddInt32(&responseCalls, 1) }
	})

	if err := tr.Do(context.Background(), http.MethodGet, "/ping", nil, nil, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := atomic.LoadInt32(&requestCalls); got != 1 {
		t.Errorf("OnRequest called %d times, want 1", got)
	}
	if got := atomic.LoadInt32(&responseCalls); got != 1 {
		t.Errorf("OnResponse called %d times, want 1", got)
	}
}

func TestDo_InvokesOnRetryCallback(t *testing.T) {
	var retryCalls int32
	var attempts int32

	tr, _ := newTestTransport(t, func(w http.ResponseWriter, _ *http.Request) {
		n := atomic.AddInt32(&attempts, 1)
		if n == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}, func(c *Config) {
		c.MaxRetries = 1
		c.RetryBaseDelay = time.Millisecond
		c.RetryJitter = false
		c.OnRetry = func(RetryEvent) { atomic.AddInt32(&retryCalls, 1) }
	})

	if err := tr.Do(context.Background(), http.MethodGet, "/users", nil, nil, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := atomic.LoadInt32(&retryCalls); got != 1 {
		t.Errorf("OnRetry called %d times, want 1", got)
	}
}

func TestDo_EmptyResponseBodyWithOutPointer_DoesNotError(t *testing.T) {
	tr, _ := newTestTransport(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	var out struct{}
	if err := tr.Do(context.Background(), http.MethodDelete, "/things/1", nil, nil, &out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDo_MalformedJSONResponse_ReturnsDecodeError(t *testing.T) {
	tr, _ := newTestTransport(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`not json{{{`))
	})

	var out struct{}
	err := tr.Do(context.Background(), http.MethodGet, "/x", nil, nil, &out)
	var merr *marqerr.Error
	if !errors.As(err, &merr) {
		t.Fatalf("expected *marqerr.Error, got %T", err)
	}
	if merr.Kind != marqerr.KindDecode {
		t.Errorf("got Kind %v, want KindDecode", merr.Kind)
	}
}
