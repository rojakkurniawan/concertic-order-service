package amqp

import (
	"context"
	"fmt"
	"time"

	"github.com/rojakkurniawan/concertic-order-service/internal/controller/amqp/v1/response"
	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
	"github.com/rojakkurniawan/concertic-order-service/pkg/rabbitmq/direct"
	"github.com/rojakkurniawan/concertic-order-service/pkg/rabbitmq/direct/client"
)

const (
	// NotificationExchange is the direct exchange for notification commands.
	NotificationExchange = "concertic.notification"

	// QueueOrderPending is the queue that receives a payment instruction.
	QueueOrderPending = "order.pending"

	// QueueOrderExpired is the queue that receives an elapsed payment window.
	QueueOrderExpired = "order.expired"

	// QueueOrderPaid is the queue that receives a paid order.
	QueueOrderPaid = "order.paid"
)

// Notice publishes paid orders for the notification service.
type Notice struct {
	messages *client.Client
}

// NewNotice creates a paid-order publisher and declares its queue.
func NewNotice(messages *client.Client) (*Notice, error) {
	if err := messages.DeclareQueue(QueueOrderPending, QueueOrderPending, direct.QueueArgs{}); err != nil {
		return nil, fmt.Errorf("amqp.NewNotice: %w", err)
	}

	if err := messages.DeclareQueue(QueueOrderExpired, QueueOrderExpired, direct.QueueArgs{}); err != nil {
		return nil, fmt.Errorf("amqp.NewNotice: %w", err)
	}

	if err := messages.DeclareQueue(QueueOrderPaid, QueueOrderPaid, direct.QueueArgs{}); err != nil {
		return nil, fmt.Errorf("amqp.NewNotice: %w", err)
	}

	return &Notice{messages: messages}, nil
}

// OrderPending publishes one order.pending message with the payment instruction.
func (n *Notice) OrderPending(ctx context.Context, order entity.Order) error {
	if err := n.messages.Publish(ctx, QueueOrderPending, pendingMessage(order)); err != nil {
		return fmt.Errorf("amqp.Notice.OrderPending: %w", err)
	}

	return nil
}

// OrderExpired publishes one order.expired message after the payment window elapsed.
func (n *Notice) OrderExpired(ctx context.Context, order entity.Order) error {
	if err := n.messages.Publish(ctx, QueueOrderExpired, expiredMessage(order)); err != nil {
		return fmt.Errorf("amqp.Notice.OrderExpired: %w", err)
	}

	return nil
}

// OrderPaid publishes one order.paid message.
func (n *Notice) OrderPaid(ctx context.Context, order entity.Order) error {
	if err := n.messages.Publish(ctx, QueueOrderPaid, paidMessage(order)); err != nil {
		return fmt.Errorf("amqp.Notice.OrderPaid: %w", err)
	}

	return nil
}

func pendingMessage(order entity.Order) response.OrderPending {
	items := make([]response.OrderPendingItem, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, response.OrderPendingItem{
			TicketName: value(item.TicketName),
			EventName:  value(item.EventName),
			Quantity:   item.Quantity,
			Subtotal:   value(item.Subtotal),
		})
	}

	var expiresAt time.Time
	if order.ExpiresAt != nil {
		expiresAt = order.ExpiresAt.UTC()
	}

	return response.OrderPending{
		OrderID:       order.ID,
		UserEmail:     order.UserEmail,
		PaymentMethod: order.PaymentMethod,
		PaymentCode:   value(order.PaymentCode),
		TotalPrice:    value(order.TotalPrice),
		ExpiresAt:     expiresAt,
		Items:         items,
	}
}

func expiredMessage(order entity.Order) response.OrderExpired {
	items := make([]response.OrderExpiredItem, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, response.OrderExpiredItem{
			TicketName: value(item.TicketName),
			EventName:  value(item.EventName),
			Quantity:   item.Quantity,
			Subtotal:   value(item.Subtotal),
		})
	}

	var expiresAt time.Time
	if order.ExpiresAt != nil {
		expiresAt = order.ExpiresAt.UTC()
	}

	return response.OrderExpired{
		OrderID:       order.ID,
		UserEmail:     order.UserEmail,
		PaymentMethod: order.PaymentMethod,
		PaymentCode:   value(order.PaymentCode),
		TotalPrice:    value(order.TotalPrice),
		ExpiresAt:     expiresAt,
		Items:         items,
	}
}

func paidMessage(order entity.Order) response.OrderPaid {
	items := make([]response.OrderPaidItem, 0, len(order.Items))

	for _, item := range order.Items {
		attendees := make([]response.OrderPaidAttendee, 0, len(item.Attendees))
		for _, attendee := range item.Attendees {
			attendees = append(attendees, response.OrderPaidAttendee{
				Name:  attendee.Name,
				Email: attendee.Email,
				Phone: value(attendee.Phone),
				Code:  value(attendee.Code),
			})
		}

		items = append(items, response.OrderPaidItem{
			EventID:    item.EventID,
			TicketID:   item.TicketID,
			TicketName: value(item.TicketName),
			EventName:  value(item.EventName),
			Quantity:   item.Quantity,
			Price:      value(item.Price),
			Subtotal:   value(item.Subtotal),
			ValidOn:    item.ValidOn,
			Attendees:  attendees,
		})
	}

	return response.OrderPaid{
		OrderID:       order.ID,
		UserEmail:     order.UserEmail,
		PaymentMethod: order.PaymentMethod,
		PaymentCode:   value(order.PaymentCode),
		TotalPrice:    value(order.TotalPrice),
		PaidAt:        order.UpdatedAt.UTC(),
		Items:         items,
	}
}

func value(text *string) string {
	if text == nil {
		return ""
	}

	return *text
}
