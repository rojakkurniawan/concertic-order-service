package amqp

import (
	"context"
	"errors"
	"fmt"

	v1 "github.com/rojakkurniawan/concertic-order-service/internal/controller/amqp/v1"
	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
	"github.com/rojakkurniawan/concertic-order-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-order-service/pkg/rabbitmq/direct"
	"github.com/rojakkurniawan/concertic-order-service/pkg/rabbitmq/direct/client"
	"github.com/rojakkurniawan/concertic-order-service/pkg/rabbitmq/direct/server"
)

const (
	// Exchange is the direct exchange for stock commands and replies.
	Exchange = v1.Exchange
)

// Queues returns every stock queue that must be declared without extra arguments.
func Queues() []string {
	return v1.Queues()
}

// DeclareReleaseDelay declares the queue that holds a release until the payment window elapses.
// Expired messages are dead-lettered to stock.release.due.
func DeclareReleaseDelay(messages *client.Client) error {
	if err := messages.DeclareQueue(v1.QueueReleaseDelay, v1.QueueReleaseDelay, direct.QueueArgs{
		MessageTTL:           entity.PaymentWindow,
		DeadLetterExchange:   Exchange,
		DeadLetterRoutingKey: v1.QueueReleaseDue,
	}); err != nil {
		return fmt.Errorf("amqp.DeclareReleaseDelay: %w", err)
	}

	return nil
}

// NewRouter registers stock reply handlers for the RabbitMQ server.
func NewRouter(orders usecase.Order) map[string]server.Route {
	handlers := v1.NewRoutes(orders)

	return map[string]server.Route{
		v1.QueueReserved:   {Consumer: "order-stock-reserved", Handler: adapt(handlers[v1.QueueReserved])},
		v1.QueueRejected:   {Consumer: "order-stock-rejected", Handler: adapt(handlers[v1.QueueRejected])},
		v1.QueueReleaseDue: {Consumer: "order-stock-release-due", Handler: adapt(handlers[v1.QueueReleaseDue])},
		v1.QueueReleased:   {Consumer: "order-stock-released", Handler: adapt(handlers[v1.QueueReleased])},
		v1.QueueConsumed:   {Consumer: "order-stock-consumed", Handler: adapt(handlers[v1.QueueConsumed])},
		v1.QueueRefunded:   {Consumer: "order-stock-refunded", Handler: adapt(handlers[v1.QueueRefunded])},
	}
}

func adapt(handler v1.Handler) server.Handler {
	return func(ctx context.Context, body []byte) (string, any, error) {
		reply, err := handler(ctx, body)
		if err != nil {
			if terminal(err) {
				return "", nil, fmt.Errorf("%w: %w", direct.ErrMalformedMessage, err)
			}

			return "", nil, err
		}

		return reply.RoutingKey, reply.Body, nil
	}
}

func terminal(err error) bool {
	return errors.Is(err, entity.ErrOrderNotProcessing) || errors.Is(err, entity.ErrOrderNotPending) || errors.Is(err, entity.ErrOrderNotFound) || errors.Is(err, entity.ErrInvalidRequest)
}
