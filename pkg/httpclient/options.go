package httpclient

import (
	"strings"
	"time"
)

// Option configures a Client.
type Option func(*Client)

// BaseURL sets the root URL joined to each request path.
// An empty value keeps the request endpoint unchanged.
func BaseURL(rawURL string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(strings.TrimSpace(rawURL), "/")
	}
}

// Timeout sets the deadline for a complete request, including the response body.
// A non-positive duration keeps the default timeout.
func Timeout(timeout time.Duration) Option {
	return func(c *Client) {
		if timeout > 0 {
			c.timeout = timeout
		}
	}
}
