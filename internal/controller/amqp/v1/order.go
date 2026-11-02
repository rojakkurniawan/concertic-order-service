package v1

import (
	"context"
	"errors"
	"fmt"

	"github.com/rojakkurniawan/concertic-order-service/internal/controller/amqp/v1/request"
	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
)

func (r *V1) reserved(ctx context.Context, body []byte) (Reply, error) {
	var message request.Reserved
	if err := decode(body, &message); err != nil {
		return Reply{}, fmt.Errorf("v1.Order.reserved: json.Unmarshal: %w", err)
	}

	items := make([]entity.ReservedStockItem, 0, len(message.Items))
	for _, item := range message.Items {
		items = append(items, entity.ReservedStockItem{
			TicketID:   item.TicketID,
			Quantity:   item.Quantity,
			Price:      item.Price,
			TicketName: item.TicketName,
			ValidOn:    item.ValidOn,
		})
	}

	if err := r.orders.ApplyReserved(ctx, entity.ReservedStock{OrderID: message.OrderID, Items: items}); err != nil {
		if errors.Is(err, entity.ErrInvalidRequest) {
			return Reply{}, malformed(err)
		}
		return Reply{}, fmt.Errorf("v1.Order.reserved: r.orders.ApplyReserved: %w", err)
	}

	return Reply{}, nil
}

func (r *V1) rejected(ctx context.Context, body []byte) (Reply, error) {
	var message request.Rejected
	if err := decode(body, &message); err != nil {
		return Reply{}, fmt.Errorf("v1.Order.rejected: json.Unmarshal: %w", err)
	}

	if err := r.orders.ApplyRejected(ctx, message.OrderID, message.Reason); err != nil {
		return Reply{}, fmt.Errorf("v1.Order.rejected: r.orders.ApplyRejected: %w", err)
	}

	return Reply{}, nil
}

func (r *V1) releaseDue(ctx context.Context, body []byte) (Reply, error) {
	var message request.ReleaseDue
	if err := decode(body, &message); err != nil {
		return Reply{}, fmt.Errorf("v1.Order.releaseDue: json.Unmarshal: %w", err)
	}

	if err := r.orders.ReleaseDue(ctx, message.OrderID); err != nil {
		return Reply{}, fmt.Errorf("v1.Order.releaseDue: r.orders.ReleaseDue: %w", err)
	}

	return Reply{}, nil
}

func (r *V1) released(ctx context.Context, body []byte) (Reply, error) {
	var message request.Released
	if err := decode(body, &message); err != nil {
		return Reply{}, fmt.Errorf("v1.Order.released: json.Unmarshal: %w", err)
	}

	if err := r.orders.ApplyReleased(ctx, message.OrderID); err != nil {
		return Reply{}, fmt.Errorf("v1.Order.released: r.orders.ApplyReleased: %w", err)
	}

	return Reply{}, nil
}

func (r *V1) consumed(ctx context.Context, body []byte) (Reply, error) {
	var message request.Consumed
	if err := decode(body, &message); err != nil {
		return Reply{}, fmt.Errorf("v1.Order.consumed: json.Unmarshal: %w", err)
	}

	if err := r.orders.ApplyConsumed(ctx, message.OrderID); err != nil {
		return Reply{}, fmt.Errorf("v1.Order.consumed: r.orders.ApplyConsumed: %w", err)
	}

	return Reply{}, nil
}

func (r *V1) refunded(ctx context.Context, body []byte) (Reply, error) {
	var message request.Refunded
	if err := decode(body, &message); err != nil {
		return Reply{}, fmt.Errorf("v1.Order.refunded: json.Unmarshal: %w", err)
	}

	if err := r.orders.ApplyRefunded(ctx, message.OrderID); err != nil {
		return Reply{}, fmt.Errorf("v1.Order.refunded: r.orders.ApplyRefunded: %w", err)
	}

	return Reply{}, nil
}
