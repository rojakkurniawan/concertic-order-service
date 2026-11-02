package v1

import (
	"context"

	"github.com/rojakkurniawan/concertic-order-service/internal/usecase"
)

const (
	// Exchange is the direct exchange for stock commands and replies.
	Exchange = "concertic.stock"

	// QueueReserve is the stock.reserve command queue.
	QueueReserve = "stock.reserve"
	// QueueReserved is the stock.reserved reply queue.
	QueueReserved = "stock.reserved"
	// QueueRejected is the stock.rejected reply queue.
	QueueRejected = "stock.rejected"
	// QueueRelease is the stock.release command queue.
	QueueRelease = "stock.release"
	// QueueReleaseDelay holds a release until the payment window elapses.
	QueueReleaseDelay = "stock.release.delay"
	// QueueReleaseDue receives a release after the payment window elapses.
	QueueReleaseDue = "stock.release.due"
	// QueueReleased is the stock.released reply queue.
	QueueReleased = "stock.released"
	// QueueConsume is the stock.consume command queue.
	QueueConsume = "stock.consume"
	// QueueConsumed is the stock.consumed reply queue.
	QueueConsumed = "stock.consumed"
	// QueueRefund is the stock.refund command queue.
	QueueRefund = "stock.refund"
	// QueueRefunded is the stock.refunded reply queue.
	QueueRefunded = "stock.refunded"
)

// Handler handles one stock reply body.
type Handler func(ctx context.Context, body []byte) (Reply, error)

// Reply is the message a handler wants published. An empty routing key publishes nothing.
type Reply struct {
	RoutingKey string
	Body       any
}

// NewRoutes registers version 1 stock reply handlers.
func NewRoutes(orders usecase.Order) map[string]Handler {
	r := &V1{orders: orders}

	return map[string]Handler{
		QueueReserved:   r.reserved,
		QueueRejected:   r.rejected,
		QueueReleaseDue: r.releaseDue,
		QueueReleased:   r.released,
		QueueConsumed:   r.consumed,
		QueueRefunded:   r.refunded,
	}
}

// Queues returns every stock queue that must be declared.
func Queues() []string {
	return []string{
		QueueReserve,
		QueueReserved,
		QueueRejected,
		QueueRelease,
		QueueReleaseDue,
		QueueReleased,
		QueueConsume,
		QueueConsumed,
		QueueRefund,
		QueueRefunded,
	}
}
