package client

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/rojakkurniawan/concertic-order-service/pkg/logger"
	"github.com/rojakkurniawan/concertic-order-service/pkg/rabbitmq/direct"
)

// Client publishes JSON messages to one direct exchange.
type Client struct {
	conn     *direct.Connection
	exchange string
	attempts int
	timeout  time.Duration
	mu       sync.Mutex
	logger   logger.Interface
}

// New connects, opens a channel, and declares the direct exchange used for publishing.
func New(url, exchange string, l logger.Interface, opts ...Option) (*Client, error) {
	c := &Client{
		exchange: exchange,
		attempts: 10,
		timeout:  time.Second,
		logger:   l,
	}

	for _, opt := range opts {
		opt(c)
	}

	conn, err := direct.New(url, direct.Attempts(c.attempts), direct.WaitTime(c.timeout))
	if err != nil {
		return nil, fmt.Errorf("direct.Client.New: %w", err)
	}

	if err := conn.OpenChannel(); err != nil {
		conn.Close()

		return nil, fmt.Errorf("direct.Client.New: %w", err)
	}

	if err := conn.DeclareDirect(exchange, nil); err != nil {
		conn.Close()

		return nil, fmt.Errorf("direct.Client.New: %w", err)
	}

	c.conn = conn

	return c, nil
}

// DeclareQueue declares one durable queue on the client's exchange.
func (c *Client) DeclareQueue(queue, routingKey string, args direct.QueueArgs) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if routingKey == "" {
		routingKey = queue
	}

	if err := c.conn.DeclareQueue(c.exchange, queue, routingKey, args); err != nil {
		return fmt.Errorf("direct.Client.DeclareQueue: %w", err)
	}

	return nil
}

// Publish sends one persistent JSON message. The routing key is chosen by the caller.
func (c *Client) Publish(ctx context.Context, routingKey string, payload any) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.conn.PublishJSON(ctx, c.exchange, routingKey, payload); err != nil {
		return fmt.Errorf("direct.Client.Publish: %w", err)
	}

	return nil
}

// Shutdown closes the publisher connection.
func (c *Client) Shutdown() error {
	if c.conn != nil {
		c.conn.Close()
	}

	if c.logger != nil {
		c.logger.Info("direct.Client.Shutdown: client stopped")
	}

	return nil
}
