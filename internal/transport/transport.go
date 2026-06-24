// Package transport implements the low-level HTTP plumbing shared by every
// resource client in the SDK: authentication, retries with backoff,
// telemetry hooks, and JSON request/response marshaling. Resource packages
// depend on Transport but never construct it directly — use
// [github.com/iamkanishka/marqeta-go.New] instead.
package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"time"

	marqerr "github.com/iamkanishka/marqeta-go/errors"
)

// Config holds everything Transport needs to issue requests. It is built
// from the public Options in the root package and passed down here so this
// package has no dependency on the root package (avoiding an import
// cycle), and so it can be unit-tested in isolation.
type Config struct {
	BaseURL          string
	ApplicationToken string
	AdminAccessToken string
	HTTPClient       *http.Client
	UserAgent        string
	MaxRetries       int
	RetryBaseDelay   time.Duration
	RetryMaxDelay    time.Duration
	RetryJitter      bool
	DefaultHeaders   http.Header
	OnRequest        func(Event)
	OnResponse       func(ResponseEvent)
	OnRetry          func(RetryEvent)
}

// Event describes an outbound request, passed to Config.OnRequest.
type Event struct {
	Method  string
	Path    string
	URL     string
	Attempt int
	Start   time.Time
}

// ResponseEvent describes a completed request/response cycle, passed to
// Config.OnResponse. Err is nil on success.
type ResponseEvent struct {
	Event
	Duration time.Duration
	Status   int
	Err      error
}

// RetryEvent describes an about-to-be-retried request, passed to
// Config.OnRetry.
type RetryEvent struct {
	Event
	Duration    time.Duration
	Err         error
	NextAttempt int
}

// Transport issues authenticated, retried HTTP requests against the
// Marqeta API and decodes JSON responses.
type Transport struct {
	cfg Config
}

// New constructs a Transport from cfg, applying defaults for any zero
// fields (HTTP client, retry settings).
func New(cfg Config) *Transport {
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}
	if cfg.RetryBaseDelay == 0 {
		cfg.RetryBaseDelay = 500 * time.Millisecond
	}
	if cfg.RetryMaxDelay == 0 {
		cfg.RetryMaxDelay = 10 * time.Second
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = "marqeta-go/1.0.0"
	}
	return &Transport{cfg: cfg}
}

// Do issues an HTTP request with method and path (relative to BaseURL),
// optionally encoding body as the JSON request payload, and decodes the
// response JSON body into out. If out is nil, the response body is
// discarded after a successful status check.
//
// Do retries idempotent-safe failures (rate limits, server errors, network
// errors) according to the configured retry policy, honoring any
// Retry-After header returned by the server.
func (t *Transport) Do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	return t.doWithAttempt(ctx, method, path, query, body, out, 0)
}

func (t *Transport) doWithAttempt(ctx context.Context, method, path string, query url.Values, body, out any, attempt int) error {
	start := time.Now()
	fullURL := t.buildURL(path, query)

	event := Event{Method: method, Path: path, URL: fullURL, Attempt: attempt, Start: start}
	if t.cfg.OnRequest != nil {
		t.cfg.OnRequest(event)
	}

	status, err := t.execute(ctx, method, fullURL, body, out)
	duration := time.Since(start)

	if err != nil {
		var merr *marqerr.Error
		retryable := false
		if errors.As(err, &merr) {
			retryable = merr.Retryable
		}

		if retryable && attempt < t.cfg.MaxRetries {
			delay := t.backoffDelay(attempt, merr)
			if t.cfg.OnRetry != nil {
				t.cfg.OnRetry(RetryEvent{Event: event, Duration: duration, Err: err, NextAttempt: attempt + 1})
			}
			if sleepErr := sleepCtx(ctx, delay); sleepErr != nil {
				if t.cfg.OnResponse != nil {
					t.cfg.OnResponse(ResponseEvent{Event: event, Duration: duration, Err: sleepErr})
				}
				return sleepErr
			}
			return t.doWithAttempt(ctx, method, path, query, body, out, attempt+1)
		}

		if t.cfg.OnResponse != nil {
			t.cfg.OnResponse(ResponseEvent{Event: event, Duration: duration, Status: status, Err: err})
		}
		return err
	}

	if t.cfg.OnResponse != nil {
		t.cfg.OnResponse(ResponseEvent{Event: event, Duration: duration, Status: status})
	}
	return nil
}

func (t *Transport) execute(ctx context.Context, method, fullURL string, body, out any) (int, error) {
	var reqBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return 0, marqerr.FromDecodeError("failed to encode request body", err)
		}
		reqBody = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, reqBody)
	if err != nil {
		return 0, marqerr.FromCause("failed to construct request", err)
	}

	req.SetBasicAuth(t.cfg.ApplicationToken, t.cfg.AdminAccessToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", t.cfg.UserAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, vs := range t.cfg.DefaultHeaders {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}

	resp, err := t.cfg.HTTPClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return 0, marqerr.FromCause(fmt.Sprintf("request canceled or timed out: %v", ctx.Err()), ctx.Err())
		}
		return 0, marqerr.FromCause(fmt.Sprintf("request failed: %v", err), err)
	}
	defer func() {
		// The close error is intentionally ignored: we have already read the
		// response body above and closing a response body cannot affect the
		// result we return to the caller.
		_ = resp.Body.Close()
	}()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, marqerr.FromCause("failed to read response body", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, marqerr.FromResponse(resp.StatusCode, resp.Header, respBody)
	}

	if out != nil && len(strings.TrimSpace(string(respBody))) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return resp.StatusCode, marqerr.FromDecodeError("failed to decode response body", err)
		}
	}

	return resp.StatusCode, nil
}

func (t *Transport) buildURL(path string, query url.Values) string {
	full := strings.TrimRight(t.cfg.BaseURL, "/") + path
	if len(query) == 0 {
		return full
	}
	return full + "?" + query.Encode()
}

func (t *Transport) backoffDelay(attempt int, merr *marqerr.Error) time.Duration {
	if merr != nil && merr.RetryAfter > 0 {
		return merr.RetryAfter
	}

	base := t.cfg.RetryBaseDelay
	maxDelay := t.cfg.RetryMaxDelay
	delay := base << attempt // exponential: base * 2^attempt
	if delay <= 0 || delay > maxDelay {
		delay = maxDelay
	}

	if t.cfg.RetryJitter {
		jitterRange := delay / 4
		if jitterRange > 0 {
			delay = delay - jitterRange/2 + time.Duration(rand.Int64N(int64(jitterRange)))
		}
	}

	return delay
}

// sleepCtx sleeps for d or returns early with ctx.Err() if ctx is canceled
// first.
func sleepCtx(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
