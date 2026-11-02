package amqp

import (
	"context"
	"fmt"

	v1 "github.com/rojakkurniawan/concertic-order-service/internal/controller/amqp/v1"
	"github.com/rojakkurniawan/concertic-order-service/internal/controller/amqp/v1/response"
	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
	"github.com/rojakkurniawan/concertic-order-service/pkg/rabbitmq/direct/client"
)

// Stock publishes stock commands through the direct client.
type Stock struct {
	messages *client.Client
}

// NewStock creates a stock command sender.
func NewStock(messages *client.Client) *Stock {
	return &Stock{messages: messages}
}

// Reserve publishes a stock.reserve command.
func (s *Stock) Reserve(ctx context.Context, orderID string, items []entity.ReserveItem) error {
	messageItems := make([]response.ReserveItem, 0, len(items))
	for _, item := range items {
		messageItems = append(messageItems, response.ReserveItem{
			TicketID: item.TicketID,
			Quantity: item.Quantity,
		})
	}

	if err := s.messages.Publish(ctx, v1.QueueReserve, response.Reserve{
		OrderID: orderID,
		Items:   messageItems,
	}); err != nil {
		return fmt.Errorf("amqp.Stock.Reserve: %w", err)
	}

	return nil
}

// ScheduleRelease publishes a release that becomes due after the payment window.
func (s *Stock) ScheduleRelease(ctx context.Context, orderID string) error {
	if err := s.messages.Publish(ctx, v1.QueueReleaseDelay, response.Order{OrderID: orderID}); err != nil {
		return fmt.Errorf("amqp.Stock.ScheduleRelease: %w", err)
	}

	return nil
}

// Release publishes a stock.release command.
func (s *Stock) Release(ctx context.Context, orderID string) error {
	if err := s.messages.Publish(ctx, v1.QueueRelease, response.Order{OrderID: orderID}); err != nil {
		return fmt.Errorf("amqp.Stock.Release: %w", err)
	}

	return nil
}

// Refund publishes a stock.refund command.
func (s *Stock) Refund(ctx context.Context, orderID string) error {
	if err := s.messages.Publish(ctx, v1.QueueRefund, response.Order{OrderID: orderID}); err != nil {
		return fmt.Errorf("amqp.Stock.Refund: %w", err)
	}

	return nil
}

// Consume publishes a stock.consume command.
func (s *Stock) Consume(ctx context.Context, orderID string) error {
	if err := s.messages.Publish(ctx, v1.QueueConsume, response.Order{OrderID: orderID}); err != nil {
		return fmt.Errorf("amqp.Stock.Consume: %w", err)
	}

	return nil
}
