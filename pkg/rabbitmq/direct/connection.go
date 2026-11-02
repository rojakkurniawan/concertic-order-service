package direct

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// ErrMalformedMessage means the body cannot be decoded and the delivery should be dropped.
var ErrMalformedMessage = errors.New("malformed message")

const (
	_defaultConnAttempts = 10
	_defaultConnTimeout  = time.Second
)

// Option configures a connection before it dials.
type Option func(*Connection)

// Attempts sets how many times a connection dial is retried.
func Attempts(n int) Option {
	return func(c *Connection) {
		if n > 0 {
			c.attempts = n
		}
	}
}

// WaitTime sets the delay between connection attempts.
func WaitTime(d time.Duration) Option {
	return func(c *Connection) {
		if d > 0 {
			c.timeout = d
		}
	}
}

// Connection is a RabbitMQ connection and its AMQP channel.
type Connection struct {
	// Connection is the underlying AMQP connection.
	Connection *amqp.Connection

	// Channel is opened by OpenChannel for declare, publish, and consume.
	Channel *amqp.Channel

	attempts int
	timeout  time.Duration
}

// New dials a RabbitMQ connection.
func New(url string, opts ...Option) (*Connection, error) {
	if url == "" {
		return nil, fmt.Errorf("direct.New: URL must not be empty")
	}

	c := &Connection{
		attempts: _defaultConnAttempts,
		timeout:  _defaultConnTimeout,
	}

	for _, opt := range opts {
		opt(c)
	}

	var lastErr error

	for attempt := 1; attempt <= c.attempts; attempt++ {
		conn, err := amqp.Dial(url)
		if err == nil {
			c.Connection = conn

			return c, nil
		}

		lastErr = err

		log.Printf("direct.New: connection attempt failed, attempts left: %d", c.attempts-attempt)

		if attempt < c.attempts {
			time.Sleep(c.timeout)
		}
	}

	return nil, fmt.Errorf("direct.New: connection attempts exhausted: %w", lastErr)
}

// OpenChannel opens the AMQP channel used by a server or client.
func (c *Connection) OpenChannel() error {
	if c.Connection == nil || c.Connection.IsClosed() {
		return fmt.Errorf("direct.Connection.OpenChannel: connection is closed")
	}

	channel, err := c.Connection.Channel()
	if err != nil {
		return fmt.Errorf("direct.Connection.OpenChannel: %w", err)
	}

	c.Channel = channel

	return nil
}

// QueueArgs configures optional behavior for one durable queue.
type QueueArgs struct {
	MessageTTL           time.Duration
	DeadLetterExchange   string
	DeadLetterRoutingKey string
}

// DeclareQueue declares one durable queue and binds it to a direct exchange.
func (c *Connection) DeclareQueue(exchange, queue, routingKey string, args QueueArgs) error {
	if _, err := c.Channel.QueueDeclare(queue, true, false, false, false, queueTable(args)); err != nil {
		return fmt.Errorf("direct.Connection.DeclareQueue: QueueDeclare %s: %w", queue, err)
	}

	if err := c.Channel.QueueBind(queue, routingKey, exchange, false, nil); err != nil {
		return fmt.Errorf("direct.Connection.DeclareQueue: QueueBind %s: %w", queue, err)
	}

	return nil
}

func queueTable(args QueueArgs) amqp.Table {
	table := amqp.Table{}

	if args.MessageTTL > 0 {
		table["x-message-ttl"] = args.MessageTTL.Milliseconds()
	}

	if args.DeadLetterExchange != "" {
		table["x-dead-letter-exchange"] = args.DeadLetterExchange
	}

	if args.DeadLetterRoutingKey != "" {
		table["x-dead-letter-routing-key"] = args.DeadLetterRoutingKey
	}

	if len(table) == 0 {
		return nil
	}

	return table
}

// DeclareDirect declares a durable direct exchange and binds each queue to the same routing key.
func (c *Connection) DeclareDirect(exchange string, queues []string) error {
	if err := c.Channel.ExchangeDeclare(exchange, amqp.ExchangeDirect, true, false, false, false, nil); err != nil {
		return fmt.Errorf("direct.Connection.DeclareDirect: ExchangeDeclare: %w", err)
	}

	for _, queue := range queues {
		if _, err := c.Channel.QueueDeclare(queue, true, false, false, false, nil); err != nil {
			return fmt.Errorf("direct.Connection.DeclareDirect: QueueDeclare %s: %w", queue, err)
		}

		if err := c.Channel.QueueBind(queue, queue, exchange, false, nil); err != nil {
			return fmt.Errorf("direct.Connection.DeclareDirect: QueueBind %s: %w", queue, err)
		}
	}

	return nil
}

// PublishJSON publishes a persistent JSON message to a direct exchange.
func (c *Connection) PublishJSON(ctx context.Context, exchange, routingKey string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("direct.Connection.PublishJSON: json.Marshal: %w", err)
	}

	if err := c.Channel.PublishWithContext(ctx, exchange, routingKey, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now().UTC(),
		Body:         body,
	}); err != nil {
		return fmt.Errorf("direct.Connection.PublishJSON: %w", err)
	}

	return nil
}

// Ack acknowledges one delivery.
func (c *Connection) Ack(delivery amqp.Delivery) error {
	if err := delivery.Ack(false); err != nil {
		return fmt.Errorf("direct.Connection.Ack: %w", err)
	}

	return nil
}

// Nack rejects one delivery. requeue sends it back to the queue.
func (c *Connection) Nack(delivery amqp.Delivery, requeue bool) error {
	if err := delivery.Nack(false, requeue); err != nil {
		return fmt.Errorf("direct.Connection.Nack: %w", err)
	}

	return nil
}

// Ping verifies that the RabbitMQ connection can open a channel.
func (c *Connection) Ping(ctx context.Context) error {
	if c.Connection == nil || c.Connection.IsClosed() {
		return fmt.Errorf("direct.Connection.Ping: connection is closed")
	}

	errCh := make(chan error, 1)

	go func() {
		channel, err := c.Connection.Channel()
		if err != nil {
			errCh <- err

			return
		}

		errCh <- channel.Close()
	}()

	select {
	case <-ctx.Done():
		return fmt.Errorf("direct.Connection.Ping: %w", ctx.Err())

	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("direct.Connection.Ping: %w", err)
		}

		return nil
	}
}

// Close closes the channel and the RabbitMQ connection.
func (c *Connection) Close() {
	if c.Channel != nil {
		_ = c.Channel.Close()
	}

	if c.Connection != nil && !c.Connection.IsClosed() {
		_ = c.Connection.Close()
	}
}
