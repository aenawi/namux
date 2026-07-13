// Package namelix is the HTTP adapter for https://namelix.com (hexagonal "outside").
package namelix

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"

	"github.com/aenawi/namux/internal/domain"
)

const (
	defaultBaseURL = "https://namelix.com"
	defaultUA      = "namux/1.0 (+https://github.com/aenawi/namux; human+ai-cli)"
)

// Client talks to Namelix public endpoints used by the web app.
type Client struct {
	baseURL    string
	httpClient *http.Client
	userAgent  string
	// maxRetries when the service returns HTTP 200 with empty logos (async generation).
	maxRetries int
	retryWait  time.Duration
}

// Option configures the Client.
type Option func(*Client)

// WithBaseURL overrides the API base URL (tests / mirrors).
func WithBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = u }
}

// WithHTTPClient injects a custom *http.Client.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) { c.httpClient = h }
}

// WithUserAgent overrides the User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *Client) { c.userAgent = ua }
}

// WithRetries configures empty-result retries (Namelix sometimes needs polling).
func WithRetries(n int, wait time.Duration) Option {
	return func(c *Client) {
		c.maxRetries = n
		c.retryWait = wait
	}
}

// New creates a Namelix client with production defaults.
func New(opts ...Option) *Client {
	c := &Client{
		baseURL: defaultBaseURL,
		httpClient: &http.Client{
			Timeout: 90 * time.Second,
		},
		userAgent:  defaultUA,
		maxRetries: 12,
		retryWait:  2 * time.Second,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Ensure Client implements domain.NameGenerator.
var _ domain.NameGenerator = (*Client)(nil)

// Generate POSTs to /generate and returns the service response.
// Empty logo batches are retried (mirrors the web app's retryLimit behavior).
func (c *Client) Generate(ctx context.Context, req domain.GenerateRequest) (*domain.GenerateResponse, error) {
	req.Defaults()
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// #nosec G404 -- Namelix API seed is not a cryptographic secret.
	if req.Seed == 0 {
		req.Seed = rand.Int63n(900_000) + 100_000
	}

	var lastErr error
	attempts := c.maxRetries + 1
	if attempts < 1 {
		attempts = 1
	}

	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(c.retryWait):
			}
		}

		resp, err := c.doGenerate(ctx, req)
		if err != nil {
			lastErr = err
			// Retry transient HTTP failures a few times as well.
			if isTransient(err) && attempt+1 < attempts {
				continue
			}
			return nil, err
		}
		if len(resp.Logos) > 0 {
			return resp, nil
		}
		lastErr = fmt.Errorf("namelix returned no logos (attempt %d/%d)", attempt+1, attempts)
	}
	return nil, lastErr
}

func (c *Client) doGenerate(ctx context.Context, req domain.GenerateRequest) (*domain.GenerateResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("encode request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/generate", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Origin", "https://namelix.com")
	httpReq.Header.Set("Referer", "https://namelix.com/app/")
	httpReq.Header.Set("User-Agent", c.userAgent)

	// #nosec G704 -- URL host comes from Client.baseURL (fixed adapter config), not request input.
	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, &httpError{err: err, transient: true}
	}
	defer func() { _ = httpResp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(httpResp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		transient := httpResp.StatusCode == 429 || httpResp.StatusCode >= 500
		return nil, &httpError{
			err:       fmt.Errorf("namelix HTTP %d: %s", httpResp.StatusCode, truncate(string(raw), 200)),
			transient: transient,
			status:    httpResp.StatusCode,
		}
	}

	var out domain.GenerateResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode response: %w (body: %s)", err, truncate(string(raw), 200))
	}
	if out.Logos == nil {
		out.Logos = []domain.Logo{}
	}
	if out.NewBans == nil {
		out.NewBans = []any{}
	}
	return &out, nil
}

type httpError struct {
	err       error
	transient bool
	status    int
}

func (e *httpError) Error() string { return e.err.Error() }
func (e *httpError) Unwrap() error { return e.err }

func isTransient(err error) bool {
	var he *httpError
	if asHTTPError(err, &he) {
		return he.transient
	}
	return false
}

func asHTTPError(err error, target **httpError) bool {
	for err != nil {
		if he, ok := err.(*httpError); ok {
			*target = he
			return true
		}
		// unwrap
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
