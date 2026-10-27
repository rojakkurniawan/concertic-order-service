package client

import "time"

// Option configures a publisher client.
type Option func(*Client)

// ConnAttempts sets how many times the client retries the RabbitMQ dial.
func ConnAttempts(n int) Option {
	return func(c *Client) {
		if n > 0 {
			c.attempts = n
		}
	}
}

// ConnWaitTime sets the delay between the client's connection attempts.
func ConnWaitTime(d time.Duration) Option {
	return func(c *Client) {
		if d > 0 {
			c.timeout = d
		}
	}
}
