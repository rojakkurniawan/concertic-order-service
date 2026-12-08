package server

import (
	"context"
	"errors"
	"fmt"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/rojakkurniawan/concertic-order-service/pkg/logger"
	"github.com/rojakkurniawan/concertic-order-service/pkg/rabbitmq/direct"
	"golang.org/x/sync/errgroup"
)

// Handler handles one delivery body, publishes its JSON payload before acknowledgement, drops direct.ErrMalformedMessage, and requeues any other error.
type Handler func(ctx context.Context, body []byte) (routingKey string, payload any, err error)

// Route is one consumed queue.
type Route struct {
	Consumer string
	Handler  Handler
}

type inbound struct {
	queue    string
	delivery amqp.Delivery
}

// Server consumes queues on one direct exchange and publishes handler replies.
type Server struct {
	conn     *direct.Connection
	exchange string
	queues   []string
	routes   map[string]Route
	prefetch int
	channel  sync.Mutex

	incoming map[string]<-chan amqp.Delivery
	stop     chan struct{}
	notify   chan error

	eg     *errgroup.Group
	logger logger.Interface
}

// New connects, declares the exchange and queues, and starts consuming the routes.
func New(url, exchange string, queues []string, routes map[string]Route, l logger.Interface, opts ...Option) (*Server, error) {
	group, _ := errgroup.WithContext(context.Background())
	group.SetLimit(1)

	s := &Server{
		exchange: exchange,
		queues:   queues,
		routes:   routes,
		prefetch: 1,
		stop:     make(chan struct{}),
		notify:   make(chan error, 1),
		eg:       group,
		logger:   l,
	}

	for _, opt := range opts {
		opt(s)
	}

	conn, err := direct.New(url)
	if err != nil {
		return nil, fmt.Errorf("direct.Server.New: %w", err)
	}

	if err := conn.OpenChannel(); err != nil {
		conn.Close()

		return nil, fmt.Errorf("direct.Server.New: %w", err)
	}

	s.conn = conn

	if err := conn.DeclareDirect(exchange, queues); err != nil {
		conn.Close()

		return nil, fmt.Errorf("direct.Server.New: %w", err)
	}

	if err := conn.Channel.Qos(s.prefetch, 0, true); err != nil {
		conn.Close()

		return nil, fmt.Errorf("direct.Server.New: Qos: %w", err)
	}

	incoming := make(map[string]<-chan amqp.Delivery, len(routes))

	for queue, route := range routes {
		consumer := route.Consumer
		if consumer == "" {
			consumer = queue
		}

		deliveries, err := conn.Channel.Consume(queue, consumer, false, false, false, false, nil)
		if err != nil {
			conn.Close()

			return nil, fmt.Errorf("direct.Server.New: Consume %s: %w", queue, err)
		}

		incoming[queue] = deliveries
	}

	s.incoming = incoming

	return s, nil
}

// Start reads deliveries until Shutdown.
func (s *Server) Start() {
	s.eg.Go(func() error {
		err := s.loop()
		if err != nil {
			s.notify <- err

			close(s.notify)

			return err
		}

		return nil
	})

	s.logger.Info("direct.Server.Start: server started")
}

// Notify returns a channel that reports a consumer failure.
func (s *Server) Notify() <-chan error {
	return s.notify
}

// Shutdown stops the consumer and closes its connection.
func (s *Server) Shutdown() error {
	close(s.stop)

	err := s.eg.Wait()

	if s.conn != nil {
		s.conn.Close()
	}

	if err != nil {
		s.logger.Error(err, "direct.Server.Shutdown")

		return fmt.Errorf("direct.Server.Shutdown: %w", err)
	}

	s.logger.Info("direct.Server.Shutdown: server stopped")

	return nil
}

func (s *Server) loop() error {
	merged := make(chan inbound)
	jobs := make(chan inbound)
	ctx, cancel := context.WithCancel(context.Background())

	var workers sync.WaitGroup
	for i := 0; i < s.prefetch; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for item := range jobs {
				s.handle(item.queue, item.delivery)
			}
		}()
	}

	defer func() {
		cancel()
		close(jobs)
		workers.Wait()
	}()

	for queue, deliveries := range s.incoming {
		go s.forward(ctx, merged, queue, deliveries)
	}

	connClosed := s.conn.Connection.NotifyClose(make(chan *amqp.Error, 1))

	for {
		select {
		case <-s.stop:
			return nil
		case amqpErr := <-connClosed:
			if amqpErr == nil {
				return fmt.Errorf("direct.Server: connection closed")
			}

			return fmt.Errorf("direct.Server: connection closed: %w", amqpErr)
		case item := <-merged:
			select {
			case <-s.stop:
				return nil
			case jobs <- item:
			}
		}
	}
}

func (s *Server) forward(ctx context.Context, merged chan<- inbound, queue string, deliveries <-chan amqp.Delivery) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stop:
			return
		case delivery, ok := <-deliveries:
			if !ok {
				s.logger.Error(fmt.Errorf("direct.Server: %s delivery channel closed", queue))

				return
			}

			select {
			case <-ctx.Done():
				return
			case <-s.stop:
				return
			case merged <- inbound{queue: queue, delivery: delivery}:
			}
		}
	}
}

func (s *Server) handle(queue string, delivery amqp.Delivery) {
	defer func() {
		if recovered := recover(); recovered != nil {
			s.logger.Error(fmt.Errorf("direct.Server.handle: %s: panic: %v", queue, recovered))
			s.nack(delivery, false)
		}
	}()

	route, ok := s.routes[queue]
	if !ok || route.Handler == nil {
		s.logger.Error(fmt.Errorf("direct.Server.handle: %s: handler is not registered", queue))
		s.nack(delivery, false)

		return
	}

	routingKey, payload, err := route.Handler(context.Background(), delivery.Body)
	if err != nil {
		if errors.Is(err, direct.ErrMalformedMessage) {
			s.logger.Error(fmt.Errorf("direct.Server.handle: %s: %w", queue, err))
			s.ack(delivery)

			return
		}

		s.logger.Error(fmt.Errorf("direct.Server.handle: %s: %w", queue, err))
		s.nack(delivery, true)

		return
	}

	if routingKey != "" {
		if err := s.publish(routingKey, payload); err != nil {
			s.logger.Error(fmt.Errorf("direct.Server.handle: %s: %w", queue, err))
			s.nack(delivery, true)

			return
		}
	}

	s.ack(delivery)
}

func (s *Server) publish(routingKey string, payload any) error {
	s.channel.Lock()
	defer s.channel.Unlock()

	return s.conn.PublishJSON(context.Background(), s.exchange, routingKey, payload)
}

func (s *Server) ack(delivery amqp.Delivery) {
	s.channel.Lock()
	defer s.channel.Unlock()

	if err := s.conn.Ack(delivery); err != nil {
		s.logger.Error(fmt.Errorf("direct.Server.ack: %w", err))
	}
}

func (s *Server) nack(delivery amqp.Delivery, requeue bool) {
	s.channel.Lock()
	defer s.channel.Unlock()

	if err := s.conn.Nack(delivery, requeue); err != nil {
		s.logger.Error(fmt.Errorf("direct.Server.nack: %w", err))
	}
}
