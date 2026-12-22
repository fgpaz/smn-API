// Session handling: anonymous user creation, JWT cache and authenticated
// request orchestration against the SMN mobile API.
package smnapi

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// ErrMissingAPIKey is returned by authenticated calls when no SMN API key is
// configured (neither SMN_APP_TOKEN nor WithAPIKey).
var ErrMissingAPIKey = errors.New("smnapi: falta la API key del SMN: definí SMN_APP_TOKEN o usá WithAPIKey")

// request executes one API call on behalf of the caller.
//
// Semantics reproduced from the official app:
//   - 404 and 2xx with an empty body mean "no data": decoded=false, err=nil.
//   - 5xx and transport errors are retried by send with exponential backoff.
//   - 401/403 on an authenticated call refresh the anonymous token once.
//   - Any other 4xx returns *APIError.
func (c *Client) request(ctx context.Context, method, path string, body any, auth bool, out any) (bool, error) {
	refreshed := false
	for {
		token := ""
		if auth {
			t, err := c.ensureToken(ctx)
			if err != nil {
				return false, err
			}
			token = t
		}

		status, data, err := c.send(ctx, method, path, body, token)
		if err != nil {
			return false, err
		}

		switch {
		case status == http.StatusNotFound:
			return false, nil
		case status == http.StatusUnauthorized || status == http.StatusForbidden:
			if auth && !refreshed {
				refreshed = true
				c.invalidateToken(token)
				continue
			}
			return false, &APIError{Method: method, Path: path, StatusCode: status, Body: strings.TrimSpace(string(data))}
		case status >= 400:
			return false, &APIError{Method: method, Path: path, StatusCode: status, Body: strings.TrimSpace(string(data))}
		}

		if len(bytes.TrimSpace(data)) == 0 {
			return false, nil
		}
		if out == nil {
			return true, nil
		}
		if err := json.Unmarshal(data, out); err != nil {
			return false, fmt.Errorf("smnapi: decode response of %s %s: %w", method, path, err)
		}
		return true, nil
	}
}

// Token returns the cached JWT, if any. It is useful to persist it and pass it
// back with WithToken.
func (c *Client) Token() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.token
}

// User returns the anonymous user created by users/create, if any.
func (c *Client) User() *User {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.user == nil {
		return nil
	}
	u := *c.user
	return &u
}

func (c *Client) ensureToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	if c.token != "" && (c.tokenExp.IsZero() || c.now().Before(c.tokenExp.Add(-time.Minute))) {
		t := c.token
		c.mu.Unlock()
		return t, nil
	}
	c.mu.Unlock()

	u, err := c.createUser(ctx)
	if err != nil {
		return "", err
	}
	return u.Token, nil
}

func (c *Client) invalidateToken(token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if token == "" || c.token == token {
		c.token = ""
		c.tokenExp = time.Time{}
	}
}

type createUserRequest struct {
	DeviceType  string `json:"device_type"`
	Password    string `json:"password"` // the API field is named password; the value is our SMN API key
	PushToken   string `json:"push_token,omitempty"`
	ReceivePush *bool  `json:"receive_push,omitempty"`
}

// CreateUser creates a new anonymous user with POST users/create and caches its
// JWT for subsequent authenticated calls.
func (c *Client) CreateUser(ctx context.Context) (*User, error) {
	return c.createUser(ctx)
}

func (c *Client) createUser(ctx context.Context) (*User, error) {
	if c.apiKey == "" {
		return nil, ErrMissingAPIKey
	}

	// Serialise token creation so concurrent calls share one anonymous user.
	c.mu.Lock()
	defer c.mu.Unlock()

	body := createUserRequest{DeviceType: c.deviceType, Password: c.apiKey}
	var u User
	decoded, err := c.request(ctx, http.MethodPost, "users/create", body, false, &u)
	if err != nil {
		return nil, err
	}
	if !decoded || u.Token == "" {
		return nil, &APIError{Method: http.MethodPost, Path: "users/create", StatusCode: http.StatusOK, Body: "respuesta sin token"}
	}
	c.token = u.Token
	c.tokenExp = jwtExpiry(u.Token)
	c.user = &u
	out := u
	return &out, nil
}

type authenticateRequest struct {
	Password string `json:"password"`
	Username string `json:"username"`
}

// Authenticate calls POST authenticate with our SMN API key and a username.
// The anonymous flow does not normally need it (the API answers 204 without a
// body), but the endpoint is exposed for completeness.
func (c *Client) Authenticate(ctx context.Context, username string) (*User, error) {
	if c.apiKey == "" {
		return nil, ErrMissingAPIKey
	}
	body := authenticateRequest{Password: c.apiKey, Username: username}
	var u User
	decoded, err := c.request(ctx, http.MethodPost, "authenticate", body, false, &u)
	if err != nil {
		return nil, err
	}
	if !decoded || u.Token == "" {
		return nil, nil
	}
	c.mu.Lock()
	c.token = u.Token
	c.tokenExp = jwtExpiry(u.Token)
	c.mu.Unlock()
	return &u, nil
}

// jwtExpiry returns the exp claim of a JWT without verifying its signature.
// A zero time means "unknown" (the token is used as-is).
func jwtExpiry(token string) time.Time {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return time.Time{}
	}
	payload := parts[1]
	if m := len(payload) % 4; m != 0 {
		payload += strings.Repeat("=", 4-m)
	}
	raw, err := base64.URLEncoding.DecodeString(payload)
	if err != nil {
		if raw, err = base64.RawURLEncoding.DecodeString(parts[1]); err != nil {
			return time.Time{}
		}
	}
	var claims struct {
		Exp int64 `json:"exp"`
	}
	if err := json.Unmarshal(raw, &claims); err != nil || claims.Exp == 0 {
		return time.Time{}
	}
	return time.Unix(claims.Exp, 0)
}
