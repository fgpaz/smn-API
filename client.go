// Package smnapi is our own Go client for the SMN (Servicio Meteorológico
// Nacional, Argentina) mobile API used by the official app ar.gob.smn.
//
// The package covers every endpoint found in the app bundle (see
// docs/ENDPOINTS.md) and needs no third-party dependencies.
//
// This file holds the HTTP transport: client options, retries with
// exponential backoff, status-code semantics and the typed API error.
package smnapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const maxResponseBytes = 64 << 20 // 64 MiB safety cap

// APIError is returned when the SMN API answers with an unexpected HTTP status.
type APIError struct {
	Method     string
	Path       string
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	msg := fmt.Sprintf("smnapi: %s %s: HTTP %d", e.Method, e.Path, e.StatusCode)
	if e.Body != "" {
		b := e.Body
		if len(b) > 300 {
			b = b[:300] + "..."
		}
		msg += ": " + b
	}
	return msg
}

// Client talks to the SMN mobile API. It caches the anonymous JWT obtained
// from POST users/create and refreshes it automatically when it expires or the
// API rejects it.
type Client struct {
	baseURL    string
	http       *http.Client
	apiKey     string
	deviceType string
	attempts   int
	backoff    time.Duration
	now        func() time.Time

	mu       sync.Mutex
	token    string
	tokenExp time.Time
	user     *User
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL overrides the API base URL (DefaultBaseURL).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = normalizeBaseURL(baseURL) }
}

// WithHTTPClient uses a custom http.Client.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) {
		if h != nil {
			c.http = h
		}
	}
}

// WithAPIKey sets our own SMN API key (delivered by the SMN), overriding the
// SMN_APP_TOKEN environment variable.
func WithAPIKey(key string) Option {
	return func(c *Client) {
		if key != "" {
			c.apiKey = key
		}
	}
}

// WithDeviceType sets the device_type sent to users/create
// (DeviceTypeAndroid by default).
func WithDeviceType(deviceType string) Option {
	return func(c *Client) {
		if deviceType != "" {
			c.deviceType = deviceType
		}
	}
}

// WithAttempts sets how many times a request is tried when the server answers
// 5xx or the network fails (default 4).
func WithAttempts(attempts int) Option {
	return func(c *Client) {
		if attempts > 0 {
			c.attempts = attempts
		}
	}
}

// WithBackoff sets the base delay between retries; the delay doubles on each
// attempt (default 500ms).
func WithBackoff(backoff time.Duration) Option {
	return func(c *Client) { c.backoff = backoff }
}

// WithToken preloads a previously obtained JWT (for example one persisted by
// the caller). It is reused until it expires.
func WithToken(token string) Option {
	return func(c *Client) {
		c.token = token
		c.tokenExp = jwtExpiry(token)
	}
}

// New creates a Client with the defaults found in the official app. The API key
// is read from SMN_APP_TOKEN (APIKey) unless WithAPIKey is used.
func New(opts ...Option) *Client {
	c := &Client{
		baseURL:    normalizeBaseURL(envBaseURL()),
		http:       &http.Client{Timeout: AppTimeout},
		apiKey:     APIKey(),
		deviceType: DeviceTypeAndroid,
		attempts:   4,
		backoff:    500 * time.Millisecond,
		now:        time.Now,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func normalizeBaseURL(u string) string {
	if u == "" {
		u = DefaultBaseURL
	}
	return strings.TrimRight(u, "/") + "/"
}

// BaseURL returns the effective API base URL.
func (c *Client) BaseURL() string { return c.baseURL }

// envBaseURL allows overriding the base URL with SMN_BASE_URL, falling back to
// DefaultBaseURL.
func envBaseURL() string {
	if v := os.Getenv(EnvBaseURL); v != "" {
		return v
	}
	return DefaultBaseURL
}

// send performs one HTTP request with retries on 5xx and transport errors
// (exponential backoff). It returns the final HTTP status and body for any
// non-5xx response; 4xx statuses are returned to the caller unchanged.
func (c *Client) send(ctx context.Context, method, path string, body any, token string) (int, []byte, error) {
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			return 0, nil, fmt.Errorf("smnapi: encode body for %s %s: %w", method, path, err)
		}
	}
	endpoint := c.baseURL + strings.TrimLeft(path, "/")

	attempts := c.attempts
	if attempts < 1 {
		attempts = 1
	}
	var lastErr error

	for attempt := 0; attempt < attempts; attempt++ {
		var reader io.Reader
		if payload != nil {
			reader = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
		if err != nil {
			return 0, nil, fmt.Errorf("smnapi: build request: %w", err)
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "smn-API/1.0 (+https://github.com/fgpaz/smn-API)")
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}

		resp, err := c.http.Do(req)
		if err != nil {
			lastErr = err
			if !c.sleepBackoff(ctx, attempt) {
				return 0, nil, ctx.Err()
			}
			continue
		}
		data, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
		resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			if !c.sleepBackoff(ctx, attempt) {
				return 0, nil, ctx.Err()
			}
			continue
		}
		if resp.StatusCode >= 500 {
			lastErr = &APIError{Method: method, Path: path, StatusCode: resp.StatusCode, Body: strings.TrimSpace(string(data))}
			if !c.sleepBackoff(ctx, attempt) {
				return 0, nil, ctx.Err()
			}
			continue
		}
		return resp.StatusCode, data, nil
	}

	if lastErr == nil {
		lastErr = errors.New("unknown error")
	}
	return 0, nil, fmt.Errorf("smnapi: %s %s failed after %d attempts: %w", method, path, attempts, lastErr)
}

func (c *Client) sleepBackoff(ctx context.Context, attempt int) bool {
	if c.backoff <= 0 {
		return ctx.Err() == nil
	}
	wait := c.backoff << attempt
	t := time.NewTimer(wait)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
