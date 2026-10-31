package httpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const _defaultTimeout = 5 * time.Second

// ErrNotFound indicates that the remote service has no resource for the URL.
var ErrNotFound = errors.New("not found")

// Client performs JSON HTTP requests.
type Client struct {
	http *http.Client
}

// New creates a client. A non-positive timeout uses five seconds.
func New(timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = _defaultTimeout
	}

	return &Client{http: &http.Client{Timeout: timeout}}
}

// GetJSON sends a GET request and decodes a JSON body into dest.
func (c *Client) GetJSON(ctx context.Context, endpoint string, dest any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("httpclient.Client.GetJSON: http.NewRequest: %w", err)
	}

	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("httpclient.Client.GetJSON: http.Do: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("httpclient.Client.GetJSON: status %d", response.StatusCode)
	}

	if err := json.NewDecoder(response.Body).Decode(dest); err != nil {
		return fmt.Errorf("httpclient.Client.GetJSON: json.Decode: %w", err)
	}

	return nil
}
