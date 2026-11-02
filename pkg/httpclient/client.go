// Package httpclient provides a JSON HTTP client.
package httpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const _defaultTimeout = 5 * time.Second

var (
	// ErrNotFound indicates that the remote service has no resource for the URL.
	ErrNotFound = errors.New("not found")
)

// StatusError is an HTTP response whose status is not successful.
type StatusError struct {
	Code int
}

func (e StatusError) Error() string {
	return fmt.Sprintf("status %d", e.Code)
}

// Client performs JSON HTTP requests.
type Client struct {
	baseURL string
	timeout time.Duration
	http    *http.Client
}

// New creates a client. The default timeout is five seconds.
func New(opts ...Option) *Client {
	client := &Client{timeout: _defaultTimeout}

	for _, opt := range opts {
		opt(client)
	}

	client.http = &http.Client{Timeout: client.timeout}

	return client
}

// GetJSON sends a GET request and decodes a JSON body into dest.
// endpoint is a path when BaseURL is set, and an absolute URL otherwise.
func (c *Client) GetJSON(ctx context.Context, endpoint string, dest any) error {
	if dest == nil {
		return fmt.Errorf("httpclient.Client.GetJSON: destination must not be nil")
	}

	if err := c.do(ctx, http.MethodGet, endpoint, nil, dest); err != nil {
		return fmt.Errorf("httpclient.Client.GetJSON: %w", err)
	}

	return nil
}

// DoJSON sends a request and decodes a JSON response into dest.
// A nil body sends no payload. A nil dest skips response decoding.
// endpoint is a path when BaseURL is set, and an absolute URL otherwise.
func (c *Client) DoJSON(ctx context.Context, method, endpoint string, body io.Reader, dest any) error {
	if err := c.do(ctx, method, endpoint, body, dest); err != nil {
		return fmt.Errorf("httpclient.Client.DoJSON: %w", err)
	}

	return nil
}

func (c *Client) do(ctx context.Context, method, endpoint string, body io.Reader, dest any) error {
	resolved, err := c.resolve(endpoint)
	if err != nil {
		return err
	}

	request, err := http.NewRequestWithContext(ctx, method, resolved, body)
	if err != nil {
		return fmt.Errorf("http.NewRequest: %w", err)
	}

	request.Header.Set("Accept", "application/json")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("http.Do: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return StatusError{Code: response.StatusCode}
	}

	if dest == nil {
		return nil
	}

	if err := json.NewDecoder(response.Body).Decode(dest); err != nil {
		return fmt.Errorf("json.Decode: %w", err)
	}

	return nil
}

func (c *Client) resolve(endpoint string) (string, error) {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return "", errors.New("endpoint must not be empty")
	}

	if c.baseURL == "" {
		return endpoint, nil
	}

	resolved, err := url.JoinPath(c.baseURL, endpoint)
	if err != nil {
		return "", fmt.Errorf("url.JoinPath: %w", err)
	}

	return resolved, nil
}
